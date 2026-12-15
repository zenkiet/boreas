// Package service implements Boreas application use cases over core ports.
package service

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"maps"
	"net"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/zenkiet/boreas/internal/core"
)

type Config struct {
	ReadinessTimeout time.Duration
	PollInterval     time.Duration
	Notify           func(context.Context, core.Notification)
}

type TaskService struct {
	runtime     core.ContainerRuntime
	tasks       core.TaskStore
	projects    core.ProjectStore
	credentials core.CredentialStore
	routes      core.RouteRegistry
	ready       func(context.Context, string) error
	cfg         Config
	locksMu     sync.Mutex
	locks       map[string]*sync.Mutex
	metrics     *metricsHub
}

func NewTaskService(
	runtime core.ContainerRuntime,
	tasks core.TaskStore,
	projects core.ProjectStore,
	credentials core.CredentialStore,
	routes core.RouteRegistry,
	ready func(context.Context, string) error,
	cfg Config,
) *TaskService {
	return &TaskService{
		runtime: runtime, tasks: tasks, projects: projects, credentials: credentials,
		routes: routes, ready: ready, cfg: cfg, locks: make(map[string]*sync.Mutex),
		metrics: &metricsHub{open: runtime.Stats, feeds: map[string]*metricsFeed{}},
	}
}

type CreateTaskInput struct {
	Name        string
	Description string
	Note        string
	Image       string
	Port        int
	FormFactor  core.FormFactor
	Labels      map[string]string
	Env         map[string]string
	Volumes     map[string]string
}

func (s *TaskService) List(ctx context.Context, acc core.ProjectAccess) ([]core.Task, error) {
	tasks, err := s.tasks.List(ctx, acc.Project.ID, acc.UserID, acc.AllTasks)
	if err != nil {
		return nil, fmt.Errorf("list tasks: %w", err)
	}
	return tasks, nil
}

func (s *TaskService) Get(ctx context.Context, slug, name string) (core.Task, error) {
	task, _, err := s.get(ctx, slug, name)
	return task, err
}

func (s *TaskService) get(ctx context.Context, slug, name string) (core.Task, core.Project, error) {
	return getTask(ctx, s.projects, s.tasks, slug, name)
}

func (s *TaskService) pull(ctx context.Context, project core.Project, image string) error {
	credential, err := s.credential(ctx, project)
	if err != nil {
		return err
	}
	return s.runtime.Pull(ctx, image, credential)
}

func (s *TaskService) credential(ctx context.Context, project core.Project) (*core.RegistryCredential, error) {
	if project.RegistryCredentialID == nil {
		return nil, nil
	}
	stored, err := s.credentials.Get(ctx, *project.RegistryCredentialID)
	if err != nil {
		return nil, fmt.Errorf("get registry credential: %w", err)
	}
	return &stored, nil
}

func getProject(ctx context.Context, projects core.ProjectStore, slug string) (core.Project, error) {
	if err := core.ValidateProjectSlug(slug); err != nil {
		return core.Project{}, err
	}
	project, err := projects.GetBySlug(ctx, slug)
	if err != nil {
		return core.Project{}, fmt.Errorf("get project %q: %w", slug, err)
	}
	return project, nil
}

func getTask(ctx context.Context, projects core.ProjectStore, tasks core.TaskStore, slug, name string) (core.Task, core.Project, error) {
	if err := core.ValidateTaskName(name); err != nil {
		return core.Task{}, core.Project{}, err
	}
	project, err := getProject(ctx, projects, slug)
	if err != nil {
		return core.Task{}, core.Project{}, err
	}
	task, err := tasks.GetByName(ctx, project.ID, name)
	if err != nil {
		return core.Task{}, core.Project{}, fmt.Errorf("get task %q: %w", name, err)
	}
	return task, project, nil
}

