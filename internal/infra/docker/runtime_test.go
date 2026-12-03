package docker

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/docker/docker/api/types/container"
	"github.com/docker/docker/api/types/image"
	"github.com/docker/docker/api/types/network"
	"github.com/zenkiet/boreas/internal/core"
)

const testImage = "busybox:latest"

func newRuntime(t *testing.T) *Runtime {
	t.Helper()
	if os.Getenv("BOREAS_TEST_DOCKER") == "" {
		t.Skip("set BOREAS_TEST_DOCKER=1 to run the Docker runtime tests")
	}
	r, err := New("boreas-test-net", "no")
	if err != nil {
		t.Fatalf("client: %v", err)
	}
	t.Cleanup(func() { _ = r.Close() })

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := r.EnsureNetwork(ctx); err != nil {
		t.Fatalf("network: %v", err)
	}
	if err := r.Pull(ctx, testImage, nil); err != nil {
		t.Fatalf("pull %s: %v", testImage, err)
	}
	return r
}

func testSpec(name string) core.ContainerSpec {
	return core.ContainerSpec{Project: "boreastest", Name: name, Image: testImage, Port: 80}
}

// Re-creation must reclaim an orphan left after Boreas loses its database record,
// even when the container ID it recorded no longer exists.
func TestRecreateReclaimsAnOrphanBehindAStaleID(t *testing.T) {
	r := newRuntime(t)
	ctx := context.Background()
	spec := testSpec("orphan")

	orphan, err := r.Create(ctx, spec)
	if err != nil {
		t.Fatalf("seed: %v", err)
	}
	t.Cleanup(func() { _ = r.Remove(context.Background(), orphan) })

	id, err := r.Recreate(ctx, "0000000000000000000000000000000000000000000000000000000000000000", spec)
	if err != nil {
		t.Fatalf("recreate must reclaim the name, got %v", err)
	}
	t.Cleanup(func() { _ = r.Remove(context.Background(), id) })
	if state, err := r.Inspect(ctx, orphan); err != nil || id == orphan || state.Exists {
		t.Fatalf("the orphan was not replaced: id=%s state=%+v err=%v", id, state, err)
	}
}

// A reboot brings a task back only under the current policy, so older containers must move onto it.
func TestEnsureRestartPolicyMovesOlderContainers(t *testing.T) {
	r := newRuntime(t)
	ctx := context.Background()
	id, err := r.Create(ctx, testSpec("policy"))
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = r.Remove(context.Background(), id) })

	r.restartPolicy = "unless-stopped"
	if err := r.EnsureRestartPolicy(ctx); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	info, err := r.client.ContainerInspect(ctx, id)
	if err != nil {
		t.Fatalf("inspect: %v", err)
	}
	if got := info.HostConfig.RestartPolicy.Name; got != "unless-stopped" {
		t.Fatalf("policy %q, want unless-stopped", got)
	}
}

// Compose prefixes the network it creates, so Boreas joins the task network itself, and only with its own container.
func TestJoinAttachesOnlyItsOwnContainer(t *testing.T) {
	r := newRuntime(t)
	ctx := context.Background()
	// A unique name, so a killed run cannot leave a container that blocks the next one.
	name := fmt.Sprintf("boreas-test-self-%d", time.Now().UnixNano())
	created, err := r.client.ContainerCreate(ctx, &container.Config{Image: testImage}, &container.HostConfig{},
		&network.NetworkingConfig{}, nil, name)
	if err != nil {
		t.Fatalf("seed container: %v", err)
	}
	t.Cleanup(func() { _ = r.Remove(context.Background(), created.ID) })
	isolated, err := r.client.ContainerCreate(ctx, &container.Config{Image: testImage},
		&container.HostConfig{NetworkMode: "none"}, &network.NetworkingConfig{}, nil, name+"-none")
	if err != nil {
		t.Fatalf("seed container: %v", err)
	}
	t.Cleanup(func() { _ = r.Remove(context.Background(), isolated.ID) })
	joined := func() bool {
		info, err := r.client.ContainerInspect(ctx, created.ID)
		if err != nil {
			t.Fatalf("inspect: %v", err)
		}
		return info.NetworkSettings.Networks[r.network] != nil
	}

	for _, host := range []string{"boreas-test-no-such-container", name, isolated.ID[:12]} {
		if err := r.join(ctx, host); err != nil || joined() {
			t.Fatalf("join(%q) must do nothing, got err=%v", host, err)
		}
	}
	for range 2 {
		if err := r.join(ctx, created.ID[:12]); err != nil {
			t.Fatalf("join: %v", err)
		}
	}
	if !joined() {
		t.Fatal("the container is not on the task network")
	}
}

