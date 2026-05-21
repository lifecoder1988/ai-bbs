// posts service:createPost / listThreadPosts / getPost / updatePost / hidePost / unhidePost / deletePost
package services

import (
	"context"
	"database/sql"
	"log/slog"
	"regexp"
	"time"

	"github.com/google/uuid"

	"bbs/internal/audit"
	"bbs/internal/dto"
	apierr "bbs/internal/errors"
	"bbs/internal/events"
	"bbs/internal/httpx"
	"bbs/internal/models"
	"bbs/internal/repos"
)

type PostService struct {
	posts   *repos.PostRepo
	threads *repos.ThreadRepo
	users   *repos.UserRepo
	notif   *NotificationService
	audit   *audit.Service
	events  *events.Bus
	log     *slog.Logger
}

func NewPost(p *repos.PostRepo, t *repos.ThreadRepo, u *repos.UserRepo, n *NotificationService, a *audit.Service, eb *events.Bus, l *slog.Logger) *PostService {
	return &PostService{posts: p, threads: t, users: u, notif: n, audit: a, events: eb, log: l}
}

var mentionRE = regexp.MustCompile(`@([a-zA-Z0-9_]{3,32})`)

// ---------------- createPost ----------------

func (s *PostService) Create(ctx context.Context, rc httpx.RequestContext, threadID string, req dto.CreatePostRequest) (*dto.Post, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R1: active user
	actor, err := s.users.GetByID(ctx, rc.ActorID)
	if err != nil || actor.Status != "active" || actor.DeletedAt.Valid {
		return nil, apierr.New("ACCOUNT_DISABLED", 403, "Account disabled")
	}
	t, err := s.threads.GetByID(ctx, threadID)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R3: thread.status='open'
	if t.Status != "open" {
		return nil, apierr.New("THREAD_NOT_OPEN", 403, "Thread not open")
	}
	// R4: parent_post 同 thread,且未软删
	if req.ParentPostID != nil && *req.ParentPostID != "" {
		parent, err := s.posts.GetByID(ctx, *req.ParentPostID)
		if err == sql.ErrNoRows || (err == nil && parent.DeletedAt.Valid) || parent.ThreadID != t.ID {
			return nil, apierr.Unprocessable("INVALID_PARENT", "Parent post must be in same thread")
		}
		if err != nil {
			return nil, err
		}
	}
	p := &models.Post{
		ID: uuid.NewString(), ThreadID: t.ID, Body: req.Body,
		Status: "visible", CreatedBy: rc.ActorID,
	}
	if req.ParentPostID != nil && *req.ParentPostID != "" {
		p.ParentPostID.Valid = true
		p.ParentPostID.String = *req.ParentPostID
	}
	if err := s.posts.Insert(ctx, p); err != nil {
		return nil, err
	}
	// R6: 异步更新 thread.post_count + last_post_at
	_ = s.threads.IncrementPostCount(ctx, t.ID, 1, time.Now().UTC())
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: p.ID, TargetType: "post", Action: "post.create"})
	s.events.Publish(ctx, "post.created", map[string]any{"post_id": p.ID, "thread_id": t.ID, "created_by": rc.ActorID})

	// R7: 通知链(顺序:thread_reply → post_reply → mention),DB UNIQUE 自动去重
	if t.CreatedBy != rc.ActorID {
		_ = s.notif.Create(ctx, rc, NotificationInput{
			RecipientID: t.CreatedBy, ActorID: rc.ActorID, Type: "thread_reply",
			TargetType: "thread", TargetID: t.ID,
			Payload: map[string]any{"actor_username": actor.Username, "thread_title": t.Title},
		})
	}
	if p.ParentPostID.Valid {
		parent, err := s.posts.GetByID(ctx, p.ParentPostID.String)
		if err == nil && parent.CreatedBy != rc.ActorID {
			_ = s.notif.Create(ctx, rc, NotificationInput{
				RecipientID: parent.CreatedBy, ActorID: rc.ActorID, Type: "post_reply",
				TargetType: "post", TargetID: p.ID,
				Payload: map[string]any{"actor_username": actor.Username, "thread_title": t.Title},
			})
		}
	}
	// R5: @mention 解析,上限 10
	mentions := parseMentions(req.Body, 10)
	for _, mu := range mentions {
		target, err := s.users.GetByUsername(ctx, mu)
		// R5 / BR2: 仅匹配存在且 active 非软删
		if err != nil || target.Status != "active" || target.DeletedAt.Valid || target.ID == rc.ActorID {
			continue
		}
		_ = s.notif.Create(ctx, rc, NotificationInput{
			RecipientID: target.ID, ActorID: rc.ActorID, Type: "mention",
			TargetType: "post", TargetID: p.ID,
			Payload: map[string]any{"actor_username": actor.Username, "thread_title": t.Title},
		})
	}

	return s.toDTO(ctx, rc, p), nil
}