func (s *TaskService) Create(ctx context.Context, slug string, in CreateTaskInput) (core.Task, error) {
	unlock, err := s.lockTask(slug, in.Name)
	if err != nil {
		return core.Task{}, err
	}
	defer unlock()
	project, err := getProject(ctx, s.projects, slug)
	if err != nil {
		return core.Task{}, err
	}
	port := cmp.Or(in.Port, 80)
	// Unlike the form defaults, the project's form factor applies here too, so tasks CI creates get the frame.
	formFactor := cmp.Or(in.FormFactor, project.DefaultFormFactor, core.FormFactorWeb)
	if err := core.ValidateFormFactor(formFactor); err != nil {
		return core.Task{}, err
	}
	spec := core.ContainerSpec{
		Project: project.Slug, Name: in.Name, Image: strings.TrimSpace(in.Image), Port: port,
		Labels: maps.Clone(in.Labels), Env: maps.Clone(in.Env), Volumes: maps.Clone(in.Volumes),
	}
	if err := spec.Validate(); err != nil {
		return core.Task{}, err
	}
	if err := s.checkFolders(ctx, spec); err != nil {
		return core.Task{}, err
	}

	task, err := s.tasks.Create(ctx, core.Task{
		ProjectID: project.ID, Name: in.Name, Description: in.Description, Note: in.Note, Image: spec.Image,
		Status: core.StatusCreating, DevStatus: core.DevInProgress, FormFactor: formFactor, Port: port,
		Labels: spec.Labels, Env: spec.Env, Volumes: spec.Volumes,
	})
	if err != nil {
		return core.Task{}, fmt.Errorf("reserve task %q: %w", in.Name, err)
	}
	detail := cmp.Or(strings.TrimSpace(in.Description), spec.Image)
	s.cfg.Notify(ctx, notification(ctx, project, in.Name, core.NotificationTaskCreated, "📋 Task Created", detail))

	if err := s.pull(ctx, project, spec.Image); err != nil {
		return s.failTask(ctx, task, err)
	}
	containerID, err := s.runtime.Create(ctx, spec)
	if err != nil {
		return s.failTask(ctx, task, fmt.Errorf("create container: %w", err))
	}
	task.ContainerID, task.Status = containerID, core.StatusStarting
	if task, err = s.tasks.Update(ctx, task); err != nil {
		cleanCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		_ = s.runtime.Remove(cleanCtx, containerID)
		cancel()
		return core.Task{}, fmt.Errorf("persist created container: %w", err)
	}
	if err := s.runtime.Start(ctx, containerID); err != nil {
		return s.failTask(ctx, task, fmt.Errorf("start container: %w", err))
	}
	return s.finishStart(ctx, task, project.Slug)
}

func (s *TaskService) Start(ctx context.Context, slug, name string) (core.Task, error) {
	unlock, err := s.lockTask(slug, name)
	if err != nil {
		return core.Task{}, err
	}
	defer unlock()
	task, project, err := s.get(ctx, slug, name)
	if err != nil {
		return core.Task{}, err
	}
	if task.Status == core.StatusRunning || task.Status == core.StatusStarting || task.Status == core.StatusCreating {
		return core.Task{}, fmt.Errorf("task %q is %s: %w", name, task.Status, core.ErrConflict)
	}
	task.Status, task.Error = core.StatusStarting, ""
	if task, err = s.tasks.Update(ctx, task); err != nil {
		return core.Task{}, fmt.Errorf("mark starting: %w", err)
	}
	if task.PendingRecreate || task.ContainerID == "" {
		if err := s.pull(ctx, project, task.Image); err != nil {
			return s.failTask(ctx, task, err)
		}
		newID, recreateErr := s.runtime.Recreate(ctx, task.ContainerID, task.Spec(project.Slug))
		if recreateErr != nil {
			return s.failTask(ctx, task, fmt.Errorf("recreate container: %w", recreateErr))
		}
		task.ContainerID, task.PendingRecreate = newID, false
	}
	if err := s.runtime.Start(ctx, task.ContainerID); err != nil {
		return s.failTask(ctx, task, fmt.Errorf("start container: %w", err))
	}
	return s.finishStart(ctx, task, project.Slug)
}

func (s *TaskService) Stop(ctx context.Context, slug, name string) (core.Task, error) {
	unlock, err := s.lockTask(slug, name)
	if err != nil {
		return core.Task{}, err
	}
	defer unlock()
	task, project, err := s.get(ctx, slug, name)
	if err != nil {
		return core.Task{}, err
	}
	if task.Status == core.StatusStopped {
		return core.Task{}, fmt.Errorf("task %q is stopped: %w", name, core.ErrConflict)
	}
	if task.Status == core.StatusCreating || task.Status == core.StatusStarting {
		return core.Task{}, fmt.Errorf("task %q is transitioning: %w", name, core.ErrConflict)
	}
	if task.ContainerID != "" {
		if err := s.runtime.Stop(ctx, task.ContainerID); err != nil {
			return s.failTask(ctx, task, fmt.Errorf("stop container: %w", err))
		}
	}
	s.routes.Unregister(project.Slug, name)
	task.Status, task.ContainerIP, task.Error = core.StatusStopped, "", ""
	if task, err = s.tasks.Update(ctx, task); err != nil {
		return core.Task{}, fmt.Errorf("persist stopped task: %w", err)
	}
	return task, nil
}

