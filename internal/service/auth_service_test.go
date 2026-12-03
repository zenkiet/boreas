package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/zenkiet/boreas/internal/core"
)

func newAuth(t *testing.T) (*AuthService, *fakeUserStore, *fakeTokenStore) {
	t.Helper()
	users, tokens := newFakeUserStore(), newFakeTokenStore()
	return NewAuthService(users, tokens), users, tokens
}

func newUser(t *testing.T, auth *AuthService, username string) core.User {
	t.Helper()
	user, err := auth.CreateUser(context.Background(), CreateUserInput{
		Username: username, Email: username + "@example.com", Password: "password123",
	})
	if err != nil {
		t.Fatal(err)
	}
	return user
}

func TestLoginAndAuthenticate(t *testing.T) {
	auth, _, tokens := newAuth(t)
	created, err := auth.CreateUser(context.Background(), CreateUserInput{
		Username: "alice", Email: "alice@example.com", Password: "correct-horse", Role: core.RoleAdmin,
	})
	if err != nil {
		t.Fatal(err)
	}
	if created.PasswordHash == "correct-horse" {
		t.Fatal("password was stored in plaintext")
	}

	token, user, err := auth.Login(context.Background(), "ALICE", "correct-horse", "")
	if err != nil {
		t.Fatal(err)
	}
	if token == "" || user.ID != created.ID {
		t.Fatalf("unexpected login result: %q %+v", token, user)
	}
	if stored, hashed := tokens.tokens[hashToken(token)]; !hashed || stored.ExpiresAt.Sub(stored.ValidFrom) != tokenTTL {
		t.Fatalf("the session must be stored by its hash only, for 30 days: %+v", stored)
	}

	authenticated, kind, err := auth.Authenticate(context.Background(), token)
	if err != nil || authenticated.ID != created.ID || kind != core.TokenKindSession {
		t.Fatalf("authenticate = %+v, %q, %v", authenticated, kind, err)
	}
}

func TestLoginRejectsBadCredentials(t *testing.T) {
	auth, _, _ := newAuth(t)
	newUser(t, auth, "bob")
	if _, _, err := auth.Login(context.Background(), "bob", "wrong", ""); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("got %v, want ErrUnauthorized", err)
	}
	if _, _, err := auth.Login(context.Background(), "nobody", "password123", ""); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("got %v, want ErrUnauthorized", err)
	}
}

func TestAuthenticateRejectsRevokedExpiredAndDisabled(t *testing.T) {
	auth, users, tokens := newAuth(t)
	user := newUser(t, auth, "dave")

	revoked, _, err := auth.Login(context.Background(), "dave", "password123", "")
	if err != nil {
		t.Fatal(err)
	}
	if err := auth.Logout(context.Background(), revoked); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.Authenticate(context.Background(), revoked); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("revoked token accepted: %v", err)
	}

	expired, _, err := auth.Login(context.Background(), "dave", "password123", "")
	if err != nil {
		t.Fatal(err)
	}
	stored := tokens.tokens[hashToken(expired)]
	stored.ExpiresAt = time.Now().Add(-time.Minute)
	tokens.tokens[hashToken(expired)] = stored
	if _, _, err := auth.Authenticate(context.Background(), expired); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("expired token accepted: %v", err)
	}

	active, _, err := auth.Login(context.Background(), "dave", "password123", "")
	if err != nil {
		t.Fatal(err)
	}
	disabled := users.users[user.ID]
	now := time.Now()
	disabled.DisabledAt = &now
	users.users[user.ID] = disabled
	if _, _, err := auth.Authenticate(context.Background(), active); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("token for a disabled user accepted: %v", err)
	}
	if _, _, err := auth.Login(context.Background(), "dave", "password123", ""); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("disabled user could log in: %v", err)
	}
}

func TestPasswordChangeRevokesExistingTokens(t *testing.T) {
	auth, _, _ := newAuth(t)
	user := newUser(t, auth, "erin")
	token, _, err := auth.Login(context.Background(), "erin", "password123", "")
	if err != nil {
		t.Fatal(err)
	}
	newPassword := "new-password-1"
	if _, err := auth.UpdateUser(context.Background(), user.ID, UpdateUserInput{Password: &newPassword}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.Authenticate(context.Background(), token); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("old token still valid after a password change: %v", err)
	}
}