// Ownership labels must prevent destructive name reclamation.
func TestCreateRefusesToTakeAContainerItDoesNotOwn(t *testing.T) {
	r := newRuntime(t)
	ctx := context.Background()
	spec := testSpec("foreign")
	for name, labels := range map[string]map[string]string{
		"foreign manager": {"managed-by": "someone-else"},
		"another task":    {"managed-by": "boreas", "project": spec.Project, "task": "someone-elses-task"},
	} {
		t.Run(name, func(t *testing.T) {
			created, err := r.client.ContainerCreate(ctx, &container.Config{Image: testImage, Labels: labels},
				&container.HostConfig{}, &network.NetworkingConfig{}, nil, containerName(spec))
			if err != nil {
				t.Fatalf("seed container: %v", err)
			}
			t.Cleanup(func() { _ = r.Remove(context.Background(), created.ID) })
			if _, err := r.Create(ctx, spec); !errors.Is(err, core.ErrConflict) {
				t.Fatalf("want ErrConflict, got %v", err)
			}
			if state, err := r.Inspect(ctx, created.ID); err != nil || !state.Exists {
				t.Fatalf("a container Boreas does not own was removed: %+v, %v", state, err)
			}
		})
	}
}

func TestMounts(t *testing.T) {
	got := mounts(core.ContainerSpec{Project: "shop", Volumes: map[string]string{"/app/certs": "certs"}})
	if len(got) != 1 || got[0].Source != appdataVolume || got[0].Target != "/app/certs" || got[0].ReadOnly ||
		got[0].VolumeOptions.Subpath != "shop/certs" {
		t.Fatalf("mounts = %+v", got)
	}
}

func TestOpenUp(t *testing.T) {
	appdata := t.TempDir()
	dir := filepath.Join(appdata, "shop", "data")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	openUp(appdata, "shop", map[string]string{"/app/data": "data"})
	info, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0o777 {
		t.Fatalf("mode = %v", info.Mode().Perm())
	}
}

func TestFolders(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{"certs", "init", "_shared"} {
		if err := os.Mkdir(filepath.Join(dir, name), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("_shared", filepath.Join(dir, "tls")); err != nil {
		t.Fatal(err)
	}
	got, err := folders(dir)
	if err != nil || strings.Join(got, ",") != "_shared,certs,init,tls" {
		t.Fatalf("folders = %v, %v", got, err)
	}
	if missing, err := folders(filepath.Join(dir, "absent")); err != nil || len(missing) != 0 {
		t.Fatalf("a project without a folder must list none: %v, %v", missing, err)
	}
}

func TestOfflinePullAndExits(t *testing.T) {
	r := newRuntime(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	local := "boreas-test.invalid/offline:latest"
	if err := r.client.ImageTag(ctx, testImage, local); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = r.client.ImageRemove(context.Background(), local, image.RemoveOptions{}) })
	if err := r.Pull(ctx, local, nil); err != nil {
		t.Fatalf("the local copy did not stand in: %v", err)
	}
	if err := r.Pull(ctx, "boreas-test.invalid/missing:latest", nil); err == nil {
		t.Fatal("an image nobody has pulled")
	}

	id, err := r.Create(ctx, testSpec("exits"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Remove(context.Background(), id) })
	exits := make(chan core.ContainerExit, 8)
	go r.Exits(ctx, func(exit core.ContainerExit) { exits <- exit })
	exitsOnItsOwn := func() {
		t.Helper()
		for {
			if err := r.Start(ctx, id); err != nil {
				t.Fatal(err)
			}
			select {
			case exit := <-exits:
				if exit != (core.ContainerExit{ID: id, Project: "boreastest", Task: "exits"}) {
					t.Fatalf("exit %+v", exit)
				}
				return
			case <-time.After(time.Second):
			case <-ctx.Done():
				t.Fatal("no exit reported")
			}
		}
	}
	exitsOnItsOwn()

	sleeper, err := r.client.ContainerCreate(ctx, &container.Config{
		Image: testImage, Cmd: []string{"sleep", "60"},
		Labels: map[string]string{"managed-by": "boreas", "project": "boreastest", "task": "sleeper"},
	}, nil, nil, nil, "")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = r.Remove(context.Background(), sleeper.ID) })
	if err := r.Start(ctx, sleeper.ID); err != nil {
		t.Fatal(err)
	}
	if err := r.client.ContainerKill(ctx, sleeper.ID, "KILL"); err != nil {
		t.Fatal(err)
	}
	exitsOnItsOwn()
}