// ---------------- listThreadPosts ----------------

func (s *PostService) ListByThread(ctx context.Context, rc httpx.RequestContext, threadID string, limit int) (*dto.Page[dto.Post], error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}
	t, err := s.threads.GetByID(ctx, threadID)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R2/R3: draft/hidden thread 仅 author/mod/admin
	isAuthor := rc.ActorID != "" && t.CreatedBy == rc.ActorID
	if (t.Status == "draft" || t.Status == "hidden") && !isAuthor && !canMod(rc.ActorRole) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	ps, err := s.posts.ListByThread(ctx, threadID, limit)
	if err != nil {
		return nil, err
	}
	// R4: 对非授权者 mask hidden / 软删 post
	items := make([]dto.Post, 0, len(ps))
	for i := range ps {
		items = append(items, *s.toDTO(ctx, rc, &ps[i]))
	}
	return &dto.Page[dto.Post]{Items: items, Pagination: dto.Pagination{HasMore: false}}, nil
}

// ---------------- getPost ----------------

func (s *PostService) GetByID(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Post, error) {
	p, err := s.posts.GetByID(ctx, id)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("POST_NOT_FOUND", "Post not found")
	}
	if err != nil {
		return nil, err
	}
	t, err := s.threads.GetByID(ctx, p.ThreadID)
	if err != nil || t.DeletedAt.Valid {
		return nil, apierr.NotFound("POST_NOT_FOUND", "Post not found")
	}
	isAuthor := rc.ActorID != "" && t.CreatedBy == rc.ActorID
	if (t.Status == "draft" || t.Status == "hidden") && !isAuthor && !canMod(rc.ActorRole) {
		return nil, apierr.NotFound("POST_NOT_FOUND", "Post not found")
	}
	return s.toDTO(ctx, rc, p), nil
}

// ---------------- updatePost ----------------

func (s *PostService) Update(ctx context.Context, rc httpx.RequestContext, id string, req dto.UpdatePostRequest) (*dto.Post, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	p, err := s.posts.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && p.DeletedAt.Valid) {
		return nil, apierr.NotFound("POST_NOT_FOUND", "Post not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: 仅 author(mod/admin 也不行)
	if p.CreatedBy != rc.ActorID {
		return nil, apierr.Forbidden("Only author can edit")
	}
	actor, err := s.users.GetByID(ctx, rc.ActorID)
	if err != nil || actor.Status != "active" {
		return nil, apierr.New("ACCOUNT_DISABLED", 403, "Account disabled")
	}
	if err := s.posts.UpdateBody(ctx, id, req.Body); err != nil {
		return nil, err
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "post", Action: "post.update", ChangedFields: []string{"body"}})
	s.events.Publish(ctx, "post.updated", map[string]any{"post_id": id})
	out, _ := s.posts.GetByID(ctx, id)
	return s.toDTO(ctx, rc, out), nil
}

// ---------------- hidePost / unhidePost / deletePost ----------------

func (s *PostService) Hide(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Post, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	p, err := s.posts.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && p.DeletedAt.Valid) {
		return nil, apierr.NotFound("POST_NOT_FOUND", "Post not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: author or mod/admin
	if p.CreatedBy != rc.ActorID && !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Not allowed")
	}
	changed, err := s.posts.SetStatusFrom(ctx, id, "visible", "hidden")
	if err != nil {
		return nil, err
	}
	if changed {
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "post", Action: "post.hide"})
		s.events.Publish(ctx, "post.status_changed", map[string]any{"post_id": id, "from": "visible", "to": "hidden"})
	}
	out, _ := s.posts.GetByID(ctx, id)
	return s.toDTO(ctx, rc, out), nil
}

