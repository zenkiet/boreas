package httptransport

import (
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/zenkiet/boreas/internal/core"
	"github.com/zenkiet/boreas/internal/service"
	"golang.org/x/sync/singleflight"
)

type dirSnapshot struct {
	version uint64
	raw     []byte
	gzipped []byte
	etag    string
}

type Handler struct {
	tasks         TaskService
	auth          AuthService
	projects      ProjectService
	bora          BoraService
	push          PushStore
	events        *Hub
	publicStreams chan struct{}
	dirSnap       atomic.Pointer[dirSnapshot]
	dirGroup      singleflight.Group
	version       string
	logger        *slog.Logger
}

var succeeded = successResponse{Success: true}

func (h *Handler) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{Status: "healthy", Service: "boreas", Version: h.version})
}

func (h *Handler) stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.tasks.SystemStats(r.Context())
	h.reply(w, http.StatusOK, systemStatsDTO{
		TotalTasks: stats.TotalTasks, RunningTasks: stats.RunningTasks,
		StoppedTasks: stats.StoppedTasks, TotalProjects: stats.TotalProjects,
		TotalMemoryMB: float64(stats.TotalMemoryBytes) / (1024 * 1024), CPUs: stats.CPUs,
	}, err)
}

func (h *Handler) login(w http.ResponseWriter, r *http.Request) {
	var req loginRequest
	if !decode(w, r, &req) {
		return
	}
	token, user, err := h.auth.Login(r.Context(), req.Username, req.Password, deviceLabel(r.UserAgent()))
	h.reply(w, http.StatusOK, loginResponse{Token: token, User: userFromCore(user)}, err)
}

func (h *Handler) startPairing(w http.ResponseWriter, r *http.Request) {
	code, expires := h.auth.StartPairing(userFrom(r.Context()))
	h.reply(w, http.StatusCreated, pairingResponse{Code: code, ExpiresAt: expires}, nil)
}

func (h *Handler) claimPairing(w http.ResponseWriter, r *http.Request) {
	var req pairingCodeRequest
	if !decode(w, r, &req) {
		return
	}
	token, user, err := h.auth.ClaimPairing(r.Context(), req.Code, deviceLabel(r.UserAgent()))
	h.reply(w, http.StatusOK, loginResponse{Token: token, User: userFromCore(user)}, err)
}

func (h *Handler) watchPairing(w http.ResponseWriter, r *http.Request) {
	var req pairingCodeRequest
	if !decode(w, r, &req) {
		return
	}
	claimed, expires, err := h.auth.WatchPairing(userFrom(r.Context()), req.Code)
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	ctx, cancel := context.WithDeadline(r.Context(), expires)
	defer cancel()
	sse(w, r.WithContext(ctx), claimed, func(struct{}) (string, any) { return "claimed", struct{}{} })
}

func (h *Handler) logout(w http.ResponseWriter, r *http.Request) {
	h.reply(w, http.StatusOK, succeeded, h.auth.Logout(r.Context(), bearerToken(r)))
}

func (h *Handler) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, userResponse{User: userFromCore(userFrom(r.Context()))})
}

func (h *Handler) changePassword(w http.ResponseWriter, r *http.Request) {
	var req changePasswordRequest
	if !decode(w, r, &req) {
		return
	}
	err := h.auth.ChangePassword(r.Context(), userFrom(r.Context()), req.CurrentPassword, req.NewPassword, bearerToken(r))
	h.reply(w, http.StatusOK, succeeded, err)
}

func (h *Handler) listSessions(w http.ResponseWriter, r *http.Request) {
	sessions, err := h.auth.ListSessions(r.Context(), userFrom(r.Context()).ID, bearerToken(r))
	result := convert(sessions, func(s service.Session) sessionDTO {
		return sessionDTO{
			ID: s.ID, Device: s.Device, CreatedAt: s.CreatedAt, LastUsedAt: s.LastUsedAt,
			ExpiresAt: s.ExpiresAt, Current: s.Current,
		}
	})
	h.reply(w, http.StatusOK, sessionsResponse{Sessions: result, Total: len(result)}, err)
}

