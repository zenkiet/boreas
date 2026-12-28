// Package docker implements the core container runtime port with Docker Engine.
package docker

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/containerd/errdefs"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/events"
	"github.com/moby/moby/api/types/mount"
	"github.com/moby/moby/api/types/network"
	"github.com/moby/moby/api/types/registry"
	"github.com/moby/moby/client"
	"github.com/zenkiet/boreas/internal/core"
)

// Runtime permits concurrent Docker calls but does not serialize multi-step name reclamation.
type Runtime struct {
	client        *client.Client
	network       string
	restartPolicy string
	hostMu        sync.Mutex
	hostMem       int64
	hostCPUs      int
}

func New(networkName, restartPolicy string) (*Runtime, error) {
	cli, err := client.New(client.FromEnv)
	if err != nil {
		return nil, fmt.Errorf("create docker client: %w", err)
	}
	return &Runtime{client: cli, network: networkName, restartPolicy: restartPolicy}, nil
}

func (r *Runtime) Close() error { return r.client.Close() }

func (r *Runtime) EnsureNetwork(ctx context.Context) error {
	res, err := r.client.NetworkList(ctx, client.NetworkListOptions{
		Filters: make(client.Filters).Add("name", r.network),
	})
	if err != nil {
		return fmt.Errorf("list docker networks: %w", err)
	}
	for _, n := range res.Items {
		if n.Name == r.network {
			return nil
		}
	}
	_, err = r.client.NetworkCreate(ctx, r.network, client.NetworkCreateOptions{
		Driver: "bridge", Labels: map[string]string{"managed-by": "boreas"},
	})
	if err != nil && !errdefs.IsConflict(err) {
		return fmt.Errorf("create docker network %q: %w", r.network, err)
	}
	return nil
}

// JoinNetwork puts Boreas's own container on the task network: Compose prefixes the networks it creates,
// and Docker keeps bridge networks apart, so tasks would be out of reach.
func (r *Runtime) JoinNetwork(ctx context.Context) error {
	host, err := os.Hostname()
	if err != nil {
		return fmt.Errorf("read hostname: %w", err)
	}
	return r.join(ctx, host)
}

func (r *Runtime) join(ctx context.Context, host string) error {
	res, err := r.client.ContainerInspect(ctx, host, client.ContainerInspectOptions{})
	// Not a container at all, or a short hostname that prefixes several container IDs.
	if errdefs.IsNotFound(err) || errdefs.IsInvalidArgument(err) {
		return nil
	}
	if err != nil {
		return mapError("inspect own container", err)
	}
	self := res.Container
	// A container's hostname defaults to its short ID; a container that only shares the name is someone else's.
	if self.Config == nil || self.Config.Hostname != host ||
		self.NetworkSettings != nil && self.NetworkSettings.Networks[r.network] != nil {
		return nil
	}
	// Host, none and container: networking cannot be connected to another network.
	if hc := self.HostConfig; hc != nil && (hc.NetworkMode.IsHost() || hc.NetworkMode.IsNone() || hc.NetworkMode.IsContainer()) {
		return nil
	}
	_, err = r.client.NetworkConnect(ctx, r.network, client.NetworkConnectOptions{Container: self.ID})
	return mapError("join network "+r.network, err)
}

func (r *Runtime) Pull(ctx context.Context, imageName string, credential *core.RegistryCredential) error {
	err := r.pull(ctx, imageName, credential)
	if err != nil && !errors.Is(err, core.ErrInvalidInput) {
		if _, inspectErr := r.client.ImageInspect(ctx, imageName); inspectErr == nil {
			return nil
		}
	}
	return err
}

func (r *Runtime) pull(ctx context.Context, imageName string, credential *core.RegistryCredential) error {
	if strings.TrimSpace(imageName) == "" {
		return errors.Join(core.ErrInvalidInput, errors.New("image is required"))
	}
	stream, err := r.client.ImagePull(ctx, imageName, client.ImagePullOptions{RegistryAuth: registryAuth(credential)})
	if err != nil {
		return mapError("pull image "+imageName, err)
	}
	defer stream.Close()
	if err := stream.Wait(ctx); err != nil {
		return fmt.Errorf("pull image %q: %w", imageName, err)
	}
	return nil
}

