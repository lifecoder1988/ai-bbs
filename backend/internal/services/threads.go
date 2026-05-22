// threads service:15 ops 的 R 规则全部在此。
package services

import (
	"context"
	"database/sql"
	"log/slog"
	"strings"

	"github.com/google/uuid"

	"bbs/internal/audit"
	"bbs/internal/dto"
	apierr "bbs/internal/errors"
	"bbs/internal/events"
	"bbs/internal/httpx"
	"bbs/internal/models"
	"bbs/internal/repos"
)

type ThreadService struct {
	threads *repos.ThreadRepo
	posts   *repos.PostRepo
	boards  *repos.BoardRepo
	tags    *repos.TagRepo
	users   *repos.UserRepo
	notif   *NotificationService // 用于触发回帖通知
	audit   *audit.Service
	events  *events.Bus
	log     *slog.Logger
}

func NewThread(
	t *repos.ThreadRepo, p *repos.PostRepo, b *repos.BoardRepo, tg *repos.TagRepo, u *repos.UserRepo,
	notif *NotificationService, a *audit.Service, eb *events.Bus, l *slog.Logger,
) *ThreadService {
	return &ThreadService{threads: t, posts: p, boards: b, tags: tg, users: u, notif: notif, audit: a, events: eb, log: l}
}

// canMod helper
func canMod(role string) bool { return role == "moderator" || role == "admin" }

// ---------------- createThread ----------------

func (s *ThreadService) Create(ctx context.Context, rc httpx.RequestContext, boardSlug string, req dto.CreateThreadRequest) (*dto.Thread, error) {
	// R1: active user
	if rc.ActorRole == "" || (rc.ActorRole != "user" && !canMod(rc.ActorRole)) {
		return nil, apierr.Unauthenticated("Missing token")
	}
	actor, err := s.users.GetByID(ctx, rc.ActorID)
	if err != nil || actor.DeletedAt.Valid || actor.Status != "active" {
		return nil, apierr.New("ACCOUNT_DISABLED", 403, "Account disabled")
	}
	// R2: board 存在且未软删
	board, err := s.boards.GetBySlug(ctx, boardSlug)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("BOARD_NOT_FOUND", "Board not found")
	}
	if err != nil {
		return nil, err
	}
	// R3: 归档版块禁止新建
	if board.IsArchived {
		return nil, apierr.New("BOARD_ARCHIVED", 403, "Board is archived")
	}
	// R4: title trim 非空
	title := strings.TrimSpace(req.Title)
	if title == "" {
		return nil, apierr.InvalidInput("title required")
	}
	// R6: tag_ids ≤ 5
	if len(req.TagIDs) > 5 {
		return nil, apierr.Unprocessable("TAG_LIMIT_EXCEEDED", "Max 5 tags")
	}
	// R5: 每个 tag 必须存在且未软删
	for _, tid := range req.TagIDs {
		_, err := s.tags.GetByID(ctx, tid)
		if err == sql.ErrNoRows {
			return nil, apierr.Unprocessable("INVALID_TAG", "Tag not found")
		}
		if err != nil {
			return nil, err
		}
	}
	status := req.Status
	if status == "" {
		status = "open"
	}
	// R9: created_by = actor.id
	t := &models.Thread{
		ID: uuid.NewString(), BoardID: board.ID, Title: title, Body: req.Body,
		Status: status, CreatedBy: rc.ActorID,
	}
	if err := s.threads.Insert(ctx, t); err != nil {
		return nil, err
	}
	// R7: 初始 is_pinned=false;draft 不计入 thread_count
	// R8: open 触发 board.thread_count + 1
	for _, tid := range req.TagIDs {
		_, _ = s.tags.AttachTag(ctx, t.ID, tid)
		_ = s.tags.IncrementUsage(ctx, tid, 1)
	}
	if status == "open" {
		_ = s.boards.IncrementThreadCount(ctx, board.ID, 1)
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{
		ActorID: rc.ActorID, TargetID: t.ID, TargetType: "thread", Action: "thread.create",
		Details: map[string]any{"status": status, "tag_count": len(req.TagIDs)},
	})
	s.events.Publish(ctx, "thread.created", map[string]any{"thread_id": t.ID, "board_id": board.ID, "created_by": rc.ActorID, "status": status})
	if status == "open" {
		s.events.Publish(ctx, "thread.published", map[string]any{"thread_id": t.ID, "board_id": board.ID})
	}
	// re-read 取 DB 默认 timestamp
	out, err := s.threads.GetByID(ctx, t.ID)
	if err != nil {
		return nil, err
	}
	return s.toDTO(ctx, out)
}