func (h *Handler) revokeSession(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		h.reply(w, http.StatusOK, succeeded, h.auth.RevokeSession(r.Context(), userFrom(r.Context()).ID, id))
	}
}

func (h *Handler) revokeOtherSessions(w http.ResponseWriter, r *http.Request) {
	h.reply(w, http.StatusOK, succeeded, h.auth.RevokeOtherSessions(r.Context(), userFrom(r.Context()).ID, bearerToken(r)))
}

func (h *Handler) setAvatar(w http.ResponseWriter, r *http.Request) {
	if body, mime, ok := h.readImage(w, r); ok {
		user, err := h.auth.SetAvatar(r.Context(), userFrom(r.Context()), mime, body)
		h.reply(w, http.StatusOK, userResponse{User: userFromCore(user)}, err)
	}
}

func (h *Handler) getAvatar(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		body, mime, err := h.auth.Avatar(r.Context(), id)
		h.writeImage(w, body, mime, err)
	}
}

func (h *Handler) createAPIToken(w http.ResponseWriter, r *http.Request) {
	var req createAPITokenRequest
	if !decode(w, r, &req) {
		return
	}
	raw, token, err := h.auth.CreateAPIToken(r.Context(), userFrom(r.Context()).ID, service.CreateAPITokenInput{
		Name: req.Name, ValidFrom: req.ValidFrom, ValidTo: req.ValidTo,
	})
	h.reply(w, http.StatusCreated, createAPITokenResponse{Token: raw, APIToken: apiTokenFromCore(token, time.Now().UTC())}, err)
}

func (h *Handler) listAPITokens(w http.ResponseWriter, r *http.Request) {
	tokens, err := h.auth.ListAPITokens(r.Context(), userFrom(r.Context()).ID)
	now := time.Now().UTC()
	result := convert(tokens, func(t core.AuthToken) apiTokenDTO { return apiTokenFromCore(t, now) })
	h.reply(w, http.StatusOK, apiTokensResponse{APITokens: result, Total: len(result)}, err)
}

func (h *Handler) revokeAPIToken(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	h.reply(w, http.StatusOK, succeeded, h.auth.RevokeAPIToken(r.Context(), userFrom(r.Context()).ID, id))
}

func (h *Handler) subscribePush(w http.ResponseWriter, r *http.Request) {
	var req pushSubscriptionRequest
	if !decode(w, r, &req) {
		return
	}
	if err := core.ValidatePushToken(req.Token); err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	events := cmp.Or(req.Events, core.PushImportant)
	if events != core.PushImportant && events != core.PushAll {
		writeServiceError(w, h.logger, errors.Join(core.ErrInvalidInput, errors.New("events must be important or all")))
		return
	}
	h.reply(w, http.StatusCreated, succeeded, h.push.Create(r.Context(), userFrom(r.Context()).ID, req.Token, events))
}

func (h *Handler) unsubscribePush(w http.ResponseWriter, r *http.Request) {
	token := r.PathValue("token")
	if err := core.ValidatePushToken(token); err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	h.reply(w, http.StatusOK, succeeded, h.push.Delete(r.Context(), userFrom(r.Context()).ID, token))
}

func (h *Handler) listUsers(w http.ResponseWriter, r *http.Request) {
	users, err := h.auth.ListUsers(r.Context())
	result := convert(users, userFromCore)
	h.reply(w, http.StatusOK, usersResponse{Users: result, Total: len(result)}, err)
}

func (h *Handler) createUser(w http.ResponseWriter, r *http.Request) {
	var req createUserRequest
	if !decode(w, r, &req) {
		return
	}
	user, err := h.auth.CreateUser(r.Context(), service.CreateUserInput{
		Username: req.Username, Email: req.Email, Password: req.Password, Role: req.Role,
	})
	h.reply(w, http.StatusCreated, userResponse{User: userFromCore(user)}, err)
}

func (h *Handler) updateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req updateUserRequest
	if !decode(w, r, &req) {
		return
	}
	user, err := h.auth.UpdateUser(r.Context(), id, service.UpdateUserInput{
		Email: req.Email, Password: req.Password, Role: req.Role, Disabled: req.Disabled,
	})
	h.reply(w, http.StatusOK, userResponse{User: userFromCore(user)}, err)
}