func (r *Runtime) Create(ctx context.Context, spec core.ContainerSpec) (string, error) {
	if err := spec.Validate(); err != nil {
		return "", err
	}
	labels := map[string]string{"managed-by": "boreas", "project": spec.Project, "task": spec.Name}
	maps.Copy(labels, spec.Labels)
	port, _ := network.PortFrom(uint16(spec.Port), network.TCP)
	env := []string{
		"BOREAS_PROJECT=" + spec.Project, "BOREAS_TASK=" + spec.Name,
		"BOREAS_PORT=" + strconv.Itoa(spec.Port), "BASE_HREF=/" + spec.Project + "/" + spec.Name + "/",
	}
	for key, value := range spec.Env {
		env = append(env, key+"="+value)
	}

	name := containerName(spec)
	create := func() (client.ContainerCreateResult, error) {
		return r.client.ContainerCreate(ctx, client.ContainerCreateOptions{
			Name: name,
			Config: &container.Config{
				Image: spec.Image, ExposedPorts: network.PortSet{port: struct{}{}}, Labels: labels, Env: env,
			},
			HostConfig: &container.HostConfig{
				NetworkMode:   container.NetworkMode(r.network),
				RestartPolicy: container.RestartPolicy{Name: container.RestartPolicyMode(r.restartPolicy)},
				Mounts:        mounts(spec),
			},
			NetworkingConfig: &network.NetworkingConfig{},
		})
	}

	openUp(appdataMount, spec.Project, spec.Volumes)
	response, err := create()
	if errdefs.IsConflict(err) {
		if removeErr := r.removeSupersededContainer(ctx, name, spec); removeErr != nil {
			return "", removeErr
		}
		response, err = create()
	}
	if err != nil {
		return "", mapError("create container for task "+spec.Project+"/"+spec.Name, err)
	}
	return response.ID, nil
}

// The admin-provided volume holds one folder per project; Boreas lists and opens them through its own mount.
const (
	appdataVolume = "boreas-appdata"
	appdataMount  = "/opt/appdata"
)

func mounts(spec core.ContainerSpec) []mount.Mount {
	var result []mount.Mount
	for target, folder := range spec.Volumes {
		result = append(result, mount.Mount{
			Type: mount.TypeVolume, Source: appdataVolume, Target: target,
			VolumeOptions: &mount.VolumeOptions{Subpath: spec.Project + "/" + folder},
		})
	}
	return result
}

// openUp lets an app write its folders whatever user it runs as: a mount keeps the owner the admin gave it, usually root.
func openUp(appdata, project string, volumes map[string]string) {
	root, err := os.OpenRoot(appdata)
	if err != nil {
		return
	}
	defer root.Close()
	for _, folder := range volumes {
		_ = root.Chmod(project+"/"+folder, 0o777)
	}
}

func (r *Runtime) Folders(_ context.Context, project string) ([]string, error) {
	return folders(filepath.Join(appdataMount, project))
}

func (r *Runtime) MakeFolder(_ context.Context, project string) error {
	return os.MkdirAll(filepath.Join(appdataMount, project), 0o755)
}

func folders(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return []string{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list folders: %w", err)
	}
	names := []string{}
	for _, entry := range entries {
		// Stat follows symlinks, which is how an admin shares one folder between projects.
		if info, err := os.Stat(filepath.Join(dir, entry.Name())); err == nil && info.IsDir() {
			names = append(names, entry.Name())
		}
	}
	return names, nil
}

// containerName keeps Docker identity stable when Boreas loses its database record.
func containerName(spec core.ContainerSpec) string {
	return "boreas-" + spec.Project + "-" + spec.Name
}

// removeSupersededContainer reclaims only containers whose ownership labels match the task.
func (r *Runtime) removeSupersededContainer(ctx context.Context, name string, spec core.ContainerSpec) error {
	res, err := r.client.ContainerInspect(ctx, name, client.ContainerInspectOptions{})
	if err != nil {
		return mapError("inspect container "+name, err)
	}
	info := res.Container
	if info.Config == nil || info.Config.Labels["managed-by"] != "boreas" ||
		info.Config.Labels["project"] != spec.Project || info.Config.Labels["task"] != spec.Name {
		return errors.Join(core.ErrConflict,
			fmt.Errorf("container %q already exists and is not managed by Boreas", name))
	}
	if err := r.Remove(ctx, info.ID); err != nil && !errors.Is(err, core.ErrNotFound) {
		return err
	}
	return nil
}

func (r *Runtime) Recreate(ctx context.Context, oldID string, spec core.ContainerSpec) (string, error) {
	if oldID != "" {
		if err := r.Stop(ctx, oldID); err != nil && !errors.Is(err, core.ErrNotFound) {
			return "", err
		}
		if err := r.Remove(ctx, oldID); err != nil && !errors.Is(err, core.ErrNotFound) {
			return "", err
		}
	}
	return r.Create(ctx, spec)
}

func (r *Runtime) Start(ctx context.Context, id string) error {
	_, err := r.client.ContainerStart(ctx, id, client.ContainerStartOptions{})
	return mapError("start container "+id, err)
}

func (r *Runtime) Stop(ctx context.Context, id string) error {
	_, err := r.client.ContainerStop(ctx, id, client.ContainerStopOptions{Timeout: new(10)})
	if errdefs.IsNotModified(err) {
		return nil
	}
	return mapError("stop container "+id, err)
}

func (r *Runtime) Remove(ctx context.Context, id string) error {
	_, err := r.client.ContainerRemove(ctx, id, client.ContainerRemoveOptions{Force: true, RemoveVolumes: true})
	return mapError("remove container "+id, err)
}

