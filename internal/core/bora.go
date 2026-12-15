package core

import (
	"context"
	"maps"
	"regexp"
	"slices"
	"time"

	"github.com/google/uuid"
)

// CodeIndex reads indexed source code. A project's code is the search context named after it, and every call but Ask is
// confined to that context. A ref is a branch, tag or commit, and empty for the default branch.
type CodeIndex interface {
	Has(ctx context.Context, projects []string) []bool
	Search(ctx context.Context, project, query string) ([]CodeMatch, error)
	// Read lists a folder when path ends in /.
	Read(ctx context.Context, project, repo, ref, path string) (CodeFile, error)
	// Commits returns the newest commits at ref, which may be a range a..b, and how many there are in all.
	Commits(ctx context.Context, project, repo, ref, path, query string) ([]Commit, int, error)
	Diff(ctx context.Context, project, repo, base, head, path string) ([]CodeChange, error)
	Blame(ctx context.Context, project, repo, ref, path string) ([]BlameRange, error)
	// Ask has Sourcebot's agent answer, unconfined: it reads whatever its API key's user can, code and connected apps such as Jira.
	Ask(ctx context.Context, project, question string) (string, error)
}

type CodeMatch struct {
	Repo, Path string
	Line       int
	Snippet    string
}

type CodeFile struct {
	Repo, Path, Content, URL string
}

type Commit struct {
	Hash, Date, Author, Subject, Refs string
}

// CodeChange is one file a diff changed: Status is A, D, M or R, and Body holds its hunks.
type CodeChange struct {
	Path, Status, Body string
	Added, Removed     int
}

type BlameRange struct {
	Start, Lines int
	Commit       Commit
}

var repoName = regexp.MustCompile(`^[\w.-]+(/[\w.-]+)+$`)

// ValidRepoName accepts a repository as Sourcebot names it, such as github.com/org/repo.
func ValidRepoName(name string) bool { return len(name) <= 200 && repoName.MatchString(name) }

type ChatRole string

const (
	ChatUser      ChatRole = "user"
	ChatAssistant ChatRole = "assistant"
)

func (ChatRole) Enum() []any { return []any{ChatUser, ChatAssistant} }

type CodeSource struct {
	Repo string `json:"repo"`
	Path string `json:"path"`
	URL  string `json:"url,omitempty"`
}

type ChatMessage struct {
	Role    ChatRole
	Content string
}

// Tool is one thing the assistant may call; Run gets the model's JSON arguments and returns plain text for it.
type Tool struct {
	Name, Description string
	Params            map[string]any // JSON Schema of the arguments object
	Run               func(ctx context.Context, args string) string
	Final             bool
}

// Ask is one question; Data is text others wrote, kept out of the system message, and Delta streams the answer.
type Ask struct {
	System, Brief  string
	Clarify        bool
	Tools          []Tool
	Budget         int
	Rounds, Limit  int
	Finish         string
	History        []ChatMessage
	Question, Data string
	Images         []Image
	// ClarifyData replaces Data for screening, which has no tools to read with.
	ClarifyData string
	Delta       func(string)
	// Reset says the text streamed since the last reset led into a tool call.
	Reset func()
}

type BoraOp string

// BoraOps are the changes Bora may propose, each with the role the route that runs it requires.
var BoraOps = map[BoraOp]ProjectRole{
	"task.start": ProjectRoleOperator, "task.stop": ProjectRoleOperator, "task.restart": ProjectRoleOperator,
	"task.create": ProjectRoleMember, "task.delete": ProjectRoleMember, "task.update": ProjectRoleMember, "task.env": ProjectRoleMember,
	"member.add": ProjectRoleOwner, "member.role": ProjectRoleOwner, "member.remove": ProjectRoleOwner,
	"grant.add": ProjectRoleOwner, "grant.remove": ProjectRoleOwner, "project.update": ProjectRoleOwner, "project.delete": ProjectRoleOwner,
}

func (BoraOp) Enum() []any {
	ops := make([]any, 0, len(BoraOps))
	for _, op := range slices.Sorted(maps.Keys(BoraOps)) {
		ops = append(ops, op)
	}
	return ops
}