func (h *Handler) deleteUser(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if id == userFrom(r.Context()).ID {
		writeJSON(w, http.StatusConflict, errorResponse{Error: "cannot delete your own account"})
		return
	}
	h.reply(w, http.StatusOK, succeeded, h.auth.DeleteUser(r.Context(), id))
}

func (h *Handler) listCredentials(w http.ResponseWriter, r *http.Request) {
	credentials, err := h.projects.ListCredentials(r.Context())
	result := convert(credentials, credentialFromCore)
	h.reply(w, http.StatusOK, credentialsResponse{Credentials: result, Total: len(result)}, err)
}

func (h *Handler) createCredential(w http.ResponseWriter, r *http.Request) {
	var req createCredentialRequest
	if !decode(w, r, &req) {
		return
	}
	credential, err := h.projects.CreateCredential(r.Context(), userFrom(r.Context()), service.CreateCredentialInput{
		Name: req.Name, Registry: req.Registry, Username: req.Username, Token: req.Token,
	})
	h.reply(w, http.StatusCreated, credentialResponse{Credential: credentialFromCore(credential)}, err)
}

func (h *Handler) updateCredential(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req updateCredentialRequest
	if !decode(w, r, &req) {
		return
	}
	credential, err := h.projects.UpdateCredential(r.Context(), id, service.UpdateCredentialInput{
		Username: req.Username, Token: req.Token,
	})
	h.reply(w, http.StatusOK, credentialResponse{Credential: credentialFromCore(credential)}, err)
}

func (h *Handler) deleteCredential(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	h.reply(w, http.StatusOK, succeeded, h.projects.DeleteCredential(r.Context(), id))
}

func (h *Handler) listProjects(w http.ResponseWriter, r *http.Request) {
	accesses, fleet, err := h.projects.Fleet(r.Context(), userFrom(r.Context()))
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	bora, images := h.bora.BoraEnabled(), h.bora.BoraImagesEnabled()
	served := h.bora.BoraServes(r.Context(), accesses)
	result := make([]fleetProjectDTO, len(accesses))
	for i, acc := range accesses {
		tasks := make([]fleetTaskDTO, len(fleet[acc.Project.ID]))
		for j, task := range fleet[acc.Project.ID] {
			tasks[j] = fleetTaskDTO{
				Name: task.Name, Description: task.Description, Image: task.Image,
				Status: task.Status, Error: task.Error, DevStatus: task.DevStatus, MyRole: task.Role, Build: task.Build,
				Assignees: task.Assignees,
			}
			if task.LastDeploy != nil {
				tasks[j].LastDeploy = &lastDeployDTO{Status: task.LastDeploy.Status, At: task.LastDeploy.CreatedAt}
			}
		}
		result[i] = fleetProjectDTO{projectDTO: projectFromCore(acc.Project, acc.Role), Tasks: tasks, Bora: bora && served[i], BoraImages: images && served[i]}
	}
	writeCachedJSON(w, r, projectsResponse{Projects: result, Total: len(result), CodeSearch: h.bora.CodeSearchEnabled()})
}

func (h *Handler) buildDirSnapshot(ctx context.Context, version uint64) (*dirSnapshot, error) {
	projects, tasks, err := h.projects.Directory(ctx)
	if err != nil {
		return nil, err
	}
	grouped := make(map[uuid.UUID][]publicTaskDTO, len(projects))
	for _, task := range tasks {
		grouped[task.ProjectID] = append(grouped[task.ProjectID], publicTask(task))
	}
	result := make([]publicProjectDTO, len(projects))
	for i, project := range projects {
		list := grouped[project.ID]
		if list == nil {
			list = []publicTaskDTO{}
		}
		result[i] = publicProjectDTO{Slug: project.Slug, Name: project.Name, Tasks: list}
	}
	var raw bytes.Buffer
	_ = json.NewEncoder(&raw).Encode(publicProjectsResponse{Projects: result, Total: len(result)})
	rawBytes := raw.Bytes()

	var gzBuf bytes.Buffer
	gz := gzipPool.Get().(*gzip.Writer)
	gz.Reset(&gzBuf)
	_, _ = gz.Write(rawBytes)
	_ = gz.Close()
	gz.Reset(nil)
	gzipPool.Put(gz)

	return &dirSnapshot{
		version: version,
		raw:     rawBytes,
		gzipped: gzBuf.Bytes(),
		etag:    etagOf(rawBytes),
	}, nil
}

