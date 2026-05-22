// notifications service:listNotifications / getUnreadNotificationCount / markNotificationRead / markAllNotificationsRead
// + 内部 Create(供 threads/posts service 调用)
package services

import (
	"context"
	"database/sql"
	"encoding/json"
	"log/slog"

	"github.com/google/uuid"

	"bbs/internal/audit"
	"bbs/internal/dto"
	apierr "bbs/internal/errors"
	"bbs/internal/events"
	"bbs/internal/httpx"
	"bbs/internal/models"
	"bbs/internal/repos"
)

type NotificationService struct {
	notif  *repos.NotificationRepo
	users  *repos.UserRepo
	audit  *audit.Service
	events *events.Bus
	log    *slog.Logger
}

func NewNotification(n *repos.NotificationRepo, u *repos.UserRepo, a *audit.Service, eb *events.Bus, l *slog.Logger) *NotificationService {
	return &NotificationService{notif: n, users: u, audit: a, events: eb, log: l}
}

type NotificationInput struct {
	RecipientID string
	ActorID     string // "" 表示系统
	Type        string
	TargetType  string
	TargetID    string
	Payload     map[string]any
}

// Create 内部 API,由其他 service 调用触发通知;DB UNIQUE 自动去重(I6)。
func (s *NotificationService) Create(ctx context.Context, rc httpx.RequestContext, in NotificationInput) error {
	// I2: recipient != actor(actor 非 NULL 时)
	if in.ActorID != "" && in.ActorID == in.RecipientID {
		return nil
	}
	payload, _ := json.Marshal(in.Payload)
	n := &models.Notification{
		ID: uuid.NewString(), RecipientID: in.RecipientID,
		Type: in.Type, TargetType: in.TargetType, Payload: string(payload),
	}
	if in.ActorID != "" {
		n.ActorID.Valid = true
		n.ActorID.String = in.ActorID
	}
	if in.TargetID != "" {
		n.TargetID.Valid = true
		n.TargetID.String = in.TargetID
	}
	err := s.notif.Insert(ctx, n)
	if err != nil && repos.IsDuplicate(err) {
		// I6 命中,视为已通知,跳过
		return nil
	}
	if err != nil {
		return err
	}
	s.events.Publish(ctx, "notification.created", map[string]any{"notification_id": n.ID, "recipient_id": n.RecipientID, "type": n.Type})
	return nil
}

// ---------------- listNotifications ----------------

func (s *NotificationService) List(ctx context.Context, rc httpx.RequestContext, onlyUnread bool, limit int) (*dto.Page[dto.Notification], error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	if limit < 1 || limit > 50 {
		limit = 20
	}
	// R1: 仅返回 recipient_id = actor.id
	// R2: 软删/banned actor 由 MaybeAuth middleware 拦截在 401(不会到达此处);R3: 排序 read_at NULLS FIRST → created_at DESC(repo 实现)
	// R4: only_unread=true 时再过滤 read_at IS NULL(repo 参数)
	ns, err := s.notif.ListForUser(ctx, rc.ActorID, onlyUnread, limit)
	if err != nil {
		return nil, err
	}
	// R5: 嵌入 actor = UserPublic;payload 直接返回 jsonb
	out := make([]dto.Notification, 0, len(ns))
	for i := range ns {
		n := &ns[i]
		d := dto.Notification{
			ID: n.ID, RecipientID: n.RecipientID, Type: n.Type, TargetType: n.TargetType,
			Payload: json.RawMessage(n.Payload), CreatedAt: n.CreatedAt,
		}
		if n.ActorID.Valid {
			a := n.ActorID.String
			d.ActorID = &a
			if u, err := s.users.GetByID(ctx, a); err == nil {
				pub := dto.ToUserPublic(u)
				d.Actor = &pub
			}
		}
		if n.TargetID.Valid {
			t := n.TargetID.String
			d.TargetID = &t
		}
		if n.ReadAt.Valid {
			r := n.ReadAt.Time
			d.ReadAt = &r
		}
		out = append(out, d)
	}
	// R6: cursor 编码留 v1.1(目前一次性返回,has_more=false)
	return &dto.Page[dto.Notification]{Items: out, Pagination: dto.Pagination{HasMore: false}}, nil
}

// ---------------- getUnreadNotificationCount ----------------

func (s *NotificationService) UnreadCount(ctx context.Context, rc httpx.RequestContext) (int, error) {
	if rc.ActorID == "" {
		return 0, apierr.Unauthenticated("Missing token")
	}
	// R1: 仅返回 recipient_id = actor.id AND read_at IS NULL 的计数
	// R2: 不截断(大量未读由前端"99+"展示)
	// R3: 短期缓存(eventual consistency)由调用层决定,本 service 直读 DB
	return s.notif.CountUnread(ctx, rc.ActorID)
}

// ---------------- markNotificationRead ----------------

func (s *NotificationService) MarkRead(ctx context.Context, rc httpx.RequestContext, id string) (*dto.Notification, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R1: notification 必须存在
	n, err := s.notif.GetByID(ctx, id)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("NOTIFICATION_NOT_FOUND", "Notification not found")
	}
	if err != nil {
		return nil, err
	}
	// R2: 必须是收件人(v1 提案返回 403;实现层防枚举可改为 404)
	if n.RecipientID != rc.ActorID {
		return nil, apierr.Forbidden("Not your notification")
	}
	// R3: read_at IS NULL → now();R4: 已读则幂等(UPDATE WHERE read_at IS NULL 自然防双写)
	_, _ = s.notif.MarkRead(ctx, id, rc.ActorID)
	n, _ = s.notif.GetByID(ctx, id)
	return s.toDTO(ctx, n), nil
}

// ---------------- markAllNotificationsRead ----------------

func (s *NotificationService) MarkAllRead(ctx context.Context, rc httpx.RequestContext) (int, error) {
	if rc.ActorID == "" {
		return 0, apierr.Unauthenticated("Missing token")
	}
	// R1: 仅影响 recipient_id = actor.id AND read_at IS NULL
	// R2: 一律 read_at = now()
	// R3: 返回 marked_count = 实际更新行数(幂等:无未读时返回 0)
	n, err := s.notif.MarkAllRead(ctx, rc.ActorID)
	if err != nil {
		return 0, err
	}
	if n > 0 {
		s.events.Publish(ctx, "notification.bulk_read", map[string]any{"recipient_id": rc.ActorID, "marked_count": n})
	}
	return n, nil
}

func (s *NotificationService) toDTO(ctx context.Context, n *models.Notification) *dto.Notification {
	d := dto.Notification{
		ID: n.ID, RecipientID: n.RecipientID, Type: n.Type, TargetType: n.TargetType,
		Payload: json.RawMessage(n.Payload), CreatedAt: n.CreatedAt,
	}
	if n.ActorID.Valid {
		a := n.ActorID.String
		d.ActorID = &a
		if u, err := s.users.GetByID(ctx, a); err == nil {
			pub := dto.ToUserPublic(u)
			d.Actor = &pub
		}
	}
	if n.TargetID.Valid {
		t := n.TargetID.String
		d.TargetID = &t
	}
	if n.ReadAt.Valid {
		r := n.ReadAt.Time
		d.ReadAt = &r
	}
	return &d
}