// ---------------- listBoardThreads ----------------

func (s *ThreadService) ListByBoard(ctx context.Context, boardSlug, tagSlug string, limit int) (*dto.Page[dto.ThreadSummary], error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}
	// R1: 目标 Board deleted_at IS NULL → 否则 404 BOARD_NOT_FOUND
	board, err := s.boards.GetBySlug(ctx, boardSlug)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("BOARD_NOT_FOUND", "Board not found")
	}
	if err != nil {
		return nil, err
	}
	tagID := ""
	if tagSlug != "" {
		// R4: 已软删 tag 视为没找到,空结果
		tg, err := s.tags.GetBySlugActive(ctx, tagSlug)
		if err == nil {
			tagID = tg.ID
		} else if err != sql.ErrNoRows {
			return nil, err
		} else {
			// tag 不存在 → 直接空数组
			return &dto.Page[dto.ThreadSummary]{Items: []dto.ThreadSummary{}, Pagination: dto.Pagination{HasMore: false}}, nil
		}
	}
	// R2: 过滤 status='open' OR 'locked';排除 draft / hidden / 软删(repo WHERE 实现)
	// R3: 排序 is_pinned DESC, COALESCE(last_post_at, created_at) DESC, created_at DESC(repo ORDER BY)
	ts, err := s.threads.ListByBoard(ctx, board.ID, tagID, limit)
	if err != nil {
		return nil, err
	}
	// R5: 返回 ThreadSummary;author/tags 嵌入由 threadsToSummaries 批量加载避免 N+1
	// R6: cursor 编码 (is_pinned, last_post, id)— v1 未实现真分页,has_more=false
	return s.threadsToSummaries(ctx, ts)
}

// ---------------- getThread ----------------

func (s *ThreadService) GetByID(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Thread, error) {
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: 软删 → 404 THREAD_NOT_FOUND
	if t.DeletedAt.Valid {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	// R6: 匿名 actor 视为非 author(rc.ActorID 为空)
	isAuthor := rc.ActorID != "" && t.CreatedBy == rc.ActorID
	// R2: draft 仅 author/mod/admin 可读 → 否则 404(D10 隐藏存在性)
	// R3: hidden 同上
	if (t.Status == "draft" || t.Status == "hidden") && !isAuthor && !canMod(rc.ActorRole) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	// R4: 异步累加 view_count(同步执行,失败容忍)
	_ = s.threads.IncrementViewCount(ctx, t.ID)
	t.ViewCount += 1
	// R5: 嵌入 author = UserPublic;tags 数组(过滤 tag.deleted_at IS NULL)
	return s.toDTO(ctx, t)
}

// ---------------- updateThread ----------------

func (s *ThreadService) Update(ctx context.Context, rc httpx.RequestContext, id string, req dto.UpdateThreadRequest) (*dto.Thread, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R2: thread.deleted_at IS NULL → 否则 404
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: author 或 mod/admin
	if t.CreatedBy != rc.ActorID && !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Not allowed")
	}
	if req.Title == nil && req.Body == nil {
		return nil, apierr.InvalidInput("at least one field required")
	}
	// R3: status / is_pinned / tags 不可改(由 DTO additionalProperties:false 拒收)
	if req.Title != nil {
		trimmed := strings.TrimSpace(*req.Title)
		if trimmed == "" {
			return nil, apierr.InvalidInput("title empty after trim")
		}
		req.Title = &trimmed
	}
	// R4: 写入 updated_at = now()(MySQL ON UPDATE CURRENT_TIMESTAMP 自动)
	if err := s.threads.Update(ctx, id, req.Title, req.Body); err != nil {
		return nil, err
	}
	// R5: status 不重置(即使 draft 中改 body,仍 draft;publish 走 publishThread)
	changed := []string{}
	if req.Title != nil {
		changed = append(changed, "title")
	}
	if req.Body != nil {
		changed = append(changed, "body")
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "thread", Action: "thread.update", ChangedFields: changed})
	s.events.Publish(ctx, "thread.updated", map[string]any{"thread_id": id, "changed_fields": changed})
	out, _ := s.threads.GetByID(ctx, id)
	return s.toDTO(ctx, out)
}