func (h *Handler) publicProjects(w http.ResponseWriter, r *http.Request) {
	var snap *dirSnapshot
	if h.events != nil {
		ver := h.events.PublicVersion()
		if cached := h.dirSnap.Load(); cached != nil && cached.version == ver {
			snap = cached
		} else {
			v, err, _ := h.dirGroup.Do("dir", func() (any, error) {
				loadVer := h.events.PublicVersion()
				if cur := h.dirSnap.Load(); cur != nil && cur.version == loadVer {
					return cur, nil
				}
				ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 15*time.Second)
				defer cancel()
				built, err := h.buildDirSnapshot(ctx, loadVer)
				if err != nil {
					return nil, err
				}
				if h.events.PublicVersion() == loadVer {
					h.dirSnap.Store(built)
				}
				return built, nil
			})
			if err != nil {
				writeServiceError(w, h.logger, err)
				return
			}
			snap = v.(*dirSnapshot)
		}
	} else {
		var err error
		snap, err = h.buildDirSnapshot(r.Context(), 0)
		if err != nil {
			writeServiceError(w, h.logger, err)
			return
		}
	}

	header := w.Header()
	header.Set("ETag", snap.etag)
	header.Set("Cache-Control", "no-cache")
	if matchesETag(r, snap.etag) {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	header.Set("Content-Type", "application/json; charset=utf-8")
	if r.Method != http.MethodHead && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		header.Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(snap.gzipped)
		return
	}
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(snap.raw)
}

func (h *Handler) createProject(w http.ResponseWriter, r *http.Request) {
	var req createProjectRequest
	if !decode(w, r, &req) {
		return
	}
	project, err := h.projects.Create(r.Context(), userFrom(r.Context()), service.CreateProjectInput{
		Slug: req.Slug, Name: req.Name, RegistryCredentialID: req.RegistryCredentialID,
		DefaultImage: req.DefaultImage, DefaultPort: req.DefaultPort, DefaultEnv: req.DefaultEnv,
		DefaultFormFactor: req.DefaultFormFactor,
	})
	h.reply(w, http.StatusCreated, projectResponse{Project: projectFromCore(project, core.ProjectRoleOwner)}, err)
}

func (h *Handler) getProject(w http.ResponseWriter, r *http.Request) {
	acc := accessFrom(r.Context())
	dto := projectFromCore(acc.Project, acc.Role)
	if !acc.AllTasks {
		// Task form defaults may carry project secrets, so grantees do not receive them.
		dto.DefaultEnv = map[string]string{}
	}
	writeJSON(w, http.StatusOK, projectResponse{Project: dto})
}

func (h *Handler) updateProject(w http.ResponseWriter, r *http.Request) {
	var req updateProjectRequest
	if !decode(w, r, &req) {
		return
	}
	in := service.UpdateProjectInput{
		Name: req.Name, DefaultImage: req.DefaultImage,
		DefaultPort: req.DefaultPort, DefaultEnv: req.DefaultEnv, DefaultFormFactor: req.DefaultFormFactor,
	}
	if req.RegistryCredentialID.Set {
		in.RegistryCredentialID = &req.RegistryCredentialID.Value
	}
	project, err := h.projects.Update(r.Context(), r.PathValue("project"), in)
	h.reply(w, http.StatusOK, projectResponse{Project: projectFromCore(project, accessFrom(r.Context()).Role)}, err)
}

func (h *Handler) deleteProject(w http.ResponseWriter, r *http.Request) {
	h.reply(w, http.StatusOK, succeeded, h.projects.Delete(r.Context(), r.PathValue("project")))
}

func (h *Handler) listMembers(w http.ResponseWriter, r *http.Request) {
	members, err := h.projects.ListMembers(r.Context(), r.PathValue("project"))
	result := convert(members, func(m core.ProjectMember) memberDTO {
		return memberDTO{UserID: m.UserID, Username: m.Username, Role: m.Role, AvatarAt: m.AvatarAt, CreatedAt: m.CreatedAt}
	})
	h.reply(w, http.StatusOK, membersResponse{Members: result, Total: len(result)}, err)
}

