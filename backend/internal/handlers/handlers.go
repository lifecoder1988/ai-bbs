// 所有 HTTP handlers(thin glue):解析输入 → service → 包装响应。
// 51 个 endpoint 在这一个文件里(行内分组),严格只做路由 + DTO + 调 service + 错误转换。
package handlers

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"bbs/internal/dto"
	"bbs/internal/httpx"
	"bbs/internal/services"
)

type Handlers struct {
	auth    *services.AuthService
	users   *services.UserService
	boards  *services.BoardService
	threads *services.ThreadService
	posts   *services.PostService
	tags    *services.TagService
	notif   *services.NotificationService
}

func New(
	a *services.AuthService, u *services.UserService, b *services.BoardService,
	t *services.ThreadService, p *services.PostService, tg *services.TagService, n *services.NotificationService,
) *Handlers {
	return &Handlers{auth: a, users: u, boards: b, threads: t, posts: p, tags: tg, notif: n}
}

// 公用读 limit
func parseLimit(r *http.Request, def, max int) int {
	v := r.URL.Query().Get("limit")
	if v == "" {
		return def
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return def
	}
	if n > max {
		return max
	}
	return n
}

// ================ AUTH ================

func (h *Handlers) RegisterUser(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.RegisterRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.auth.Register(r.Context(), rc, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handlers) LoginUser(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.LoginRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.auth.Login(r.Context(), rc, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) RefreshToken(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.RefreshRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.auth.Refresh(r.Context(), rc, req.RefreshToken)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) LogoutUser(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.LogoutRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	if err := h.auth.Logout(r.Context(), rc, req.RefreshToken); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// ================ USERS ================

func (h *Handlers) GetMe(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.users.GetMe(r.Context(), rc)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UpdateMe(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.UpdateMeRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.users.UpdateMe(r.Context(), rc, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) DeleteMe(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.DeleteMeRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.users.DeleteMe(r.Context(), rc, req.Password)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) GetUserByUsername(w http.ResponseWriter, r *http.Request) {
	out, err := h.users.GetByUsername(r.Context(), chi.URLParam(r, "username"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UserMentionLookup(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	limit := parseLimit(r, 10, 10)
	out, err := h.users.MentionLookup(r.Context(), q, limit)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) SetUserStatus(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.SetUserStatusRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.users.SetStatus(r.Context(), rc, chi.URLParam(r, "id"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) SetUserRole(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.SetUserRoleRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.users.SetRole(r.Context(), rc, chi.URLParam(r, "id"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) ListUserThreads(w http.ResponseWriter, r *http.Request) {
	out, err := h.users.ListUserThreads(r.Context(), chi.URLParam(r, "username"), parseLimit(r, 20, 50))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// ================ BOARDS ================

func (h *Handlers) ListBoards(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	includeArchived := r.URL.Query().Get("include_archived") == "true"
	out, err := h.boards.List(r.Context(), rc, includeArchived)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) CreateBoard(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.CreateBoardRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.boards.Create(r.Context(), rc, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handlers) GetBoard(w http.ResponseWriter, r *http.Request) {
	out, err := h.boards.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UpdateBoard(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.UpdateBoardRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.boards.Update(r.Context(), rc, chi.URLParam(r, "id"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) DeleteBoard(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.boards.Delete(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) ArchiveBoard(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.boards.Archive(r.Context(), rc, chi.URLParam(r, "id"), true)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UnarchiveBoard(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.boards.Archive(r.Context(), rc, chi.URLParam(r, "id"), false)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// ================ THREADS ================

func (h *Handlers) CreateThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.CreateThreadRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.threads.Create(r.Context(), rc, chi.URLParam(r, "slug"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handlers) ListBoardThreads(w http.ResponseWriter, r *http.Request) {
	out, err := h.threads.ListByBoard(r.Context(), chi.URLParam(r, "slug"), r.URL.Query().Get("tag"), parseLimit(r, 20, 50))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) GetThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.GetByID(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UpdateThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.UpdateThreadRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.threads.Update(r.Context(), rc, chi.URLParam(r, "id"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) DeleteThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.Delete(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) PublishThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.Publish(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) LockThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.LockThreadRequest
	// body 可选
	_ = httpx.DecodeJSON(r, &req)
	out, err := h.threads.Lock(r.Context(), rc, chi.URLParam(r, "id"), req.Reason)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UnlockThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.Unlock(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) HideThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.Hide(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UnhideThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.Unhide(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) PinThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.Pin(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UnpinThread(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.Unpin(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) ListMyThreads(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.ListMine(r.Context(), rc, r.URL.Query().Get("status"), parseLimit(r, 20, 50))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) AttachThreadTag(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.AttachThreadTagRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.threads.AttachTag(r.Context(), rc, chi.URLParam(r, "id"), req.TagID)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) DetachThreadTag(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.threads.DetachTag(r.Context(), rc, chi.URLParam(r, "id"), chi.URLParam(r, "tag_id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// ================ POSTS ================

func (h *Handlers) CreatePost(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.CreatePostRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.posts.Create(r.Context(), rc, chi.URLParam(r, "id"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handlers) ListThreadPosts(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.posts.ListByThread(r.Context(), rc, chi.URLParam(r, "id"), parseLimit(r, 20, 50))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) GetPost(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.posts.GetByID(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UpdatePost(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.UpdatePostRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.posts.Update(r.Context(), rc, chi.URLParam(r, "id"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) HidePost(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.posts.Hide(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UnhidePost(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.posts.Unhide(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) DeletePost(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.posts.Delete(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// ================ TAGS ================

func (h *Handlers) ListTags(w http.ResponseWriter, r *http.Request) {
	out, err := h.tags.List(r.Context(), r.URL.Query().Get("sort"), r.URL.Query().Get("q"), parseLimit(r, 20, 50))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) CreateTag(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.CreateTagRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.tags.Create(r.Context(), rc, req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, out)
}

func (h *Handlers) GetTag(w http.ResponseWriter, r *http.Request) {
	out, err := h.tags.GetBySlug(r.Context(), chi.URLParam(r, "slug"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) UpdateTag(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	var req dto.UpdateTagRequest
	if err := httpx.DecodeJSON(r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	out, err := h.tags.Update(r.Context(), rc, chi.URLParam(r, "id"), req)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) DeleteTag(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.tags.Delete(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) ListTagThreads(w http.ResponseWriter, r *http.Request) {
	out, err := h.tags.ListThreads(r.Context(), chi.URLParam(r, "slug"), parseLimit(r, 20, 50))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

// ================ NOTIFICATIONS ================

func (h *Handlers) ListNotifications(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.notif.List(r.Context(), rc, r.URL.Query().Get("only_unread") == "true", parseLimit(r, 20, 50))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) GetUnreadNotificationCount(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	n, err := h.notif.UnreadCount(r.Context(), rc)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]int{"unread_count": n})
}

func (h *Handlers) MarkNotificationRead(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	out, err := h.notif.MarkRead(r.Context(), rc, chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, out)
}

func (h *Handlers) MarkAllNotificationsRead(w http.ResponseWriter, r *http.Request) {
	rc := httpx.CtxFromRequest(r)
	n, err := h.notif.MarkAllRead(r.Context(), rc)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.WriteJSON(w, http.StatusOK, map[string]int{"marked_count": n})
}

// ================ SYSTEM ================

func (h *Handlers) Health(w http.ResponseWriter, _ *http.Request) {
	httpx.WriteJSON(w, http.StatusOK, map[string]string{"status": "ok", "version": "1.0.0"})
}