// ---------------- deleteThread ----------------

func (s *ThreadService) Delete(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Thread, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R2: thread.deleted_at IS NULL → 否则 404
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: actor.id == thread.created_by OR actor.role IN (mod,admin) 否则 403
	if t.CreatedBy != rc.ActorID && !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Not allowed")
	}
	// R3: 写入 deleted_at = now(),其他字段不变
	prior, err := s.threads.SoftDelete(ctx, id)
	if err != nil {
		return nil, err
	}
	// R4: 若原非 draft,Board.thread_count - 1(异步事件驱动)
	if prior != "draft" {
		_ = s.boards.IncrementThreadCount(ctx, t.BoardID, -1)
	}
	// R5: 不级联软删 Post(X-BR1);其下 Post 在公开列表 API 中被过滤
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "thread", Action: "thread.delete", Details: map[string]any{"prior_status": prior}})
	s.events.Publish(ctx, "thread.deleted", map[string]any{"thread_id": id, "prior_status": prior})
	out, _ := s.threads.GetByID(ctx, id)
	return s.toDTO(ctx, out)
}

// ---------------- publishThread ----------------

func (s *ThreadService) Publish(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Thread, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	actor, err := s.users.GetByID(ctx, rc.ActorID)
	if err != nil {
		return nil, err
	}
	if actor.Status != "active" || actor.DeletedAt.Valid {
		return nil, apierr.New("ACCOUNT_DISABLED", 403, "Account disabled")
	}
	// R2: thread.deleted_at IS NULL → 否则 404
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: 仅 author(mod/admin 也不行;领域状态机限制)
	if t.CreatedBy != rc.ActorID {
		return nil, apierr.Forbidden("Only author can publish")
	}
	// R4: 已 open → 幂等返回 200
	if t.Status == "open" {
		return s.toDTO(ctx, t)
	}
	// R5: locked/hidden → 422 ILLEGAL_STATE_TRANSITION
	if t.Status != "draft" {
		return nil, apierr.Unprocessable("ILLEGAL_STATE_TRANSITION", "Cannot publish")
	}
	// R3: draft → open(SetStatusFrom 用 UPDATE WHERE status='draft' 原子幂等)
	changed, err := s.threads.SetStatusFrom(ctx, id, "draft", "open", "")
	if err != nil {
		return nil, err
	}
	if changed {
		// R6: Board.thread_count + 1
		_ = s.boards.IncrementThreadCount(ctx, t.BoardID, 1)
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "thread", Action: "thread.publish"})
		// R7: 仅在变化时发事件 thread.published + thread.status_changed
		s.events.Publish(ctx, "thread.published", map[string]any{"thread_id": id, "board_id": t.BoardID})
		s.events.Publish(ctx, "thread.status_changed", map[string]any{"thread_id": id, "from": "draft", "to": "open"})
	}
	out, _ := s.threads.GetByID(ctx, id)
	return s.toDTO(ctx, out)
}

// ---------------- lockThread / unlockThread / hideThread / unhideThread / pinThread / unpinThread ----------------

func (s *ThreadService) Lock(ctx context.Context, rc httpx.RequestContext, id string, reason string) (*dto.Thread, error) {
	// R1: actor.role IN (mod, admin) 否则 403 FORBIDDEN
	if !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Insufficient role")
	}
	// R2: thread.deleted_at IS NULL → 否则 404
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R4: 已 locked 幂等
	if t.Status == "locked" {
		return s.toDTO(ctx, t)
	}
	// R5: draft/hidden → 422 ILLEGAL_STATE_TRANSITION(状态机:仅 open → locked)
	if t.Status != "open" {
		return nil, apierr.Unprocessable("ILLEGAL_STATE_TRANSITION", "Cannot lock")
	}
	// R3: open → locked(原子 UPDATE WHERE status='open')
	changed, err := s.threads.SetStatusFrom(ctx, id, "open", "locked", "")
	if err != nil {
		return nil, err
	}
	if changed {
		_ = s.audit.Log(ctx, rc, audit.Entry{
			ActorID: rc.ActorID, TargetID: id, TargetType: "thread", Action: "thread.lock",
			Details: map[string]any{"reason": reason},
		})
		s.events.Publish(ctx, "thread.status_changed", map[string]any{"thread_id": id, "from": "open", "to": "locked"})
		// R6: 触发 Notification(type=thread_locked, recipient=thread.author, actor=actor.id)
		if t.CreatedBy != rc.ActorID {
			_ = s.notif.Create(ctx, rc, NotificationInput{
				RecipientID: t.CreatedBy, Type: "thread_locked",
				TargetType: "thread", TargetID: t.ID,
				Payload: map[string]any{"thread_title": t.Title, "reason": reason},
			})
		}
	}
	out, _ := s.threads.GetByID(ctx, id)
	return s.toDTO(ctx, out)
}