// Serves both feeds: only the project route scopes the list to its project.
func (h *Handler) listNotifications(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()
	limit := 50
	if raw := query.Get("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > 200 {
			writeBadRequest(w)
			return
		}
		limit = parsed
	}
	var projectID, before *uuid.UUID
	if raw := query.Get("before"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			writeBadRequest(w)
			return
		}
		before = &id
	}
	if r.PathValue("project") != "" {
		projectID = new(accessFrom(r.Context()).Project.ID)
	}
	notifications, err := h.projects.Notifications(r.Context(), userFrom(r.Context()), projectID, before, limit)
	result := convert(notifications, func(n core.Notification) notificationDTO {
		return notificationDTO{
			ID: n.ID, Project: n.Project, TaskName: n.TaskName, Type: n.Type, Status: n.Status,
			Title: n.Title, Body: n.Body, Actor: n.Actor, SpecID: n.SpecID, Seen: n.Seen, CreatedAt: n.CreatedAt,
		}
	})
	h.reply(w, http.StatusOK, notificationsResponse{Notifications: result, Total: len(result)}, err)
}

func (h *Handler) markNotificationsSeen(w http.ResponseWriter, r *http.Request) {
	var req markSeenRequest
	if !decode(w, r, &req) {
		return
	}
	if len(req.IDs) == 0 || len(req.IDs) > 200 {
		writeBadRequest(w)
		return
	}
	h.reply(w, http.StatusOK, succeeded, h.projects.MarkNotificationsSeen(r.Context(), userFrom(r.Context()), req.IDs))
}

func (h *Handler) markNotificationSeen(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	h.reply(w, http.StatusOK, succeeded,
		h.projects.MarkNotificationsSeen(r.Context(), userFrom(r.Context()), []uuid.UUID{id}))
}

func (h *Handler) markNotificationUnseen(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	h.reply(w, http.StatusOK, succeeded, h.projects.MarkNotificationUnseen(r.Context(), accessFrom(r.Context()), id))
}

func (h *Handler) addMember(w http.ResponseWriter, r *http.Request) {
	var req addMemberRequest
	if !decode(w, r, &req) {
		return
	}
	userID, err := req.UserID, error(nil)
	if userID == uuid.Nil {
		userID, err = h.projects.FindPerson(r.Context(), req.User)
	}
	if err == nil {
		err = h.projects.AddMember(r.Context(), r.PathValue("project"), userID, cmp.Or(req.Role, core.ProjectRoleMember))
	}
	h.reply(w, http.StatusOK, succeeded, err)
}

func (h *Handler) removeMember(w http.ResponseWriter, r *http.Request) {
	if userID, ok := pathUUID(w, r, "userID"); ok {
		h.reply(w, http.StatusOK, succeeded, h.projects.RemoveMember(r.Context(), r.PathValue("project"), userID))
	}
}

func (h *Handler) listGrants(w http.ResponseWriter, r *http.Request) {
	grants, err := h.projects.ListGrants(r.Context(), r.PathValue("project"), r.PathValue("name"))
	result := convert(grants, func(g core.TaskGrant) grantDTO {
		return grantDTO{UserID: g.UserID, Username: g.Username, Role: g.Role, CreatedAt: g.CreatedAt}
	})
	h.reply(w, http.StatusOK, grantsResponse{Grants: result, Total: len(result)}, err)
}

func (h *Handler) grantTask(w http.ResponseWriter, r *http.Request) {
	var req grantRequest
	if !decode(w, r, &req) {
		return
	}
	h.reply(w, http.StatusOK, succeeded, h.projects.Grant(r.Context(), r.PathValue("project"), r.PathValue("name"),
		req.UserID, cmp.Or(req.Role, core.ProjectRoleViewer)))
}

func (h *Handler) revokeGrant(w http.ResponseWriter, r *http.Request) {
	if userID, ok := pathUUID(w, r, "userID"); ok {
		h.reply(w, http.StatusOK, succeeded,
			h.projects.Revoke(r.Context(), r.PathValue("project"), r.PathValue("name"), userID))
	}
}

