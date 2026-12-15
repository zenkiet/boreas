package core

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type UserRole string

const (
	RoleAdmin UserRole = "admin"
	RoleUser  UserRole = "user"
)

func (UserRole) Enum() []any { return []any{RoleAdmin, RoleUser} }

type RegistryKind string

const (
	RegistryGHCR      RegistryKind = "ghcr"
	RegistryDockerHub RegistryKind = "dockerhub"
)

func (RegistryKind) Enum() []any { return []any{RegistryGHCR, RegistryDockerHub} }

type User struct {
	ID           uuid.UUID
	Username     string
	Email        string
	PasswordHash string
	Role         UserRole
	DisabledAt   *time.Time
	AvatarAt     *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u User) IsAdmin() bool  { return u.Role == RoleAdmin }
func (u User) Disabled() bool { return u.DisabledAt != nil }

type AuthToken struct {
	ID         uuid.UUID
	UserID     uuid.UUID
	Name       string
	Kind       TokenKind
	TokenHash  string
	Device     string
	ValidFrom  time.Time
	ExpiresAt  time.Time
	RevokedAt  *time.Time
	LastUsedAt *time.Time
	CreatedAt  time.Time
}

type TokenKind string

const (
	TokenKindSession TokenKind = "session"
	TokenKindAPI     TokenKind = "api"
)

type RegistryCredential struct {
	ID        uuid.UUID
	Name      string
	Registry  RegistryKind
	Username  string
	Token     string
	CreatedBy *uuid.UUID
	CreatedAt time.Time
}

type UserStore interface {
	List(context.Context) ([]User, error)
	Get(ctx context.Context, id uuid.UUID) (User, error)
	GetByUsername(ctx context.Context, username string) (User, error)
	GetByLogin(ctx context.Context, login string) (User, error)
	Count(context.Context) (int, error)
	Create(context.Context, User) (User, error)
	Update(context.Context, User) (User, error)
	SetAvatar(ctx context.Context, id uuid.UUID) (User, error)
	Delete(ctx context.Context, id uuid.UUID) error
}

type TokenStore interface {
	Create(context.Context, AuthToken) (AuthToken, error)
	ListAPITokens(ctx context.Context, userID uuid.UUID) ([]AuthToken, error)
	ListSessions(ctx context.Context, userID uuid.UUID) ([]AuthToken, error)
	GetByHash(ctx context.Context, hash string) (AuthToken, error)
	Touch(ctx context.Context, id uuid.UUID, expiresAt time.Time) error
	Revoke(ctx context.Context, hash string) error
	RevokeByID(ctx context.Context, userID, tokenID uuid.UUID, kind TokenKind) error
	RevokeSessions(ctx context.Context, userID uuid.UUID, keepHash string) error
	RevokeAllForUser(ctx context.Context, userID uuid.UUID) error
}

type CredentialStore interface {
	List(context.Context) ([]RegistryCredential, error)
	Get(ctx context.Context, id uuid.UUID) (RegistryCredential, error)
	Create(context.Context, RegistryCredential) (RegistryCredential, error)
	Update(context.Context, RegistryCredential) (RegistryCredential, error)
	Delete(ctx context.Context, id uuid.UUID) error
}