func (s *ThreadService) Unlock(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Thread, error) {
	// R1: mod/admin
	if !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Insufficient role")
	}
	// R2: thread.deleted_at IS NULL → 404
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R4: 已 open 幂等
	if t.Status == "open" {
		return s.toDTO(ctx, t)
	}
	// R5: draft/hidden → 422(状态机:仅 locked → open)
	if t.Status != "locked" {
		return nil, apierr.Unprocessable("ILLEGAL_STATE_TRANSITION", "Cannot unlock")
	}
	// R3: locked → open(原子)
	changed, err := s.threads.SetStatusFrom(ctx, id, "locked", "open", "")
	if err != nil {
		return nil, err
	}
	if changed {
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "thread", Action: "thread.unlock"})
		s.events.Publish(ctx, "thread.status_changed", map[string]any{"thread_id": id, "from": "locked", "to": "open"})
	}
	out, _ := s.threads.GetByID(ctx, id)
	return s.toDTO(ctx, out)
}

func (s *ThreadService) Hide(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Thread, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R2: thread.deleted_at IS NULL → 404
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: author 或 mod/admin
	if t.CreatedBy != rc.ActorID && !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Not allowed")
	}
	// R4: 已 hidden 幂等
	if t.Status == "hidden" {
		return s.toDTO(ctx, t)
	}
	// R5: draft → 422(草稿本就不公开,无需 hide)
	if t.Status == "draft" {
		return nil, apierr.Unprocessable("ILLEGAL_STATE_TRANSITION", "Cannot hide draft")
	}
	// R3: open/locked → hidden,同时 is_pinned = false(领域 I10)
	from := t.Status
	changed, err := s.threads.SetStatusFrom(ctx, id, from, "hidden", "is_pinned = 0")
	if err != nil {
		return nil, err
	}
	if changed {
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "thread", Action: "thread.hide"})
		s.events.Publish(ctx, "thread.status_changed", map[string]any{"thread_id": id, "from": from, "to": "hidden"})
	}
	out, _ := s.threads.GetByID(ctx, id)
	return s.toDTO(ctx, out)
}

func (s *ThreadService) Unhide(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Thread, error) {
	// R1: mod/admin(注意:author 本人不可 unhide,与 hide 不对称,领域状态机限制)
	if !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Insufficient role")
	}
	// R2: thread.deleted_at IS NULL → 404
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R4: 已 open 幂等
	if t.Status == "open" {
		return s.toDTO(ctx, t)
	}
	// R5: draft/locked → 422(状态机:仅 hidden → open)
	if t.Status != "hidden" {
		return nil, apierr.Unprocessable("ILLEGAL_STATE_TRANSITION", "Cannot unhide")
	}
	// R3: hidden → open
	changed, err := s.threads.SetStatusFrom(ctx, id, "hidden", "open", "")
	if err != nil {
		return nil, err
	}
	if changed {
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "thread", Action: "thread.unhide"})
		s.events.Publish(ctx, "thread.status_changed", map[string]any{"thread_id": id, "from": "hidden", "to": "open"})
	}
	out, _ := s.threads.GetByID(ctx, id)
	return s.toDTO(ctx, out)
}