func (s *TaskService) Restart(ctx context.Context, slug, name string) (core.Task, error) {
	unlock, err := s.lockTask(slug, name)
	if err != nil {
		return core.Task{}, err
	}
	defer unlock()
	task, project, err := s.get(ctx, slug, name)
	if err != nil {
		return core.Task{}, err
	}
	if task.Status == core.StatusCreating || task.Status == core.StatusStarting {
		return core.Task{}, fmt.Errorf("task %q is transitioning: %w", name, core.ErrConflict)
	}
	if err := s.pull(ctx, project, task.Image); err != nil {
		return s.failTask(ctx, task, err)
	}
	s.routes.Unregister(project.Slug, name)
	newID, recreateErr := s.runtime.Recreate(ctx, task.ContainerID, task.Spec(project.Slug))
	if recreateErr != nil {
		return s.failTask(ctx, task, fmt.Errorf("recreate container: %w", recreateErr))
	}
	task.ContainerID, task.PendingRecreate, task.Status = newID, false, core.StatusStarting
	if task, err = s.tasks.Update(ctx, task); err != nil {
		return core.Task{}, fmt.Errorf("mark restarting: %w", err)
	}
	if err := s.runtime.Start(ctx, task.ContainerID); err != nil {
		return s.failTask(ctx, task, fmt.Errorf("restart container: %w", err))
	}
	return s.finishStart(ctx, task, project.Slug)
}

func (s *TaskService) Delete(ctx context.Context, slug, name string) error {
	unlock, err := s.lockTask(slug, name)
	if err != nil {
		return err
	}
	defer unlock()
	task, project, err := s.get(ctx, slug, name)
	if err != nil {
		return err
	}
	s.routes.Unregister(project.Slug, name)
	s.routes.SetRoutes(project.Slug, name, nil)
	s.routes.SetLock(project.Slug, name, "")
	s.routes.SetMobile(project.Slug, name, false)
	if task.ContainerID != "" {
		state, inspectErr := s.runtime.Inspect(ctx, task.ContainerID)
		if inspectErr == nil && state.Exists && state.Status == core.StatusRunning {
			if err := s.runtime.Stop(ctx, task.ContainerID); err != nil {
				return fmt.Errorf("stop before delete: %w", err)
			}
		}
		if err := s.runtime.Remove(ctx, task.ContainerID); err != nil && !errors.Is(err, core.ErrNotFound) {
			return fmt.Errorf("remove container: %w", err)
		}
	}
	return wrap("delete task", s.tasks.Delete(ctx, task.ID))
}

type UpdateTaskInput struct {
	Description *string
	Note        *string
	NoteWas     *string
	DevStatus   *core.DevStatus
	FormFactor  *core.FormFactor
	Password    *string
	Image       *string
	Port        *int
	Labels      *map[string]string
	Env         *map[string]string
	Volumes     *map[string]string
	Routes      *[]core.Route
	// Revision is what a new image was built from; an image changed without one runs code of an unknown commit.
	Revision core.Revision
}

// Update avoids container churn for metadata-only edits and can defer container changes until the next start.
func (s *TaskService) Update(ctx context.Context, slug, name string, in UpdateTaskInput, recreate bool) (core.Task, error) {
	unlock, err := s.lockTask(slug, name)
	if err != nil {
		return core.Task{}, err
	}
	defer unlock()
	task, project, err := s.get(ctx, slug, name)
	if err != nil {
		return core.Task{}, err
	}
	updated, err := s.update(ctx, task, project, in, recreate)
	// A failed container change still returns the row it saved, routes included.
	if updated.ID != uuid.Nil && !slices.Equal(updated.Routes, task.Routes) {
		s.routes.SetRoutes(project.Slug, name, updated.Routes)
	}
	if updated.ID != uuid.Nil && updated.PasswordHash != task.PasswordHash {
		s.routes.SetLock(project.Slug, name, updated.PasswordHash)
	}
	if updated.ID != uuid.Nil && updated.FormFactor != task.FormFactor {
		s.routes.SetMobile(project.Slug, name, updated.FormFactor == core.FormFactorMobile)
	}
	if err == nil && updated.DevStatus != task.DevStatus {
		s.cfg.Notify(ctx, notification(ctx, project, name, core.NotificationStatusChanged, "🔄 Status Changed",
			devLabel(task.DevStatus)+" ➔ "+devLabel(updated.DevStatus)))
	}
	return updated, err
}

var deployDigest = regexp.MustCompile(`^[^@\s]+@sha256:[0-9a-f]{64}$`)