func TestAuthenticateRenewsSessionsAndMarksUse(t *testing.T) {
	auth, _, tokens := newAuth(t)
	user := newUser(t, auth, "frank")
	ctx := context.Background()
	session, _, err := auth.Login(ctx, "frank", "password123", "iPhone")
	if err != nil {
		t.Fatal(err)
	}
	hash := hashToken(session)
	if tokens.tokens[hash].Device != "iPhone" {
		t.Fatalf("the session lost its device: %+v", tokens.tokens[hash])
	}
	stored := tokens.tokens[hash]
	stored.ExpiresAt = time.Now().Add(10 * 24 * time.Hour)
	tokens.tokens[hash] = stored
	if _, _, err := auth.Authenticate(ctx, session); err != nil {
		t.Fatal(err)
	}
	renewed := tokens.tokens[hash]
	if renewed.LastUsedAt == nil || time.Until(renewed.ExpiresAt) < tokenTTL-time.Minute {
		t.Fatalf("a session with 10 days left was not renewed: %+v", renewed)
	}

	recent := time.Now().Add(-30 * time.Second)
	renewed.LastUsedAt, renewed.ExpiresAt = &recent, time.Now().Add(20*24*time.Hour)
	tokens.tokens[hash] = renewed
	if _, _, err := auth.Authenticate(ctx, session); err != nil {
		t.Fatal(err)
	}
	if got := tokens.tokens[hash]; !got.LastUsedAt.Equal(recent) || !got.ExpiresAt.Equal(renewed.ExpiresAt) {
		t.Fatalf("a token used within the minute was written again: %+v", got)
	}

	now := time.Now().UTC()
	raw, created, err := auth.CreateAPIToken(ctx, user.ID, CreateAPITokenInput{Name: "ci", ValidFrom: now, ValidTo: now.Add(72 * time.Hour)})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.Authenticate(ctx, raw); err != nil {
		t.Fatal(err)
	}
	if got := tokens.tokens[hashToken(raw)]; got.LastUsedAt == nil || !got.ExpiresAt.Equal(created.ExpiresAt) {
		t.Fatalf("API token after use: %+v", got)
	}
}

func TestChangePasswordSignsOutOtherDevices(t *testing.T) {
	auth, users, _ := newAuth(t)
	user := newUser(t, auth, "gina")
	ctx := context.Background()
	here, _, _ := auth.Login(ctx, "gina", "password123", "Safari on Mac")
	there, _, _ := auth.Login(ctx, "gina", "password123", "iPhone")
	now := time.Now().UTC()
	ci, _, err := auth.CreateAPIToken(ctx, user.ID, CreateAPITokenInput{Name: "ci", ValidFrom: now, ValidTo: now.Add(time.Hour)})
	if err != nil {
		t.Fatal(err)
	}

	if err := auth.ChangePassword(ctx, users.users[user.ID], "wrong-password", "new-password-1", here); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("a wrong current password: got %v, want ErrInvalidInput (401 would sign the app out)", err)
	}
	if err := auth.ChangePassword(ctx, users.users[user.ID], "password123", "short", here); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("a short new password: got %v, want ErrInvalidInput", err)
	}
	if err := auth.ChangePassword(ctx, users.users[user.ID], "password123", "new-password-1", here); err != nil {
		t.Fatal(err)
	}
	for token, want := range map[string]bool{here: true, ci: true, there: false} {
		if _, _, err := auth.Authenticate(ctx, token); (err == nil) != want {
			t.Errorf("after the change, token works = %v, want %v", err == nil, want)
		}
	}
	if _, _, err := auth.Login(ctx, "gina", "new-password-1", ""); err != nil {
		t.Fatalf("the new password does not sign in: %v", err)
	}
}

func TestSessionsListAndSignOut(t *testing.T) {
	auth, _, _ := newAuth(t)
	user := newUser(t, auth, "hal")
	other := newUser(t, auth, "ivy")
	ctx := context.Background()
	here, _, _ := auth.Login(ctx, "hal", "password123", "Chrome on Windows")
	there, _, _ := auth.Login(ctx, "hal", "password123", "Android")
	third, _, _ := auth.Login(ctx, "hal", "password123", "iPad")

	sessions, err := auth.ListSessions(ctx, user.ID, here)
	if err != nil || len(sessions) != 3 {
		t.Fatalf("sessions = %+v, %v", sessions, err)
	}
	var current, android Session
	for _, s := range sessions {
		if s.Current {
			current = s
		}
		if s.Device == "Android" {
			android = s
		}
	}
	if current.Device != "Chrome on Windows" {
		t.Fatalf("current = %+v", current)
	}
	if err := auth.RevokeSession(ctx, other.ID, android.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("another user signed out hal's device: %v", err)
	}
	if err := auth.RevokeSession(ctx, user.ID, android.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.Authenticate(ctx, there); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("a signed-out device still works: %v", err)
	}
	if err := auth.RevokeOtherSessions(ctx, user.ID, here); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.Authenticate(ctx, third); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("another device survived signing out the others: %v", err)
	}
	if sessions, _ := auth.ListSessions(ctx, user.ID, here); len(sessions) != 1 || !sessions[0].Current {
		t.Fatalf("left signed in: %+v", sessions)
	}
}