func (h *Handler) listFolders(w http.ResponseWriter, r *http.Request) {
	folders, err := h.tasks.Folders(r.Context(), r.PathValue("project"))
	h.reply(w, http.StatusOK, foldersResponse{Folders: folders, Total: len(folders)}, err)
}

func (h *Handler) startConversation(w http.ResponseWriter, r *http.Request) {
	var req startConversationRequest
	if decode(w, r, &req) {
		events, err := h.bora.StartBora(r.Context(), userFrom(r.Context()), req.About, req.Question, req.Screen, req.Images...)
		h.streamTurn(w, r, events, err)
	}
}

func (h *Handler) askConversation(w http.ResponseWriter, r *http.Request) {
	var req askConversationRequest
	if id, ok := pathID(w, r); ok && decode(w, r, &req) {
		events, err := h.bora.AskBora(r.Context(), userFrom(r.Context()), id, req.Question, req.Screen, req.Images...)
		h.streamTurn(w, r, events, err)
	}
}

// streamTurn answers a failure before the stream with a plain status.
func (h *Handler) streamTurn(w http.ResponseWriter, r *http.Request, events <-chan service.BoraEvent, err error) {
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	sse(w, r, events, h.boraEvent)
}

func (h *Handler) uploadBoraImage(w http.ResponseWriter, r *http.Request) {
	if body, mime, ok := h.readImage(w, r); ok {
		id, err := h.bora.UploadBoraImage(r.Context(), userFrom(r.Context()), mime, body)
		h.reply(w, http.StatusCreated, boraImageResponse{ID: id}, err)
	}
}

func (h *Handler) getBoraImage(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		body, mime, err := h.bora.BoraImage(r.Context(), userFrom(r.Context()), id)
		h.writeImage(w, body, mime, err)
	}
}

// readImage types an upload by its bytes, never by the header the client sent.
func (h *Handler) readImage(w http.ResponseWriter, r *http.Request) ([]byte, string, bool) {
	body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxImageBytes))
	if err != nil {
		if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
			writeServiceError(w, h.logger, errors.Join(core.ErrInvalidInput, errors.New("image must be at most 5 MiB")))
			return nil, "", false
		}
		writeServiceError(w, h.logger, err)
		return nil, "", false
	}
	return body, http.DetectContentType(body), true
}

func (h *Handler) writeImage(w http.ResponseWriter, body []byte, mime string, err error) {
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	w.Header().Set("Content-Type", mime)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	// A Bora image never changes, and clients version an avatar's URL with avatar_at.
	w.Header().Set("Cache-Control", "private, max-age=86400")
	_, _ = w.Write(body)
}

func (h *Handler) followConversation(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if events := h.bora.FollowBora(r.Context(), userFrom(r.Context()), id); events != nil {
		sse(w, r, events, h.boraEvent)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (h *Handler) stopConversation(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		h.bora.StopBora(userFrom(r.Context()), id)
		w.WriteHeader(http.StatusNoContent)
	}
}

func (h *Handler) listConversations(w http.ResponseWriter, r *http.Request) {
	limit, err := strconv.Atoi(cmp.Or(r.URL.Query().Get("limit"), "50"))
	if err != nil {
		writeBadRequest(w)
		return
	}
	h.conversations(w, r, "", r.URL.Query().Get("before"), limit)
}

func (h *Handler) searchConversations(w http.ResponseWriter, r *http.Request) {
	var req searchConversationsRequest
	if decode(w, r, &req) {
		h.conversations(w, r, req.Query, req.Before, cmp.Or(req.Limit, 50))
	}
}

func (h *Handler) conversations(w http.ResponseWriter, r *http.Request, query, before string, limit int) {
	list, next, err := h.bora.BoraConversations(r.Context(), userFrom(r.Context()), query, before, limit)
	h.reply(w, http.StatusOK, conversationsResponse{Conversations: convert(list, conversationItemFromCore), Next: next}, err)
}

func (h *Handler) getConversation(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		c, err := h.bora.BoraConversation(r.Context(), userFrom(r.Context()), id)
		messages := c.Messages
		if messages == nil {
			messages = []core.BoraMessage{}
		}
		h.reply(w, http.StatusOK, conversationResponse{Conversation: conversationDTO{
			ID: c.ID, Title: c.Title, About: c.About, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt, Answering: c.Answering, Messages: messages,
		}}, err)
	}
}