// Deploy applies an immutable image and treats an already-deployed image as an idempotent retry.
func (s *TaskService) Deploy(ctx context.Context, slug, name, image string, rev core.Revision) (core.Task, error) {
	trimmed := strings.TrimSpace(image)
	if !deployDigest.MatchString(trimmed) {
		return core.Task{}, errors.Join(core.ErrInvalidInput,
			errors.New("deploy image must be immutable, of the form repository@sha256:<64 hex digits>"))
	}
	if err := rev.Validate(); err != nil {
		return core.Task{}, err
	}
	unlock, err := s.lockTask(slug, name)
	if err != nil {
		return core.Task{}, err
	}
	defer unlock()
	task, project, err := s.get(ctx, slug, name)
	if err != nil {
		return core.Task{}, err
	}
	// A retried callback for the image already running is not a new deploy, so it notifies nothing.
	if task.Image == trimmed && !task.PendingRecreate && task.Status != core.StatusError {
		return task, nil
	}
	if rev.Repo == task.Revision.Repo {
		rev.Previous = task.Revision.Commit
		if rev.Commit == task.Revision.Commit {
			// A rebuild of the same commit keeps the one before it.
			rev.Previous = task.Revision.Previous
		}
	}
	deployed, err := s.update(ctx, task, project, UpdateTaskInput{Image: &trimmed, Revision: rev}, true)
	s.cfg.Notify(ctx, deployNotification(ctx, project, name, time.Now(), err))
	return deployed, err
}

func notification(ctx context.Context, project core.Project, task string, kind core.NotificationType, event, detail string) core.Notification {
	return core.Notification{
		ProjectID: project.ID, TaskName: task, Type: kind, Status: kind.Status(),
		Title:   event + " • " + project.Name,
		Body:    task + ": " + detail,
		ActorID: core.ActorFrom(ctx),
	}
}

func deployNotification(ctx context.Context, project core.Project, name string, completedAt time.Time, cause error) core.Notification {
	completed := completedAt.Format("3:04PM")
	if cause != nil {
		return notification(ctx, project, name, core.NotificationDeployFailed, "❌ Deploy Failed",
			fmt.Sprintf("Failed at %s: %v", completed, cause))
	}
	return notification(ctx, project, name, core.NotificationDeployed, "🚀 Deploy Succeeded", "Task completed at "+completed)
}

var devStatusLabels = map[core.DevStatus]string{
	core.DevInProgress: "In Progress",
	core.DevBlocked:    "Blocked",
	core.DevReady:      "Ready",
}

// devLabel falls back to the raw value so an unlabeled future status still renders.
func devLabel(status core.DevStatus) string { return cmp.Or(devStatusLabels[status], string(status)) }