func TestCreateListAuthenticateAndRevokeAPIToken(t *testing.T) {
	auth, _, tokens := newAuth(t)
	user := newUser(t, auth, "deployer")
	validFrom := time.Now().UTC().Add(-time.Minute)
	validTo := validFrom.Add(24 * time.Hour)
	raw, created, err := auth.CreateAPIToken(context.Background(), user.ID, CreateAPITokenInput{
		Name: " staging ", ValidFrom: validFrom, ValidTo: validTo,
	})
	if err != nil {
		t.Fatal(err)
	}
	if raw == "" || created.ID == uuid.Nil || created.Name != "staging" || created.Kind != core.TokenKindAPI {
		t.Fatalf("unexpected token: raw=%q metadata=%+v", raw, created)
	}
	if _, hashed := tokens.tokens[hashToken(raw)]; !hashed {
		t.Fatal("the API token must be stored by its hash only")
	}

	authenticated, kind, err := auth.Authenticate(context.Background(), raw)
	if err != nil || authenticated.ID != user.ID || kind != core.TokenKindAPI {
		t.Fatalf("unexpected authentication: user=%+v kind=%q err=%v", authenticated, kind, err)
	}
	if listed, err := auth.ListAPITokens(context.Background(), user.ID); err != nil || len(listed) != 1 || listed[0].ID != created.ID {
		t.Fatalf("listed tokens = %+v, %v", listed, err)
	}

	if err := auth.RevokeAPIToken(context.Background(), uuid.New(), created.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("another user revoked the token: %v", err)
	}
	if err := auth.RevokeAPIToken(context.Background(), user.ID, created.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.Authenticate(context.Background(), raw); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("revoked API token accepted: %v", err)
	}

	scheduled, _, err := auth.CreateAPIToken(context.Background(), user.ID, CreateAPITokenInput{
		Name: "future", ValidFrom: validTo, ValidTo: validTo.Add(time.Hour),
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.Authenticate(context.Background(), scheduled); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("scheduled API token accepted: %v", err)
	}
}

func TestCreateAPITokenValidation(t *testing.T) {
	auth, _, _ := newAuth(t)
	userID := uuid.New()
	now := time.Now().UTC()
	valid := CreateAPITokenInput{Name: "ci", ValidFrom: now, ValidTo: now.Add(time.Hour)}
	cases := map[string]CreateAPITokenInput{
		"empty name":       {Name: "  ", ValidFrom: valid.ValidFrom, ValidTo: valid.ValidTo},
		"long name":        {Name: strings.Repeat("x", 101), ValidFrom: valid.ValidFrom, ValidTo: valid.ValidTo},
		"missing from":     {Name: "ci", ValidTo: valid.ValidTo},
		"missing to":       {Name: "ci", ValidFrom: valid.ValidFrom},
		"reversed":         {Name: "ci", ValidFrom: valid.ValidTo, ValidTo: valid.ValidFrom},
		"same instant":     {Name: "ci", ValidFrom: valid.ValidFrom, ValidTo: valid.ValidFrom},
		"over ninety days": {Name: "ci", ValidFrom: now, ValidTo: now.Add(maxAPITokenTTL + time.Second)},
		"already expired":  {Name: "ci", ValidFrom: now.Add(-2 * time.Hour), ValidTo: now.Add(-time.Hour)},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, _, err := auth.CreateAPIToken(context.Background(), userID, in); !errors.Is(err, core.ErrInvalidInput) {
				t.Fatalf("got %v, want ErrInvalidInput", err)
			}
		})
	}

	valid.ValidTo = valid.ValidFrom.Add(maxAPITokenTTL)
	if _, _, err := auth.CreateAPIToken(context.Background(), userID, valid); err != nil {
		t.Fatalf("exactly 90 days must be accepted: %v", err)
	}
}

func TestCreateUserValidation(t *testing.T) {
	auth, _, _ := newAuth(t)
	cases := map[string]CreateUserInput{
		"no username": {Email: "a@b.c", Password: "password123"},
		"no email":    {Username: "x", Password: "password123"},
		"short":       {Username: "x", Email: "a@b.c", Password: "short"},
		"long":        {Username: "x", Email: "a@b.c", Password: strings.Repeat("a", 73)},
		"bad role":    {Username: "x", Email: "a@b.c", Password: "password123", Role: "superuser"},
	}
	for name, in := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := auth.CreateUser(context.Background(), in); !errors.Is(err, core.ErrInvalidInput) {
				t.Fatalf("got %v, want ErrInvalidInput", err)
			}
		})
	}
}