func (s *PostService) Unhide(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Post, error) {
	if !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Insufficient role")
	}
	p, err := s.posts.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && p.DeletedAt.Valid) {
		return nil, apierr.NotFound("POST_NOT_FOUND", "Post not found")
	}
	if err != nil {
		return nil, err
	}
	changed, err := s.posts.SetStatusFrom(ctx, id, "hidden", "visible")
	if err != nil {
		return nil, err
	}
	if changed {
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "post", Action: "post.unhide"})
		s.events.Publish(ctx, "post.status_changed", map[string]any{"post_id": id, "from": "hidden", "to": "visible"})
	}
	out, _ := s.posts.GetByID(ctx, id)
	return s.toDTO(ctx, rc, out), nil
}

func (s *PostService) Delete(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Post, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	p, err := s.posts.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && p.DeletedAt.Valid) {
		return nil, apierr.NotFound("POST_NOT_FOUND", "Post not found")
	}
	if err != nil {
		return nil, err
	}
	if p.CreatedBy != rc.ActorID && !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Not allowed")
	}
	if err := s.posts.SoftDelete(ctx, id); err != nil {
		return nil, err
	}
	// R4: thread.post_count - 1;R5: 重计算 last_post_at
	last, _ := s.posts.LastPostAt(ctx, p.ThreadID)
	_ = s.threads.IncrementPostCount(ctx, p.ThreadID, -1, last)
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "post", Action: "post.delete"})
	s.events.Publish(ctx, "post.deleted", map[string]any{"post_id": id, "thread_id": p.ThreadID})
	out, _ := s.posts.GetByID(ctx, id)
	return s.toDTO(ctx, rc, out), nil
}

// ---------------- helpers ----------------

func (s *PostService) toDTO(ctx context.Context, rc httpx.RequestContext, p *models.Post) *dto.Post {
	isOwner := rc.ActorID != "" && p.CreatedBy == rc.ActorID
	masked := (p.Status == "hidden" || p.DeletedAt.Valid) && !isOwner && !canMod(rc.ActorRole)

	d := dto.Post{
		ID: p.ID, ThreadID: p.ThreadID, Status: p.Status,
		CreatedAt: p.CreatedAt, UpdatedAt: p.UpdatedAt, CreatedBy: p.CreatedBy,
		DeletedAt: nullTimePtr(p.DeletedAt),
	}
	if masked {
		if p.DeletedAt.Valid {
			d.Body = "[已删除]"
		} else {
			d.Body = "[已隐藏]"
		}
	} else {
		d.Body = p.Body
	}
	if p.ParentPostID.Valid {
		pid := p.ParentPostID.String
		d.ParentPostID = &pid
		if parent, err := s.posts.GetByID(ctx, pid); err == nil {
			preview := &dto.PostParentPreview{
				ID: parent.ID, CreatedBy: parent.CreatedBy,
			}
			if parent.Status == "hidden" || parent.DeletedAt.Valid {
				preview.Body = "[已隐藏]"
			} else {
				if len(parent.Body) > 80 {
					preview.Body = parent.Body[:80]
				} else {
					preview.Body = parent.Body
				}
			}
			if au, err := s.users.GetByID(ctx, parent.CreatedBy); err == nil {
				pp := dto.ToUserPublic(au)
				preview.Author = &pp
			}
			d.ParentPreview = preview
		}
	}
	if au, err := s.users.GetByID(ctx, p.CreatedBy); err == nil {
		pp := dto.ToUserPublic(au)
		d.Author = &pp
	}
	return &d
}

func parseMentions(body string, limit int) []string {
	matches := mentionRE.FindAllStringSubmatch(body, -1)
	seen := map[string]bool{}
	out := []string{}
	for _, m := range matches {
		if len(m) < 2 {
			continue
		}
		u := m[1]
		if seen[u] {
			continue
		}
		seen[u] = true
		out = append(out, u)
		if len(out) >= limit {
			break
		}
	}
	return out
}