func (s *TaskService) update(ctx context.Context, task core.Task, project core.Project, in UpdateTaskInput, recreate bool) (core.Task, error) {
	var err error

	spec := task.Spec(project.Slug)
	if in.Image != nil {
		spec.Image = strings.TrimSpace(*in.Image)
	}
	if in.Port != nil {
		spec.Port = *in.Port
	}
	if in.Labels != nil {
		spec.Labels = maps.Clone(*in.Labels)
	}
	if in.Env != nil {
		spec.Env = maps.Clone(*in.Env)
	}
	if in.Volumes != nil {
		spec.Volumes = maps.Clone(*in.Volumes)
		if err := s.checkFolders(ctx, spec); err != nil {
			return core.Task{}, err
		}
	}
	if err := spec.Validate(); err != nil {
		return core.Task{}, err
	}
	if in.DevStatus != nil {
		if err := core.ValidateDevStatus(*in.DevStatus); err != nil {
			return core.Task{}, err
		}
	}
	if in.FormFactor != nil {
		if err := core.ValidateFormFactor(*in.FormFactor); err != nil {
			return core.Task{}, err
		}
	}
	routes := task.Routes
	if in.Routes != nil {
		if routes, err = core.CleanRoutes(*in.Routes); err != nil {
			return core.Task{}, err
		}
	}
	hash := task.PasswordHash
	if in.Password != nil {
		if hash, err = passwordHash(*in.Password); err != nil {
			return core.Task{}, err
		}
	}
	routesChanged := !slices.Equal(routes, task.Routes)
	descriptionChanged := in.Description != nil && *in.Description != task.Description
	noteChanged := in.Note != nil && *in.Note != task.Note
	if noteChanged && in.NoteWas != nil && *in.NoteWas != task.Note {
		return core.Task{}, fmt.Errorf("someone changed the note since you opened it: %w", core.ErrConflict)
	}
	devStatusChanged := in.DevStatus != nil && *in.DevStatus != task.DevStatus
	formFactorChanged := in.FormFactor != nil && *in.FormFactor != task.FormFactor
	passwordChanged := hash != task.PasswordHash
	containerChanged := (recreate && task.PendingRecreate) || spec.Image != task.Image || spec.Port != task.Port ||
		!maps.Equal(spec.Labels, task.Labels) || !maps.Equal(spec.Env, task.Env) || !maps.Equal(spec.Volumes, task.Volumes)
	if !descriptionChanged && !noteChanged && !devStatusChanged && !formFactorChanged && !passwordChanged &&
		!routesChanged && !containerChanged {
		return task, nil
	}
	task.Routes, task.PasswordHash = routes, hash
	if descriptionChanged {
		task.Description = *in.Description
	}
	if noteChanged {
		task.Note = *in.Note
	}
	if devStatusChanged {
		task.DevStatus = *in.DevStatus
	}
	if formFactorChanged {
		task.FormFactor = *in.FormFactor
	}
	if !containerChanged {
		if task, err = s.tasks.Update(ctx, task); err != nil {
			return core.Task{}, fmt.Errorf("persist task: %w", err)
		}
		return task, nil
	}

	if spec.Image != task.Image && recreate {
		if err := s.pull(ctx, project, spec.Image); err != nil {
			return core.Task{}, err
		}
	}

	wasRunning := task.Status == core.StatusRunning
	if wasRunning {
		if err := s.runtime.Stop(ctx, task.ContainerID); err != nil {
			return s.failTask(ctx, task, fmt.Errorf("stop for update: %w", err))
		}
		s.routes.Unregister(project.Slug, task.Name)
	}
	if spec.Image != task.Image {
		task.Revision = in.Revision
	}
	task.Image, task.Port, task.Labels, task.Env, task.Volumes = spec.Image, spec.Port, spec.Labels, spec.Env, spec.Volumes
	// Clear stale failures because this configuration may fix them.
	task.PendingRecreate, task.Status, task.ContainerIP, task.Error = true, core.StatusStopped, "", ""
	if task, err = s.tasks.Update(ctx, task); err != nil {
		return core.Task{}, fmt.Errorf("persist task: %w", err)
	}
	if !recreate {
		return task, nil
	}
	newID, err := s.runtime.Recreate(ctx, task.ContainerID, task.Spec(project.Slug))
	if err != nil {
		return s.failTask(ctx, task, fmt.Errorf("apply update: %w", err))
	}
	task.ContainerID, task.PendingRecreate = newID, false
	if !wasRunning {
		if task, err = s.tasks.Update(ctx, task); err != nil {
			return core.Task{}, fmt.Errorf("persist recreated container: %w", err)
		}
		return task, nil
	}
	if err := s.runtime.Start(ctx, newID); err != nil {
		return s.failTask(ctx, task, fmt.Errorf("start recreated container: %w", err))
	}
	return s.finishStart(ctx, task, project.Slug)
}

func passwordHash(password string) (string, error) {
	if password == "" {
		return "", nil
	}
	return hashPassword(password)
}

// CheckRoute sends one request the way a route would, so an address can be tried before it is saved.
func (s *TaskService) CheckRoute(ctx context.Context, slug, name string, route core.Route) (core.RouteCheck, error) {
	if _, _, err := s.get(ctx, slug, name); err != nil {
		return core.RouteCheck{}, err
	}
	target, err := core.CleanRouteURL(route.URL)
	if err != nil {
		return core.RouteCheck{}, err
	}
	route.URL = target
	return s.routes.Check(ctx, route), nil
}

// ReportBuild skips the task lock, which a deploy holds through its pull and readiness wait.
func (s *TaskService) ReportBuild(ctx context.Context, slug, name string, build core.Build) error {
	build.Stage = strings.TrimSpace(build.Stage)
	if err := build.Validate(); err != nil {
		return err
	}
	task, project, err := s.get(ctx, slug, name)
	if err != nil {
		return err
	}
	previous := task.Build
	if build.State != core.BuildRunning {
		// A post hook does not know the stage it failed at; keep where the run got to. Only running starts afresh.
		build.Stage, build.Progress = cmp.Or(build.Stage, previous.Stage), cmp.Or(build.Progress, previous.Progress)
		build.URL = cmp.Or(build.URL, previous.URL)
	}
	build.At = time.Now().UTC()
	if err := s.tasks.SetBuild(ctx, task.ID, build); err != nil {
		return fmt.Errorf("record build: %w", err)
	}
	// A run with another URL is a new failure; a hook repeating the same run's result is not.
	if build.State == core.BuildFailure && (previous.State != core.BuildFailure || build.URL != previous.URL) {
		detail := "build failed"
		if build.Stage != "" {
			detail = "failed at " + build.Stage
		}
		s.cfg.Notify(ctx, notification(ctx, project, name, core.NotificationBuildFailed, "🔨 Build Failed", detail))
	}
	return nil
}

