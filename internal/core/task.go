package core

import (
	"context"
	"errors"
	"io"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/google/uuid"
)

type TaskStatus string

const (
	StatusCreating TaskStatus = "creating"
	StatusRunning  TaskStatus = "running"
	StatusStopped  TaskStatus = "stopped"
	StatusError    TaskStatus = "error"
	StatusStarting TaskStatus = "starting"
	StatusUnknown  TaskStatus = "unknown"
)

// Enum publishes the allowed values to JSON Schema reflection.
func (TaskStatus) Enum() []any {
	return []any{StatusCreating, StatusStarting, StatusRunning, StatusStopped, StatusError, StatusUnknown}
}

type DevStatus string

const (
	DevInProgress DevStatus = "in_progress"
	DevBlocked    DevStatus = "blocked"
	DevReady      DevStatus = "ready"
)

func (DevStatus) Enum() []any { return []any{DevInProgress, DevBlocked, DevReady} }

func ValidateDevStatus(status DevStatus) error {
	switch status {
	case DevInProgress, DevBlocked, DevReady:
		return nil
	}
	return errors.Join(ErrInvalidInput, errors.New("dev status must be in_progress, blocked, or ready"))
}

// FormFactor is how a task is meant to be seen: a mobile app opens inside a phone frame on desktops.
type FormFactor string

const (
	FormFactorWeb    FormFactor = "web"
	FormFactorMobile FormFactor = "mobile"
)

func (FormFactor) Enum() []any { return []any{FormFactorWeb, FormFactorMobile} }

func ValidateFormFactor(f FormFactor) error {
	switch f {
	case FormFactorWeb, FormFactorMobile:
		return nil
	}
	return errors.Join(ErrInvalidInput, errors.New("form factor must be web or mobile"))
}