func (h *Handler) addRan(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	index, err := strconv.Atoi(r.PathValue("index"))
	if err != nil {
		writeBadRequest(w)
		return
	}
	var req ranRequest
	if decode(w, r, &req) {
		h.noContent(w, h.bora.AddBoraRan(r.Context(), userFrom(r.Context()), id, index, req.Line))
	}
}

func (h *Handler) deleteConversation(w http.ResponseWriter, r *http.Request) {
	if id, ok := pathID(w, r); ok {
		h.noContent(w, h.bora.DeleteBora(r.Context(), userFrom(r.Context()), &id))
	}
}

func (h *Handler) deleteConversations(w http.ResponseWriter, r *http.Request) {
	h.noContent(w, h.bora.DeleteBora(r.Context(), userFrom(r.Context()), nil))
}

func (h *Handler) boraEvent(e service.BoraEvent) (name string, data any) {
	switch e.Name {
	case "conversation":
		return e.Name, map[string]uuid.UUID{"id": e.ID}
	case "done":
		if e.Message == nil {
			return e.Name, struct{}{}
		}
		return e.Name, boraDone{Message: *e.Message, Title: e.Title}
	case "reset", "stopped":
		return e.Name, struct{}{}
	case "error":
		status, message := errorStatus(e.Err)
		if status == http.StatusInternalServerError {
			h.logger.Error("bora turn", "error", e.Err)
		}
		return e.Name, map[string]any{"status": status, "kind": errorKind(status), "message": message}
	}
	return e.Name, map[string]string{"text": e.Text}
}

func pathID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	return pathUUID(w, r, "id")
}

// pathUUID answers 400 itself when the named path parameter is not a UUID.
func pathUUID(w http.ResponseWriter, r *http.Request, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		writeBadRequest(w)
	}
	return id, err == nil
}

func (h *Handler) listTasks(w http.ResponseWriter, r *http.Request) {
	acc := accessFrom(r.Context())
	tasks, err := h.tasks.List(r.Context(), acc)
	if err != nil {
		writeServiceError(w, h.logger, err)
		return
	}
	grants, err := h.projects.GrantedRoles(r.Context(), acc.UserID)
	result := convert(tasks, func(t core.Task) taskDTO { return taskFromCore(t, acc.Role.Max(grants[t.ID])) })
	h.reply(w, http.StatusOK, tasksResponse{Tasks: result, Total: len(result)}, err)
}

func (h *Handler) getTask(w http.ResponseWriter, r *http.Request) {
	task, err := h.tasks.Get(r.Context(), r.PathValue("project"), r.PathValue("name"))
	h.reply(w, http.StatusOK, taskResponse{Task: taskFromCore(task, accessFrom(r.Context()).Role)}, err)
}

func (h *Handler) createTask(w http.ResponseWriter, r *http.Request) {
	var req createTaskRequest
	if !decode(w, r, &req) {
		return
	}
	if len(req.Assignees) > maxAssignees {
		writeBadRequest(w)
		return
	}
	ctx, project, acc := r.Context(), r.PathValue("project"), accessFrom(r.Context())
	task, err := h.tasks.Create(ctx, project, service.CreateTaskInput{
		Name: req.Name, Description: req.Description, Note: req.Note, Image: req.Image,
		Port: req.Port, FormFactor: req.FormFactor, Labels: req.Labels, Env: req.Env, Volumes: req.Volumes,
	})
	// A container that failed still leaves its task, whose error says why: the create stands, people picked included.
	if task.ID != uuid.Nil {
		err = nil
	}
	if err == nil && len(req.Assignees) > 0 {
		if err = h.projects.SetAssignees(ctx, acc, task.Name, req.Assignees); err == nil {
			task, err = h.tasks.Get(ctx, project, task.Name)
		}
	}
	h.reply(w, http.StatusCreated, taskResponse{Task: taskFromCore(task, acc.Role)}, err)
}