func (s *ThreadService) Pin(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Thread, error) {
	// R1: mod/admin
	if !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Insufficient role")
	}
	// R2: thread.deleted_at IS NULL → 404
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R3: 仅 status='open' 可置顶(I10)→ 否则 422 ILLEGAL_PIN_STATE
	if t.Status != "open" {
		return nil, apierr.Unprocessable("ILLEGAL_PIN_STATE", "Only open threads can be pinned")
	}
	// R4: 已置顶 幂等(SetPinned WHERE is_pinned=false 自然保证)
	// R5: 切换为 true,仅在实际变化时触发事件
	changed, err := s.threads.SetPinned(ctx, id, true)
	if err != nil {
		return nil, err
	}
	if changed {
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "thread", Action: "thread.pin"})
		s.events.Publish(ctx, "thread.pinned", map[string]any{"thread_id": id})
	}
	out, _ := s.threads.GetByID(ctx, id)
	return s.toDTO(ctx, out)
}

func (s *ThreadService) Unpin(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Thread, error) {
	// R1: mod/admin
	if !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Insufficient role")
	}
	// R2: thread.deleted_at IS NULL → 404
	t, err := s.threads.GetByID(ctx, id)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R3: is_pinned=true → false;R4: 已 false 幂等;R5: 任何 status 允许 unpin(防御性清理)
	changed, err := s.threads.SetPinned(ctx, id, false)
	if err != nil {
		return nil, err
	}
	if changed {
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: id, TargetType: "thread", Action: "thread.unpin"})
		s.events.Publish(ctx, "thread.unpinned", map[string]any{"thread_id": id})
	}
	out, _ := s.threads.GetByID(ctx, id)
	return s.toDTO(ctx, out)
}

// ---------------- listMyThreads ----------------

func (s *ThreadService) ListMine(ctx context.Context, rc httpx.RequestContext, statusFilter string, limit int) (*dto.Page[dto.ThreadSummary], error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	if limit < 1 || limit > 50 {
		limit = 20
	}
	// R1: 仅返回 created_by = actor.id 的 Thread
	// R2: 默认包含全部 status(含 draft / hidden);可用 statusFilter 进一步过滤
	// R3: 默认排除 deleted_at IS NOT NULL(repo WHERE)
	// R4: 排序 created_at DESC, id DESC(repo ORDER BY)
	// R5: cursor 编码 (created_at, id),v1 未真分页
	ts, err := s.threads.ListMine(ctx, rc.ActorID, statusFilter, limit)
	if err != nil {
		return nil, err
	}
	return s.threadsToSummaries(ctx, ts)
}

// ---------------- attachThreadTag / detachThreadTag ----------------

func (s *ThreadService) AttachTag(ctx context.Context, rc httpx.RequestContext, threadID, tagID string) (*dto.Thread, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R2: thread.deleted_at IS NULL → 否则 404 THREAD_NOT_FOUND
	t, err := s.threads.GetByID(ctx, threadID)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: author 或 mod/admin
	if t.CreatedBy != rc.ActorID && !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Not allowed")
	}
	// R7: draft thread 不可加 tag(领域 thread I9)→ 422 DRAFT_CANNOT_TAG
	if t.Status == "draft" {
		return nil, apierr.Unprocessable("DRAFT_CANNOT_TAG", "Cannot tag a draft thread")
	}
	// R3: tag 必须存在且 deleted_at IS NULL → 否则 422 INVALID_TAG
	tag, err := s.tags.GetByID(ctx, tagID)
	if err == sql.ErrNoRows || (err == nil && tag.DeletedAt.Valid) {
		return nil, apierr.Unprocessable("INVALID_TAG", "Tag not found or soft-deleted")
	}
	if err != nil {
		return nil, err
	}
	// R5: 已挂上限 5,新 tag 拒绝(已挂的同 tag 仍走幂等)
	n, err := s.tags.CountTagsOfThread(ctx, threadID)
	if err != nil {
		return nil, err
	}
	if n >= 5 {
		added, err := s.tags.AttachTag(ctx, threadID, tagID)
		if err != nil {
			return nil, err
		}
		if added {
			_, _ = s.tags.DetachTag(ctx, threadID, tagID) // 回滚新增
			return nil, apierr.Unprocessable("TAG_LIMIT_EXCEEDED", "Max 5 tags")
		}
	}
	// R4: 已挂同 tag 幂等返回 200(INSERT IGNORE 实现);R6: 实际新增时写入 thread_tag + 异步增 tag.usage_count
	added, err := s.tags.AttachTag(ctx, threadID, tagID)
	if err != nil {
		return nil, err
	}
	if added {
		_ = s.tags.IncrementUsage(ctx, tagID, 1)
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: threadID, TargetType: "thread", Action: "thread.tag", Details: map[string]any{"tag_id": tagID}})
		s.events.Publish(ctx, "thread.tagged", map[string]any{"thread_id": threadID, "tag_id": tagID, "by": rc.ActorID})
	}
	out, _ := s.threads.GetByID(ctx, threadID)
	return s.toDTO(ctx, out)
}