func (r *Runtime) Inspect(ctx context.Context, id string) (core.ContainerState, error) {
	res, err := r.client.ContainerInspect(ctx, id, client.ContainerInspectOptions{})
	if errdefs.IsNotFound(err) {
		return core.ContainerState{Exists: false}, nil
	}
	if err != nil {
		return core.ContainerState{}, mapError("inspect container "+id, err)
	}
	info := res.Container
	result := core.ContainerState{Exists: true, Status: core.StatusUnknown}
	if info.State != nil {
		result.Error = info.State.Error
		switch {
		case info.State.Running:
			result.Status = core.StatusRunning
		case info.State.Status == container.StateCreated || info.State.Restarting:
			result.Status = core.StatusStarting
		case info.State.Status == container.StateExited || info.State.Status == container.StateDead:
			result.Status = core.StatusStopped
		}
	}
	if info.NetworkSettings != nil {
		if endpoint := info.NetworkSettings.Networks[r.network]; endpoint != nil && endpoint.IPAddress.IsValid() {
			result.IP = endpoint.IPAddress.String()
		}
		if result.IP == "" {
			for _, endpoint := range info.NetworkSettings.Networks {
				if endpoint != nil && endpoint.IPAddress.IsValid() {
					result.IP = endpoint.IPAddress.String()
					break
				}
			}
		}
	}
	return result, nil
}

func (r *Runtime) Logs(ctx context.Context, id string, options core.LogOptions) (io.ReadCloser, error) {
	tail, since := strconv.Itoa(options.Tail), ""
	if !options.Since.IsZero() {
		since = fmt.Sprintf("%d.%09d", options.Since.Unix(), options.Since.Nanosecond())
		// Docker takes the tail before since; a resumed stream needs every line since.
		if options.Follow {
			tail = "all"
		}
	}
	stream, err := r.client.ContainerLogs(ctx, id, client.ContainerLogsOptions{
		ShowStdout: true, ShowStderr: true, Timestamps: true, Follow: options.Follow, Tail: tail, Since: since,
	})
	return stream, mapError("read logs for container "+id, err)
}

func (r *Runtime) Host(ctx context.Context) (int64, int, error) {
	r.hostMu.Lock()
	defer r.hostMu.Unlock()
	if r.hostCPUs > 0 {
		return r.hostMem, r.hostCPUs, nil
	}
	res, err := r.client.Info(ctx, client.InfoOptions{})
	if err != nil {
		return 0, 0, fmt.Errorf("docker info: %w", err)
	}
	r.hostMem, r.hostCPUs = res.Info.MemTotal, res.Info.NCPU
	return r.hostMem, r.hostCPUs, nil
}

func (r *Runtime) Exits(ctx context.Context, exited func(core.ContainerExit)) {
	before := map[string]events.Action{}
	for {
		r.follow(ctx, before, exited)
		select {
		case <-ctx.Done():
			return
		case <-time.After(3 * time.Second):
		}
	}
}

func (r *Runtime) follow(ctx context.Context, before map[string]events.Action, exited func(core.ContainerExit)) {
	res := r.client.Events(ctx, client.EventsListOptions{
		Filters: make(client.Filters).
			Add("type", string(events.ContainerEventType)).
			Add("label", "managed-by=boreas").
			Add("event", string(events.ActionKill), string(events.ActionOOM), string(events.ActionDie)),
	})
	for {
		select {
		case m := <-res.Messages:
			if m.Action != events.ActionDie {
				before[m.Actor.ID] = m.Action
				continue
			}
			why := before[m.Actor.ID]
			delete(before, m.Actor.ID)
			if why == events.ActionKill {
				continue
			}
			code, _ := strconv.Atoi(m.Actor.Attributes["exitCode"])
			exited(core.ContainerExit{
				ID: m.Actor.ID, Project: m.Actor.Attributes["project"], Task: m.Actor.Attributes["task"],
				Code: code, OOM: why == events.ActionOOM,
			})
		case <-res.Err:
			return
		}
	}
}

func registryAuth(credential *core.RegistryCredential) string {
	if credential == nil {
		return ""
	}
	server := "https://index.docker.io/v1/"
	if credential.Registry == core.RegistryGHCR {
		server = "https://ghcr.io"
	}
	payload, _ := json.Marshal(registry.AuthConfig{
		Username: credential.Username, Password: credential.Token, ServerAddress: server,
	})
	return base64.URLEncoding.EncodeToString(payload)
}

func mapError(operation string, err error) error {
	if err == nil {
		return nil
	}
	switch {
	case errdefs.IsNotFound(err):
		return errors.Join(core.ErrNotFound, fmt.Errorf("%s: %w", operation, err))
	case errdefs.IsConflict(err):
		return errors.Join(core.ErrConflict, fmt.Errorf("%s: %w", operation, err))
	default:
		return fmt.Errorf("%s: %w", operation, err)
	}
}