var taskNamePattern = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]{0,62}$`)

func ValidateTaskName(name string) error {
	if !taskNamePattern.MatchString(name) {
		return errors.Join(ErrInvalidInput, errors.New("task name must match ^[A-Za-z0-9][A-Za-z0-9._-]{0,62}$"))
	}
	return nil
}

// ValidateEnv rejects names Docker cannot express and those Boreas injects itself.
func ValidateEnv(env map[string]string) error {
	for key := range env {
		if key == "" || strings.ContainsAny(key, "=\x00") {
			return errors.Join(ErrInvalidInput, errors.New("environment variable names must be non-empty and contain neither '=' nor NUL"))
		}
		switch key {
		case "BOREAS_PROJECT", "BOREAS_TASK", "BOREAS_PORT", "BASE_HREF":
			return errors.Join(ErrInvalidInput, errors.New("environment variable is reserved by Boreas: "+key))
		}
	}
	return nil
}

type Task struct {
	ID              uuid.UUID
	ProjectID       uuid.UUID
	Name            string
	Description     string
	Note            string
	Image           string
	Status          TaskStatus
	DevStatus       DevStatus
	FormFactor      FormFactor
	PasswordHash    string
	Port            int
	ContainerID     string
	ContainerIP     string
	Labels          map[string]string
	Env             map[string]string
	Volumes         map[string]string
	Routes          []Route
	Assignees       []Assignee
	Build           Build
	Revision        Revision
	PendingRecreate bool
	Error           string
	CreatedAt       time.Time
	UpdatedAt       time.Time
}

// Spec requires projectSlug separately because it belongs to the project, not the task.
func (t Task) Spec(projectSlug string) ContainerSpec {
	return ContainerSpec{
		Project: projectSlug,
		Name:    t.Name,
		Image:   t.Image,
		Port:    t.Port,
		Labels:  maps.Clone(t.Labels),
		Env:     maps.Clone(t.Env),
		Volumes: maps.Clone(t.Volumes),
	}
}

func (t Task) Clone() Task {
	t.Labels = maps.Clone(t.Labels)
	t.Env = maps.Clone(t.Env)
	t.Volumes = maps.Clone(t.Volumes)
	t.Routes = slices.Clone(t.Routes)
	t.Assignees = slices.Clone(t.Assignees)
	return t
}

type BuildState string

const (
	BuildRunning  BuildState = "running"
	BuildSuccess  BuildState = "success"
	BuildFailure  BuildState = "failure"
	BuildCanceled BuildState = "canceled"
)

func (BuildState) Enum() []any { return []any{BuildRunning, BuildSuccess, BuildFailure, BuildCanceled} }

// Build is the latest report a CI pipeline sent for a task; the zero value means none yet.
type Build struct {
	State    BuildState `json:"state"`
	Stage    string     `json:"stage,omitempty"`
	Progress int        `json:"progress,omitempty"`
	URL      string     `json:"url,omitempty"`
	At       time.Time  `json:"at"`
}

func (b Build) Validate() error {
	link, err := url.Parse(b.URL)
	switch {
	case !slices.Contains([]BuildState{BuildRunning, BuildSuccess, BuildFailure, BuildCanceled}, b.State):
		return errors.Join(ErrInvalidInput, errors.New("build state must be running, success, failure, or canceled"))
	case utf8.RuneCountInString(b.Stage) > 100 || strings.ContainsFunc(b.Stage, unicode.IsControl):
		return errors.Join(ErrInvalidInput, errors.New("build stage must be at most 100 printable characters"))
	case b.Progress < 0 || b.Progress > 100:
		return errors.Join(ErrInvalidInput, errors.New("build progress must be between 0 and 100"))
	case b.URL != "" && (err != nil || len(b.URL) > 2048 || link.Host == "" || (link.Scheme != "http" && link.Scheme != "https")):
		return errors.Join(ErrInvalidInput, errors.New("build url must be an absolute http or https URL"))
	}
	return nil
}

// Revision is the commit a task's image was built from, as its pipeline reported it; the zero value means unknown.
type Revision struct {
	Repo     string `json:"repo,omitempty"`
	Commit   string `json:"commit,omitempty"`
	Previous string `json:"previous,omitempty"` // the commit the deploy before ran, from the same repo
}

var fullCommit = regexp.MustCompile(`^[0-9a-f]{40,64}$`)

func (r Revision) Validate() error {
	if (r.Repo != "" || r.Commit != "") && (!ValidRepoName(r.Repo) || !fullCommit.MatchString(r.Commit)) {
		return errors.Join(ErrInvalidInput, errors.New("repository and revision come together: the repository as Sourcebot names it, such as github.com/org/repo, and a full commit hash"))
	}
	return nil
}

// FleetTask is a task as one caller sees it across every project they reach.
type FleetTask struct {
	Task
	Role       ProjectRole
	LastDeploy *Notification // nil until the first deploy
}

type ContainerSpec struct {
	Project string
	Name    string
	Image   string
	Port    int
	Labels  map[string]string
	Env     map[string]string
	// Container path to a folder of the project in the shared volume.
	Volumes map[string]string
}

func (s ContainerSpec) Validate() error {
	if err := ValidateProjectSlug(s.Project); err != nil {
		return err
	}
	if err := ValidateTaskName(s.Name); err != nil {
		return err
	}
	if strings.TrimSpace(s.Image) == "" {
		return errors.Join(ErrInvalidInput, errors.New("image is required"))
	}
	if s.Port < 1 || s.Port > 65535 {
		return errors.Join(ErrInvalidInput, errors.New("port must be between 1 and 65535"))
	}
	if err := ValidateEnv(s.Env); err != nil {
		return err
	}
	for key := range s.Labels {
		switch key {
		case "managed-by", "project", "task":
			return errors.Join(ErrInvalidInput, errors.New("container label is reserved by Boreas: "+key))
		}
	}
	return ValidateVolumes(s.Volumes)
}

func ValidateVolumes(volumes map[string]string) error {
	for target, folder := range volumes {
		if !path.IsAbs(target) || path.Clean(target) != target || target == "/" ||
			folder == "" || folder == "." || folder == ".." || strings.Contains(folder, "/") {
			return errors.Join(ErrInvalidInput, errors.New("volume must map a clean absolute path other than / to a folder name: "+target))
		}
	}
	return nil
}

// Route forwards a path under a task's App URL to an address the browser cannot reach itself.
type Route struct {
	Path    string `json:"path" example:"/api"`
	URL     string `json:"url" example:"http://10.20.0.15:8080"`
	AnyCert bool   `json:"any_cert,omitzero"`
}

// RouteCheck holds Status when the address answered and Error when it did not.
type RouteCheck struct {
	Status int
	Error  string
	Took   time.Duration
}

const badRouteURL = "address must be http(s)://host[:port][/path]"

var routePathPattern = regexp.MustCompile(`^(/[A-Za-z0-9_-]+)+$`)

// CleanRoutes sorts routes by path; each error starts with the path as sent so the app can mark its row.
func CleanRoutes(routes []Route) ([]Route, error) {
	if len(routes) > 20 {
		return nil, errors.Join(ErrInvalidInput, errors.New("at most 20 routes"))
	}
	clean := make([]Route, 0, len(routes))
	for _, r := range routes {
		p := strings.TrimSuffix(r.Path, "/")
		u, err := CleanRouteURL(r.URL)
		reason := ""
		switch {
		case r.Path == "/":
			reason = "/ is the task itself"
		case len(p) > 64 || !routePathPattern.MatchString(p):
			reason = "path must start with / and use letters, digits, - and _"
		case slices.ContainsFunc(clean, func(c Route) bool { return c.Path == p }):
			reason = "path is taken"
		case err != nil:
			reason = badRouteURL
		}
		if reason != "" {
			return nil, errors.Join(ErrInvalidInput, errors.New(r.Path+": "+reason))
		}
		clean = append(clean, Route{Path: p, URL: u, AnyCert: r.AnyCert})
	}
	slices.SortFunc(clean, func(a, b Route) int { return strings.Compare(a.Path, b.Path) })
	return clean, nil
}

// CleanRouteURL drops dot segments and a trailing slash from the base path.
func CleanRouteURL(raw string) (string, error) {
	u, err := url.Parse(raw)
	if err != nil || len(raw) > 2048 || u.Scheme != "http" && u.Scheme != "https" || u.Hostname() == "" ||
		u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return "", errors.Join(ErrInvalidInput, errors.New(badRouteURL))
	}
	u.Path, u.RawPath = strings.TrimSuffix(path.Clean("/"+u.Path), "/"), ""
	return u.String(), nil
}

type ContainerState struct {
	Exists bool
	Status TaskStatus
	IP     string
	Error  string
}

type ContainerExit struct {
	ID, Project, Task string
	Code              int
	OOM               bool
}

type LogOptions struct {
	Tail   int
	Follow bool
	Since  time.Time // lines from then on; Tail still caps them unless Follow
}

type SystemStats struct {
	TotalTasks       int
	RunningTasks     int
	StoppedTasks     int
	TotalProjects    int
	TotalMemoryBytes int64
	CPUs             int
}

// TaskMetric is one live sample. CPUPercent is a rate, so the first sample of a stream
// reports 0; MemoryBytes excludes page cache to match `docker stats`.
type TaskMetric struct {
	Project        string    `json:"project"`
	TaskName       string    `json:"task"`
	CPUPercent     float64   `json:"cpu_percent"`
	MemoryBytes    int64     `json:"memory_bytes"`
	MemoryLimit    int64     `json:"memory_limit"`
	NetworkRXBytes int64     `json:"network_rx_bytes"`
	NetworkTXBytes int64     `json:"network_tx_bytes"`
	ObservedAt     time.Time `json:"observed_at"`
}

type ContainerRuntime interface {
	Pull(context.Context, string, *RegistryCredential) error
	Create(context.Context, ContainerSpec) (string, error)
	Recreate(context.Context, string, ContainerSpec) (string, error)
	Start(context.Context, string) error
	Stop(context.Context, string) error
	Remove(context.Context, string) error
	Folders(ctx context.Context, project string) ([]string, error)
	Inspect(context.Context, string) (ContainerState, error)
	Logs(context.Context, string, LogOptions) (io.ReadCloser, error)
	Host(context.Context) (memory int64, cpus int, err error)
	Stats(ctx context.Context, containerID string) (<-chan TaskMetric, error)
}

// TaskStore persists tasks whose names are unique only within a project.
type TaskStore interface {
	List(ctx context.Context, projectID, userID uuid.UUID, allTasks bool) ([]Task, error)
	ListAll(ctx context.Context) ([]Task, error)
	GetByName(ctx context.Context, projectID uuid.UUID, name string) (Task, error)
	Create(context.Context, Task) (Task, error)
	Update(context.Context, Task) (Task, error)
	SetBuild(ctx context.Context, id uuid.UUID, build Build) error
	Delete(ctx context.Context, id uuid.UUID) error
}

// RouteRegistry serves a task's container while it runs and its routes whether or not it does.
type RouteRegistry interface {
	Register(project, task, host string, port int) error
	Unregister(project, task string)
	SetRoutes(project, task string, routes []Route)
	SetLock(project, task, hash string)
	SetMobile(project, task string, mobile bool)
	Check(context.Context, Route) RouteCheck
}