func (s *TaskService) Folders(ctx context.Context, slug string) ([]string, error) {
	if err := core.ValidateProjectSlug(slug); err != nil {
		return nil, err
	}
	folders, err := s.runtime.Folders(ctx, slug)
	return folders, wrap("list folders", err)
}

// checkFolders turns a missing folder into a 400 at save time rather than a container that cannot start.
func (s *TaskService) checkFolders(ctx context.Context, spec core.ContainerSpec) error {
	if len(spec.Volumes) == 0 {
		return nil
	}
	folders, err := s.Folders(ctx, spec.Project)
	if err != nil {
		return err
	}
	for _, folder := range spec.Volumes {
		if !slices.Contains(folders, folder) {
			return errors.Join(core.ErrInvalidInput, errors.New("folder does not exist: "+folder))
		}
	}
	return nil
}

func (s *TaskService) Logs(ctx context.Context, slug, name string, opts core.LogOptions) (io.ReadCloser, error) {
	if opts.Tail < 0 {
		return nil, errors.Join(core.ErrInvalidInput, errors.New("log tail must not be negative"))
	}
	task, _, err := s.get(ctx, slug, name)
	if err != nil {
		return nil, err
	}
	if task.ContainerID == "" {
		return nil, fmt.Errorf("task has no container: %w", core.ErrConflict)
	}
	r, err := s.runtime.Logs(ctx, task.ContainerID, opts)
	return r, wrap("read logs", err)
}

// Metrics streams samples for one task, or for every running task each access reaches when name is empty.
// The channel closes once ctx is done and every source has drained.
func (s *TaskService) Metrics(ctx context.Context, name string, accs ...core.ProjectAccess) (<-chan core.TaskMetric, error) {
	var sources []core.Task
	slugs := map[uuid.UUID]string{}
	for _, acc := range accs {
		tasks, err := s.metricSources(ctx, acc, name)
		if err != nil {
			return nil, err
		}
		sources, slugs[acc.Project.ID] = append(sources, tasks...), acc.Project.Slug
	}

	out := make(chan core.TaskMetric)
	var wg sync.WaitGroup
	for _, task := range sources {
		samples, err := s.metrics.watch(ctx, task.ContainerID)
		if err != nil {
			// One unreadable container must not sink a whole project's stream.
			if name == "" {
				continue
			}
			return nil, fmt.Errorf("stream metrics: %w", err)
		}
		wg.Go(func() { forward(ctx, out, samples, slugs[task.ProjectID], task.Name) })
	}
	go func() {
		wg.Wait()
		close(out)
	}()
	return out, nil
}

func forward(ctx context.Context, out chan<- core.TaskMetric, samples <-chan core.TaskMetric, project, task string) {
	for sample := range samples {
		sample.Project, sample.TaskName = project, task
		select {
		case out <- sample:
		case <-ctx.Done():
			return
		}
	}
}

func (s *TaskService) metricSources(ctx context.Context, acc core.ProjectAccess, name string) ([]core.Task, error) {
	if name != "" {
		task, _, err := s.get(ctx, acc.Project.Slug, name)
		if err != nil {
			return nil, err
		}
		if task.ContainerID == "" {
			return nil, fmt.Errorf("task has no container: %w", core.ErrConflict)
		}
		return []core.Task{task}, nil
	}
	tasks, err := s.tasks.List(ctx, acc.Project.ID, acc.UserID, acc.AllTasks)
	if err != nil {
		return nil, fmt.Errorf("list tasks for metrics: %w", err)
	}
	// Skipped rather than refused, so a project streams while some tasks are down.
	return slices.DeleteFunc(tasks, func(t core.Task) bool {
		return t.ContainerID == "" || t.Status != core.StatusRunning
	}), nil
}

const (
	metricsHistory = 60 // a minute at Docker's fixed 1s cadence
	metricsLinger  = 5 * time.Minute
)

// Close stops any lingering container metrics streams on shutdown.
func (s *TaskService) Close() { s.metrics.close() }

// metricsHub shares one Docker stream per container and keeps its last minute, so a viewer
// gets a full chart at once instead of waiting up to 2s for Docker's first CPU figure.
type metricsHub struct {
	open  func(ctx context.Context, containerID string) (<-chan core.TaskMetric, error)
	mu    sync.Mutex
	feeds map[string]*metricsFeed
}

type metricsFeed struct {
	recent []core.TaskMetric
	subs   map[chan core.TaskMetric]struct{}
	stop   context.CancelFunc
	idle   *time.Timer
}

