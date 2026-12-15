package core

import (
	"context"
	"errors"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
)

type ProjectRole string

const (
	ProjectRoleViewer   ProjectRole = "viewer"
	ProjectRoleOperator ProjectRole = "operator"
	ProjectRoleMember   ProjectRole = "member"
	ProjectRoleOwner    ProjectRole = "owner"
)

func (ProjectRole) Enum() []any {
	return []any{ProjectRoleViewer, ProjectRoleOperator, ProjectRoleMember, ProjectRoleOwner}
}

// Rank orders roles so authorization is one comparison; 0 marks an unknown or absent role.
func (r ProjectRole) Rank() int {
	return slices.Index([]ProjectRole{ProjectRoleViewer, ProjectRoleOperator, ProjectRoleMember, ProjectRoleOwner}, r) + 1
}

// Max keeps the higher role: a grant raises access and never lowers it.
func (r ProjectRole) Max(other ProjectRole) ProjectRole {
	if other.Rank() > r.Rank() {
		return other
	}
	return r
}

type NotificationStatus string

const (
	NotificationSuccess NotificationStatus = "success"
	NotificationFailure NotificationStatus = "failure"
	NotificationInfo    NotificationStatus = "info"
)

func (NotificationStatus) Enum() []any {
	return []any{NotificationSuccess, NotificationFailure, NotificationInfo}
}

type NotificationType string

const (
	NotificationDeployed      NotificationType = "deployed"
	NotificationDeployFailed  NotificationType = "deploy_failed"
	NotificationStatusChanged NotificationType = "status_changed"
	NotificationTaskCreated   NotificationType = "task_created"
	NotificationTaskAssigned  NotificationType = "task_assigned"
	NotificationBuildFailed   NotificationType = "build_failed"
	NotificationContainerDown NotificationType = "container_down"

	NotificationSpecAsking     NotificationType = "spec_asking"
	NotificationSpecConfirming NotificationType = "spec_confirming"
	NotificationSpecReady      NotificationType = "spec_ready"
	NotificationSpecFailed     NotificationType = "spec_failed"
)

func (NotificationType) Enum() []any {
	return []any{
		NotificationDeployed, NotificationDeployFailed, NotificationStatusChanged,
		NotificationTaskCreated, NotificationTaskAssigned, NotificationBuildFailed, NotificationContainerDown,
		NotificationSpecAsking, NotificationSpecConfirming, NotificationSpecReady, NotificationSpecFailed,
	}
}

// Status is the delivery severity: deploys and plans succeed or fail, builds and containers fail, everything else informs.
func (t NotificationType) Status() NotificationStatus {
	switch t {
	case NotificationDeployed, NotificationSpecReady:
		return NotificationSuccess
	case NotificationDeployFailed, NotificationBuildFailed, NotificationContainerDown, NotificationSpecFailed:
		return NotificationFailure
	}
	return NotificationInfo
}

type PushEvents string

const (
	PushImportant PushEvents = "important"
	PushAll       PushEvents = "all"
)

func (PushEvents) Enum() []any { return []any{PushImportant, PushAll} }

func ValidatePushToken(token string) error {
	if token == "" || len(token) > 4096 || strings.ContainsAny(token, ",/? \t\r\n") {
		return errors.Join(ErrInvalidInput,
			errors.New("push token must be 1-4096 bytes and contain no comma, slash, question mark, or whitespace"))
	}
	return nil
}

var projectSlugRegexp = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,62}$`)

func ValidateProjectSlug(slug string) error {
	if !projectSlugRegexp.MatchString(slug) {
		return errors.Join(ErrInvalidInput, errors.New("project slug must match ^[a-z0-9][a-z0-9-]{0,62}$"))
	}
	switch slug {
	case "api", "health", "metrics", "static", "admin", "legal":
		return errors.Join(ErrInvalidInput, errors.New("project slug is reserved: "+slug))
	}
	return nil
}

type Project struct {
	ID                   uuid.UUID
	Slug                 string
	Name                 string
	RegistryCredentialID *uuid.UUID
	DefaultImage         string
	DefaultPort          int
	DefaultEnv           map[string]string
	DefaultFormFactor    FormFactor
	CreatedBy            *uuid.UUID
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

type ProjectMember struct {
	ProjectID uuid.UUID
	UserID    uuid.UUID
	Username  string
	Role      ProjectRole
	AvatarAt  *time.Time
	CreatedAt time.Time
}

// TaskGrant raises one user's role on a single task above whatever the project gives them.
type TaskGrant struct {
	TaskID    uuid.UUID
	UserID    uuid.UUID
	Username  string
	Role      ProjectRole
	CreatedAt time.Time
}

// Assignee is a person on a task: their task grant, read with who they are.
type Assignee struct {
	UserID   uuid.UUID   `json:"user_id"`
	Username string      `json:"username"`
	AvatarAt *time.Time  `json:"avatar_at,omitempty"`
	Role     ProjectRole `json:"role"`
}

// ProjectAccess is one caller's effective reach in one project.
type ProjectAccess struct {
	Project  Project
	UserID   uuid.UUID
	Role     ProjectRole // effective role for the requested task, or for the project envelope
	AllTasks bool        // members and admins; grantees reach only what they were granted
}

type Notification struct {
	ID        uuid.UUID
	ProjectID uuid.UUID
	Project   string // slug, filled in on reads
	TaskName  string
	Type      NotificationType
	Status    NotificationStatus
	Title     string
	Body      string
	UserID    *uuid.UUID // its one recipient; nil reaches everyone who sees the task
	ActorID   *uuid.UUID
	Actor     string
	SpecID    *uuid.UUID
	Seen      bool
	CreatedAt time.Time
}

type ProjectStore interface {
	List(context.Context) ([]Project, error)
	ListForUser(ctx context.Context, userID uuid.UUID) ([]ProjectAccess, error)
	GetBySlug(ctx context.Context, slug string) (Project, error)
	Create(context.Context, Project) (Project, error)
	Update(context.Context, Project) (Project, error)
	Delete(ctx context.Context, id uuid.UUID) error
	Count(context.Context) (int, error)

	ListMembers(ctx context.Context, projectID uuid.UUID) ([]ProjectMember, error)
	GetMember(ctx context.Context, projectID, userID uuid.UUID) (ProjectMember, error)
	AddMember(context.Context, ProjectMember) error
	RemoveMember(ctx context.Context, projectID, userID uuid.UUID) error
}

type NotificationStore interface {
	List(ctx context.Context, userID uuid.UUID, admin bool, projectID, before *uuid.UUID, limit int) ([]Notification, error)
	Get(ctx context.Context, userID uuid.UUID, admin bool, id uuid.UUID) (Notification, error)
	MarkSeen(ctx context.Context, userID uuid.UUID, admin bool, ids []uuid.UUID) error
	MarkUnseen(ctx context.Context, id, userID uuid.UUID) error
	LastDeploys(context.Context) (map[uuid.UUID]Notification, error)
}

type GrantStore interface {
	Role(ctx context.Context, projectID, userID uuid.UUID, taskName string) (ProjectRole, error)
	AnyInProject(ctx context.Context, projectID, userID uuid.UUID) (bool, error)
	ForUser(ctx context.Context, userID uuid.UUID) (map[uuid.UUID]ProjectRole, error)
	ListForTask(ctx context.Context, taskID uuid.UUID) ([]TaskGrant, error)
	Grant(context.Context, TaskGrant) error
	Revoke(ctx context.Context, taskID, userID uuid.UUID) error
}