func (h *Handler) setAssignees(w http.ResponseWriter, r *http.Request) {
	var req assigneesRequest
	if !decode(w, r, &req) {
		return
	}
	// Absent or null would unassign everyone; only an explicit [] may.
	if req.UserIDs == nil || len(req.UserIDs) > maxAssignees {
		writeBadRequest(w)
		return
	}
	ctx, acc := r.Context(), accessFrom(r.Context())
	err := h.projects.SetAssignees(ctx, acc, r.PathValue("name"), req.UserIDs)
	var task core.Task
	if err == nil {
		task, err = h.tasks.Get(ctx, r.PathValue("project"), r.PathValue("name"))
	}
	h.reply(w, http.StatusOK, taskResponse{Task: taskFromCore(task, acc.Role)}, err)
}

func (h *Handler) updateTask(w http.ResponseWriter, r *http.Request) {
	var req updateTaskRequest
	if !decode(w, r, &req) {
		return
	}
	task, err := h.tasks.Update(r.Context(), r.PathValue("project"), r.PathValue("name"),
		service.UpdateTaskInput{
			Description: req.Description, Note: req.Note, NoteWas: req.NoteWas, DevStatus: req.DevStatus, FormFactor: req.FormFactor,
			Password: req.Password, Image: req.Image, Port: req.Port, Labels: req.Labels, Env: req.Env,
			Volumes: req.Volumes, Routes: req.Routes,
		}, req.AutoRestart == nil || *req.AutoRestart)
	h.reply(w, http.StatusOK, taskResponse{Task: taskFromCore(task, accessFrom(r.Context()).Role)}, err)
}

func (h *Handler) checkRoute(w http.ResponseWriter, r *http.Request) {
	var req checkRouteRequest
	if !decode(w, r, &req) {
		return
	}
	check, err := h.tasks.CheckRoute(r.Context(), r.PathValue("project"), r.PathValue("name"),
		core.Route{URL: req.URL, AnyCert: req.AnyCert})
	h.reply(w, http.StatusOK, routeCheckResponse{Status: check.Status, Error: check.Error, MS: check.Took.Milliseconds()}, err)
}

func (h *Handler) deployTask(w http.ResponseWriter, r *http.Request) {
	var req deployTaskRequest
	if !decode(w, r, &req) {
		return
	}
	task, err := h.tasks.Deploy(r.Context(), r.PathValue("project"), r.PathValue("name"), req.Image,
		core.Revision{Repo: req.Repository, Commit: req.Revision})
	h.reply(w, http.StatusOK, taskResponse{Task: taskFromCore(task, accessFrom(r.Context()).Role)}, err)
}

func (h *Handler) reportBuild(w http.ResponseWriter, r *http.Request) {
	var req reportBuildRequest
	if !decode(w, r, &req) {
		return
	}
	h.reply(w, http.StatusOK, succeeded, h.tasks.ReportBuild(r.Context(), r.PathValue("project"), r.PathValue("name"),
		core.Build{State: req.State, Stage: req.Stage, Progress: req.Progress, URL: req.URL}))
}

func (h *Handler) updateState(w http.ResponseWriter, r *http.Request) {
	var req updateStateRequest
	if !decode(w, r, &req) {
		return
	}
	var act func(context.Context, string, string) (core.Task, error)
	switch strings.ToLower(req.Action) {
	case "start":
		act = h.tasks.Start
	case "stop":
		act = h.tasks.Stop
	case "restart":
		act = h.tasks.Restart
	default:
		writeServiceError(w, h.logger, core.ErrInvalidInput)
		return
	}
	task, err := act(r.Context(), r.PathValue("project"), r.PathValue("name"))
	h.reply(w, http.StatusOK, taskStateResponse{Success: true, Task: taskFromCore(task, accessFrom(r.Context()).Role)}, err)
}

func (h *Handler) deleteTask(w http.ResponseWriter, r *http.Request) {
	h.reply(w, http.StatusOK, taskDeletedResponse{Success: true, Message: "task deleted"},
		h.tasks.Delete(r.Context(), r.PathValue("project"), r.PathValue("name")))
}