// watch replays the container's recent samples, oldest first, then follows it until ctx ends or it stops.
func (h *metricsHub) watch(ctx context.Context, containerID string) (<-chan core.TaskMetric, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	f := h.feeds[containerID]
	if f == nil {
		// Docker answers in ms, so opening holds the hub lock; per-feed locks if a slow daemon stalls viewers.
		feedCtx, stop := context.WithCancel(context.Background())
		samples, err := h.open(feedCtx, containerID)
		if err != nil {
			stop()
			return nil, err
		}
		f = &metricsFeed{subs: map[chan core.TaskMetric]struct{}{}, stop: stop}
		h.feeds[containerID] = f
		go h.pump(containerID, f, samples)
	}
	if f.idle != nil {
		f.idle.Stop()
		f.idle = nil
	}
	ch := make(chan core.TaskMetric, 2*metricsHistory)
	for _, m := range f.recent {
		ch <- m
	}
	f.subs[ch] = struct{}{}
	context.AfterFunc(ctx, func() { h.leave(containerID, f, ch) })
	return ch, nil
}

func (h *metricsHub) pump(containerID string, f *metricsFeed, samples <-chan core.TaskMetric) {
	for m := range samples {
		h.mu.Lock()
		f.recent = append(f.recent, m)
		f.recent = f.recent[max(0, len(f.recent)-metricsHistory):]
		for ch := range f.subs {
			// A viewer that stops reading misses samples rather than stalling the others.
			select {
			case ch <- m:
			default:
			}
		}
		h.mu.Unlock()
	}
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.feeds[containerID] == f {
		delete(h.feeds, containerID)
	}
	if f.idle != nil {
		f.idle.Stop()
		f.idle = nil
	}
	for ch := range f.subs {
		close(ch)
	}
	f.subs = nil
	f.stop()
}

func (h *metricsHub) close() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for id, f := range h.feeds {
		delete(h.feeds, id)
		if f.idle != nil {
			f.idle.Stop()
			f.idle = nil
		}
		f.stop()
	}
}

func (h *metricsHub) leave(containerID string, f *metricsFeed, ch chan core.TaskMetric) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if _, ok := f.subs[ch]; !ok {
		return
	}
	delete(f.subs, ch)
	close(ch)
	if len(f.subs) > 0 {
		return
	}
	var idle *time.Timer
	idle = time.AfterFunc(metricsLinger, func() {
		h.mu.Lock()
		defer h.mu.Unlock()
		// A viewer who came back while this waited for the lock cleared or replaced the timer.
		if f.idle == idle && h.feeds[containerID] == f {
			delete(h.feeds, containerID)
			f.stop()
		}
	})
	f.idle = idle
}

// Reconcile repairs state and routes because Docker may change while Boreas is offline.
func (s *TaskService) Reconcile(ctx context.Context) error {
	projects, err := s.projects.List(ctx)
	if err != nil {
		return fmt.Errorf("list projects for reconcile: %w", err)
	}
	slugs := make(map[uuid.UUID]string, len(projects))
	for _, project := range projects {
		slugs[project.ID] = project.Slug
	}

	tasks, err := s.tasks.ListAll(ctx)
	if err != nil {
		return fmt.Errorf("list for reconcile: %w", err)
	}
	var joined error
	for _, task := range tasks {
		slug, ok := slugs[task.ProjectID]
		if !ok {
			joined = errors.Join(joined, fmt.Errorf("task %q references unknown project", task.Name))
			continue
		}
		s.routes.SetRoutes(slug, task.Name, task.Routes)
		s.routes.SetLock(slug, task.Name, task.PasswordHash)
		s.routes.SetMobile(slug, task.Name, task.FormFactor == core.FormFactorMobile)
		state, inspectErr := s.runtime.Inspect(ctx, task.ContainerID)
		if inspectErr != nil || !state.Exists {
			task.Status, task.ContainerIP = core.StatusUnknown, ""
			if inspectErr != nil {
				task.Error = inspectErr.Error()
			}
			s.routes.Unregister(slug, task.Name)
		} else {
			task.Status, task.ContainerIP, task.Error = state.Status, state.IP, state.Error
			if state.Status == core.StatusRunning && state.IP != "" {
				if routeErr := s.routes.Register(slug, task.Name, state.IP, task.Port); routeErr != nil {
					joined = errors.Join(joined, fmt.Errorf("route %q/%q: %w", slug, task.Name, routeErr))
				}
			} else {
				s.routes.Unregister(slug, task.Name)
			}
		}
		if _, updateErr := s.tasks.Update(ctx, task); updateErr != nil {
			joined = errors.Join(joined, fmt.Errorf("update %q: %w", task.Name, updateErr))
		}
	}
	return joined
}