func TestEnsureAdminOnlySeedsEmptyDatabase(t *testing.T) {
	auth, users, _ := newAuth(t)
	created, err := auth.EnsureAdmin(context.Background(), "root", "root@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if !created || len(users.users) != 1 {
		t.Fatal("admin was not seeded")
	}
	for _, user := range users.users {
		if user.Role != core.RoleAdmin {
			t.Fatalf("seeded user is not an admin: %+v", user)
		}
	}

	created, err = auth.EnsureAdmin(context.Background(), "root2", "root2@example.com", "password123")
	if err != nil {
		t.Fatal(err)
	}
	if created || len(users.users) != 1 {
		t.Fatal("a second admin was seeded into a non-empty database")
	}
}

func TestAuthenticateRejectsUnknownToken(t *testing.T) {
	auth, _, _ := newAuth(t)
	if _, _, err := auth.Authenticate(context.Background(), ""); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("empty token: got %v", err)
	}
	if _, _, err := auth.Authenticate(context.Background(), "made-up"); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("unknown token: got %v", err)
	}
}

func TestDeleteUser(t *testing.T) {
	auth, _, _ := newAuth(t)
	user := newUser(t, auth, "frank")
	if err := auth.DeleteUser(context.Background(), user.ID); err != nil {
		t.Fatal(err)
	}
	if err := auth.DeleteUser(context.Background(), uuid.New()); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("got %v, want ErrNotFound", err)
	}
}

// The avatar is keyed by its owner, so replacing it leaves nothing behind, and deleting the user removes it.
func TestSetAvatar(t *testing.T) {
	ctx := context.Background()
	auth, _, _ := newAuth(t)
	user := newUser(t, auth, "grace")
	png := []byte("\x89PNG\r\n\x1a\n")
	if _, err := auth.SetAvatar(ctx, user, "image/png", png); !errors.Is(err, core.ErrConflict) {
		t.Fatalf("no bucket: %v, want ErrConflict", err)
	}
	objects := newFakeObjects()
	auth.Avatars = objects
	if _, err := auth.SetAvatar(ctx, user, "text/html; charset=utf-8", png); !errors.Is(err, core.ErrInvalidInput) {
		t.Fatalf("html: %v, want ErrInvalidInput", err)
	}
	updated, err := auth.SetAvatar(ctx, user, "image/png", png)
	if err != nil || updated.AvatarAt == nil {
		t.Fatalf("set: %+v %v", updated, err)
	}
	if body, mime, err := auth.Avatar(ctx, user.ID); err != nil || string(body) != string(png) || mime != "image/png" {
		t.Fatalf("get: %q %q %v", body, mime, err)
	}
	if err := auth.DeleteUser(ctx, user.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.Avatar(ctx, user.ID); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("after delete: %v, want ErrNotFound", err)
	}
}

func TestPairingSignsInOnceWithinTTL(t *testing.T) {
	auth, users, tokens := newAuth(t)
	alice := newUser(t, auth, "alice")
	ctx := context.Background()

	code, _ := auth.StartPairing(alice)
	token, user, err := auth.ClaimPairing(ctx, code, "")
	if err != nil || user.ID != alice.ID || tokens.tokens[hashToken(token)].Kind != core.TokenKindSession {
		t.Fatalf("claim = %+v, %v", user, err)
	}
	if _, _, err := auth.ClaimPairing(ctx, code, ""); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("a spent code = %v", err)
	}

	late, _ := auth.StartPairing(alice)
	auth.pairings[hashToken(late)] = pairing{userID: alice.ID, expires: time.Now().Add(-time.Second)}
	if _, _, err := auth.ClaimPairing(ctx, late, ""); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("an expired code = %v", err)
	}

	gone, _ := auth.StartPairing(alice)
	disabled, now := users.users[alice.ID], time.Now()
	disabled.DisabledAt = &now
	users.users[alice.ID] = disabled
	if _, _, err := auth.ClaimPairing(ctx, gone, ""); !errors.Is(err, core.ErrUnauthorized) {
		t.Fatalf("a disabled user's code = %v", err)
	}
}

func TestWatchPairingHearsItsClaimOnce(t *testing.T) {
	auth, _, _ := newAuth(t)
	alice, bob := newUser(t, auth, "alice"), newUser(t, auth, "bob")
	code, _ := auth.StartPairing(alice)
	if _, _, err := auth.WatchPairing(bob, code); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("bob watched alice's code: %v", err)
	}
	claimed, _, err := auth.WatchPairing(alice, code)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := auth.ClaimPairing(context.Background(), code, ""); err != nil {
		t.Fatal(err)
	}
	if _, heard := <-claimed; !heard {
		t.Fatal("the claim was not heard")
	}
	if _, open := <-claimed; open {
		t.Fatal("the watch stayed open")
	}
	if _, _, err := auth.WatchPairing(alice, code); !errors.Is(err, core.ErrNotFound) {
		t.Fatalf("a spent code = %v", err)
	}
}