// BoraAction is a change Bora proposes; only the user's tap runs it, through the route that checks their role.
type BoraAction struct {
	Op                   BoraOp            `json:"op"`
	Project              string            `json:"project"`
	Task                 string            `json:"task,omitempty"`
	Reason               string            `json:"reason"`
	UserID               uuid.UUID         `json:"user_id,omitzero"`
	Username             string            `json:"username,omitempty"`
	Role                 ProjectRole       `json:"role,omitempty"`
	Name                 string            `json:"name,omitempty"`
	Description          string            `json:"description,omitempty"`
	Note                 string            `json:"note,omitempty"`
	DevStatus            DevStatus         `json:"dev_status,omitempty"`
	Image                string            `json:"image,omitempty"`
	Port                 int               `json:"port,omitempty"`
	AutoRestart          *bool             `json:"auto_restart,omitempty"`
	Volumes              map[string]string `json:"volumes,omitempty"`
	Set                  map[string]string `json:"set,omitempty"`
	Unset                []string          `json:"unset,omitempty"`
	DefaultImage         string            `json:"default_image,omitempty"`
	DefaultPort          int               `json:"default_port,omitempty"`
	DefaultEnvSet        map[string]string `json:"default_env_set,omitempty"`
	DefaultEnvUnset      []string          `json:"default_env_unset,omitempty"`
	RegistryCredentialID *uuid.UUID        `json:"registry_credential_id,omitempty"`
}

// BoraAbout is what a conversation is about; it never changes.
type BoraAbout struct {
	Kind    string    `json:"kind" enum:"fleet,project,task,alert,build,log"`
	Project string    `json:"project,omitempty" example:"demo"`
	Task    string    `json:"task,omitempty" example:"qa-1"`
	ID      uuid.UUID `json:"id,omitzero"`
	At      string    `json:"at,omitempty"`
	Line    string    `json:"line,omitempty" maxLength:"1000"`
}

type BoraMessage struct {
	Index   int          `json:"index"`
	Role    ChatRole     `json:"role"`
	Content string       `json:"content"`
	Say     string       `json:"say"`
	Actions []BoraAction `json:"actions"`
	Choices []string     `json:"choices"`
	Sources []CodeSource `json:"sources"`
	Ran     []string     `json:"ran"`
	Images  []uuid.UUID  `json:"images"`
	At      time.Time    `json:"at"`
}

type BoraPending struct {
	Question string      `json:"question"`
	Images   []uuid.UUID `json:"images"`
	Since    time.Time   `json:"since"`
}

type Image struct {
	MIME string
	Data []byte
}

// BoraConversation is one user's, hidden while a project its answers read is out of their reach.
type BoraConversation struct {
	ID, UserID           uuid.UUID
	ProjectID            *uuid.UUID
	About                BoraAbout
	Projects             []uuid.UUID
	Title                string
	Snippet              string        // set by a search
	Messages             []BoraMessage // set by Get
	Answering            *BoraPending
	CreatedAt, UpdatedAt time.Time
}

// BoraCursor pages conversations newest first; the zero value starts at the newest.
type BoraCursor struct {
	At time.Time
	ID uuid.UUID
}

// BoraStore sees only the user's own visible conversations, unless noted.
type BoraStore interface {
	// Save inserts a conversation with its first turn, or appends a later one.
	Save(ctx context.Context, c BoraConversation, turn []BoraMessage) error
	Get(ctx context.Context, userID uuid.UUID, admin bool, id uuid.UUID) (BoraConversation, error)
	// List with a query keeps conversations with a message holding each of its words as a prefix.
	List(ctx context.Context, userID uuid.UUID, admin bool, query string, before BoraCursor, limit int) ([]BoraConversation, error)
	// AddRan expects a checked conversation, and refuses an index that is not an answer with room left.
	AddRan(ctx context.Context, id uuid.UUID, index int, line string) error
	// Delete with a nil id removes every conversation of the user, hidden ones included; it returns their images.
	Delete(ctx context.Context, userID uuid.UUID, admin bool, id *uuid.UUID) ([]uuid.UUID, error)
}