func (s *TaskService) SystemStats(ctx context.Context) (core.SystemStats, error) {
	tasks, err := s.tasks.ListAll(ctx)
	if err != nil {
		return core.SystemStats{}, fmt.Errorf("list for stats: %w", err)
	}
	projectCount, err := s.projects.Count(ctx)
	if err != nil {
		return core.SystemStats{}, fmt.Errorf("count projects: %w", err)
	}
	totalMemory, cpus, err := s.runtime.Host(ctx)
	if err != nil {
		return core.SystemStats{}, fmt.Errorf("runtime stats: %w", err)
	}
	stats := core.SystemStats{
		TotalTasks: len(tasks), TotalProjects: projectCount, TotalMemoryBytes: totalMemory, CPUs: cpus,
	}
	for _, task := range tasks {
		switch task.Status {
		case core.StatusRunning:
			stats.RunningTasks++
		case core.StatusStopped, core.StatusError:
			stats.StoppedTasks++
		}
	}
	return stats, nil
}

func (s *TaskService) ContainerExited(ctx context.Context, exit core.ContainerExit) error {
	unlock, err := s.lockTask(exit.Project, exit.Task)
	if err != nil {
		return nil
	}
	defer unlock()
	task, project, err := s.get(ctx, exit.Project, exit.Task)
	if err != nil || task.ContainerID != exit.ID || task.Status != core.StatusRunning {
		return nil
	}
	reason := fmt.Sprintf("the container exited with code %d", exit.Code)
	if exit.OOM {
		reason += ", out of memory"
	}
	s.routes.Unregister(project.Slug, task.Name)
	task.Status, task.ContainerIP, task.Error = core.StatusError, "", reason
	if _, err := s.tasks.Update(ctx, task); err != nil {
		return fmt.Errorf("mark %s/%s down: %w", exit.Project, exit.Task, err)
	}
	s.cfg.Notify(ctx, notification(ctx, project, task.Name, core.NotificationContainerDown, "💥 Container Down", reason))
	return nil
}

func (s *TaskService) finishStart(ctx context.Context, task core.Task, slug string) (core.Task, error) {
	state, err := s.waitReady(ctx, task.ContainerID, task.Port)
	if err != nil {
		return s.failTask(ctx, task, err)
	}
	task.Status, task.ContainerIP, task.Error, task.PendingRecreate = core.StatusRunning, state.IP, "", false
	updated, err := s.tasks.Update(ctx, task)
	if err != nil {
		return core.Task{}, fmt.Errorf("persist running task: %w", err)
	}
	if err := s.routes.Register(slug, updated.Name, updated.ContainerIP, updated.Port); err != nil {
		return core.Task{}, fmt.Errorf("register route: %w", err)
	}
	s.routes.SetMobile(slug, updated.Name, updated.FormFactor == core.FormFactorMobile)
	return updated, nil
}

func (s *TaskService) waitReady(ctx context.Context, containerID string, port int) (core.ContainerState, error) {
	readyCtx, cancel := context.WithTimeoutCause(ctx, s.cfg.ReadinessTimeout,
		fmt.Errorf("nothing answered on port %d within %s", port, s.cfg.ReadinessTimeout))
	defer cancel()
	ticker := time.NewTicker(s.cfg.PollInterval)
	defer ticker.Stop()
	for {
		state, err := s.runtime.Inspect(readyCtx, containerID)
		if err == nil {
			if state.Status == core.StatusError || state.Status == core.StatusStopped {
				return state, errors.New("the container stopped right after it started")
			}
			if state.Status == core.StatusRunning && state.IP != "" {
				if s.ready == nil || s.ready(readyCtx, net.JoinHostPort(state.IP, strconv.Itoa(port))) == nil {
					return state, nil
				}
			}
		}
		select {
		case <-readyCtx.Done():
			return core.ContainerState{}, context.Cause(readyCtx)
		case <-ticker.C:
		}
	}
}

func (s *TaskService) failTask(ctx context.Context, task core.Task, cause error) (core.Task, error) {
	task.Status, task.Error = core.StatusError, cause.Error()
	persistCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if updated, err := s.tasks.Update(persistCtx, task); err == nil {
		task = updated
	}
	return task, fmt.Errorf("%w: %w", cause, core.ErrConflict)
}

func (s *TaskService) lockTask(slug, name string) (func(), error) {
	if err := core.ValidateTaskName(name); err != nil {
		return nil, err
	}
	if err := core.ValidateProjectSlug(slug); err != nil {
		return nil, err
	}
	key := slug + "/" + name
	s.locksMu.Lock()
	lock := s.locks[key]
	if lock == nil {
		lock = &sync.Mutex{}
		s.locks[key] = lock
	}
	s.locksMu.Unlock()
	lock.Lock()
	return lock.Unlock, nil
}