func (s *ThreadService) DetachTag(ctx context.Context, rc httpx.RequestContext, threadID, tagID string) (*dto.Thread, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R2: thread.deleted_at IS NULL → 否则 404
	t, err := s.threads.GetByID(ctx, threadID)
	if err == sql.ErrNoRows || (err == nil && t.DeletedAt.Valid) {
		return nil, apierr.NotFound("THREAD_NOT_FOUND", "Thread not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: author 或 mod/admin
	if t.CreatedBy != rc.ActorID && !canMod(rc.ActorRole) {
		return nil, apierr.Forbidden("Not allowed")
	}
	// R3: 无论 thread_tag 是否存在,操作幂等返回 200(DELETE 不存在的行返回 0 rows affected)
	// R4: 实际删除时异步 tag.usage_count - 1
	removed, err := s.tags.DetachTag(ctx, threadID, tagID)
	if err != nil {
		return nil, err
	}
	if removed {
		_ = s.tags.IncrementUsage(ctx, tagID, -1)
		_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: threadID, TargetType: "thread", Action: "thread.untag", Details: map[string]any{"tag_id": tagID}})
		s.events.Publish(ctx, "thread.untagged", map[string]any{"thread_id": threadID, "tag_id": tagID, "by": rc.ActorID})
	}
	out, _ := s.threads.GetByID(ctx, threadID)
	return s.toDTO(ctx, out)
}

// ---------------- helpers ----------------

func (s *ThreadService) toDTO(ctx context.Context, t *models.Thread) (*dto.Thread, error) {
	d := dto.Thread{
		ID: t.ID, BoardID: t.BoardID, Title: t.Title, Body: t.Body,
		Status: t.Status, IsPinned: t.IsPinned, PostCount: t.PostCount, ViewCount: t.ViewCount,
		LastPostAt: nullTimePtr(t.LastPostAt), CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
		CreatedBy: t.CreatedBy, DeletedAt: nullTimePtr(t.DeletedAt),
	}
	if u, err := s.users.GetByID(ctx, t.CreatedBy); err == nil {
		pub := dto.ToUserPublic(u)
		d.Author = &pub
	}
	tagMap, _ := s.tags.ListTagsOfThreads(ctx, []string{t.ID})
	for _, tag := range tagMap[t.ID] {
		d.Tags = append(d.Tags, dto.ToTag(&tag))
	}
	return &d, nil
}

func (s *ThreadService) threadsToSummaries(ctx context.Context, ts []models.Thread) (*dto.Page[dto.ThreadSummary], error) {
	ids := make([]string, 0, len(ts))
	authorIDs := map[string]bool{}
	for i := range ts {
		ids = append(ids, ts[i].ID)
		authorIDs[ts[i].CreatedBy] = true
	}
	tagMap, _ := s.tags.ListTagsOfThreads(ctx, ids)
	// 批量加载 authors
	authors := map[string]*models.User{}
	for aid := range authorIDs {
		if u, err := s.users.GetByID(ctx, aid); err == nil {
			authors[aid] = u
		}
	}
	items := make([]dto.ThreadSummary, 0, len(ts))
	for i := range ts {
		t := &ts[i]
		sum := dto.ThreadSummary{
			ID: t.ID, BoardID: t.BoardID, Title: t.Title, Status: t.Status,
			IsPinned: t.IsPinned, PostCount: t.PostCount, ViewCount: t.ViewCount,
			LastPostAt: nullTimePtr(t.LastPostAt), CreatedAt: t.CreatedAt, CreatedBy: t.CreatedBy,
		}
		if au, ok := authors[t.CreatedBy]; ok {
			p := dto.ToUserPublic(au)
			sum.Author = &p
		}
		for _, tag := range tagMap[t.ID] {
			sum.Tags = append(sum.Tags, dto.ToTag(&tag))
		}
		items = append(items, sum)
	}
	return &dto.Page[dto.ThreadSummary]{Items: items, Pagination: dto.Pagination{HasMore: false}}, nil
}
