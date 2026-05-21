// users service:getMe / updateMe / getUserByUsername / deleteMe / userMentionLookup / setUserStatus / setUserRole / listUserThreads
package services

import (
	"context"
	"database/sql"
	"log/slog"
	"strings"
	"time"

	"bbs/internal/audit"
	"bbs/internal/auth"
	"bbs/internal/dto"
	apierr "bbs/internal/errors"
	"bbs/internal/events"
	"bbs/internal/httpx"
	"bbs/internal/models"
	"bbs/internal/repos"
)

// 共享:sql.NullTime → *time.Time
func nullTimePtr(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}

type UserService struct {
	users   *repos.UserRepo
	tokens  *repos.RefreshTokenRepo
	threads *repos.ThreadRepo
	audit   *audit.Service
	events  *events.Bus
	log     *slog.Logger
}

func NewUser(u *repos.UserRepo, t *repos.RefreshTokenRepo, th *repos.ThreadRepo, a *audit.Service, eb *events.Bus, l *slog.Logger) *UserService {
	return &UserService{users: u, tokens: t, threads: th, audit: a, events: eb, log: l}
}

// ---------------- getMe ----------------

func (s *UserService) GetMe(ctx context.Context, rc httpx.RequestContext) (*dto.UserPrivate, error) {
	// R1: 仅返回 actor.id;R2: 软删用户 token 失效拦截
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	u, err := s.users.GetByID(ctx, rc.ActorID)
	if err == sql.ErrNoRows || (err == nil && u.DeletedAt.Valid) {
		return nil, apierr.Unauthenticated("Account deleted")
	}
	if err != nil {
		return nil, err
	}
	// R3: banned/suspended 也允许看自己
	priv := dto.ToUserPrivate(u)
	return &priv, nil
}

// ---------------- updateMe ----------------

func (s *UserService) UpdateMe(ctx context.Context, rc httpx.RequestContext, req dto.UpdateMeRequest) (*dto.UserPrivate, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	u, err := s.users.GetByID(ctx, rc.ActorID)
	if err != nil {
		return nil, err
	}
	// R1: status='active' 且未软删
	if u.Status != "active" || u.DeletedAt.Valid {
		return nil, apierr.Forbidden("Account disabled")
	}
	// R3: display_name trim 后非空(若提供)
	if req.DisplayName != nil {
		trimmed := strings.TrimSpace(*req.DisplayName)
		if trimmed == "" {
			return nil, apierr.InvalidInput("display_name empty after trim")
		}
		req.DisplayName = &trimmed
	}
	if req.DisplayName == nil && req.AvatarURL == nil && req.Bio == nil {
		return nil, apierr.InvalidInput("at least one field required")
	}
	// R2: schema 已用 validator + DisallowUnknownFields 兜底 username/email/role/status

	// R4: 写入
	if err := s.users.UpdateProfile(ctx, u.ID, req.DisplayName, req.AvatarURL, req.Bio); err != nil {
		return nil, err
	}
	changed := []string{}
	if req.DisplayName != nil {
		changed = append(changed, "display_name")
		u.DisplayName = *req.DisplayName
	}
	if req.AvatarURL != nil {
		changed = append(changed, "avatar_url")
		u.AvatarURL.Valid = *req.AvatarURL != ""
		u.AvatarURL.String = *req.AvatarURL
	}
	if req.Bio != nil {
		changed = append(changed, "bio")
		u.Bio.Valid = *req.Bio != ""
		u.Bio.String = *req.Bio
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: u.ID, TargetID: u.ID, TargetType: "user", Action: "user.update", ChangedFields: changed})
	s.events.Publish(ctx, "user.updated", map[string]any{"user_id": u.ID, "changed_fields": changed})
	priv := dto.ToUserPrivate(u)
	return &priv, nil
}

// ---------------- getUserByUsername ----------------

func (s *UserService) GetByUsername(ctx context.Context, username string) (*dto.UserPublic, error) {
	u, err := s.users.GetByUsername(ctx, username)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("USER_NOT_FOUND", "User not found")
	}
	if err != nil {
		return nil, err
	}
	// R1: 软删 → 404;R2: banned → 404;R3: suspended → 200
	if u.DeletedAt.Valid || u.Status == "banned" {
		return nil, apierr.NotFound("USER_NOT_FOUND", "User not found")
	}
	pub := dto.ToUserPublic(u)
	return &pub, nil
}

// ---------------- deleteMe ----------------

func (s *UserService) DeleteMe(ctx context.Context, rc httpx.RequestContext, password string) (*dto.UserPrivate, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	u, err := s.users.GetByID(ctx, rc.ActorID)
	if err != nil {
		return nil, err
	}
	// R1: 校验 password
	if !auth.VerifyPassword(password, u.PasswordHash) {
		return nil, apierr.New("INVALID_PASSWORD", 403, "Invalid password")
	}
	// R2: 最后一个 active admin 不可注销(I6 + BR5)
	if u.Role == "admin" {
		n, err := s.users.CountActiveAdmins(ctx)
		if err != nil {
			return nil, err
		}
		if n <= 1 {
			return nil, apierr.New("LAST_ADMIN_PROTECTED", 403, "Cannot delete the last admin")
		}
	}
	// R3: 软删
	if err := s.users.SoftDelete(ctx, u.ID); err != nil {
		return nil, err
	}
	// R4: 吊销全部 refresh_token
	_ = s.tokens.RevokeAllForUser(ctx, u.ID)
	// R5: 不级联删内容
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: u.ID, TargetID: u.ID, TargetType: "user", Action: "user.delete"})
	s.events.Publish(ctx, "user.deleted", map[string]any{"user_id": u.ID})
	u, _ = s.users.GetByID(ctx, u.ID)
	priv := dto.ToUserPrivate(u)
	return &priv, nil
}

// ---------------- userMentionLookup ----------------

func (s *UserService) MentionLookup(ctx context.Context, q string, limit int) ([]dto.UserPublic, error) {
	if q == "" || len(q) > 32 {
		return nil, apierr.InvalidInput("q required, max 32 chars")
	}
	if limit < 1 || limit > 10 {
		limit = 10
	}
	// R1/R2/R3/R5: 仅 active 且未软删,前缀匹配,转义 % _,字典序,上限 limit
	users, err := s.users.MentionLookup(ctx, q, limit)
	if err != nil {
		return nil, err
	}
	out := make([]dto.UserPublic, 0, len(users))
	for i := range users {
		out = append(out, dto.ToUserPublic(&users[i]))
	}
	// R4: 0 命中也返回 200 + []
	return out, nil
}

// ---------------- setUserStatus ----------------

func (s *UserService) SetStatus(ctx context.Context, rc httpx.RequestContext, targetID string, req dto.SetUserStatusRequest) (*dto.UserPublic, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R1: actor.role IN (mod, admin)
	if rc.ActorRole != "moderator" && rc.ActorRole != "admin" {
		return nil, apierr.Forbidden("Insufficient role")
	}
	target, err := s.users.GetByID(ctx, targetID)
	if err == sql.ErrNoRows || (err == nil && target.DeletedAt.Valid) {
		return nil, apierr.NotFound("USER_NOT_FOUND", "User not found")
	}
	if err != nil {
		return nil, err
	}
	// R3: 不可对自己
	if target.ID == rc.ActorID {
		return nil, apierr.New("SELF_TARGET_NOT_ALLOWED", 403, "Cannot target self")
	}
	// R4: moderator 不可对 mod/admin
	if rc.ActorRole == "moderator" && (target.Role == "moderator" || target.Role == "admin") {
		return nil, apierr.Forbidden("Moderator cannot moderate mod/admin")
	}
	// R5: moderator 不可 ban
	if rc.ActorRole == "moderator" && req.Status == "banned" {
		return nil, apierr.Unprocessable("ILLEGAL_STATE_TRANSITION", "Moderator cannot ban")
	}
	prior := target.Status
	// R6: 同状态写入幂等
	if prior == req.Status {
		pub := dto.ToUserPublic(target)
		return &pub, nil
	}
	if err := s.users.UpdateStatus(ctx, target.ID, req.Status); err != nil {
		return nil, err
	}
	target.Status = req.Status
	// R7: 改 suspended/banned 时吊销全部 refresh_token
	if req.Status == "suspended" || req.Status == "banned" {
		_ = s.tokens.RevokeAllForUser(ctx, target.ID)
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{
		ActorID: rc.ActorID, TargetID: target.ID, TargetType: "user", Action: "user.set_status",
		ChangedFields: []string{"status"},
		Details:       map[string]any{"from": prior, "to": req.Status, "reason": req.Reason},
	})
	s.events.Publish(ctx, "user.status_changed", map[string]any{
		"user_id": target.ID, "from": prior, "to": req.Status, "by": rc.ActorID,
	})
	pub := dto.ToUserPublic(target)
	return &pub, nil
}

// ---------------- setUserRole ----------------

func (s *UserService) SetRole(ctx context.Context, rc httpx.RequestContext, targetID string, req dto.SetUserRoleRequest) (*dto.UserPublic, error) {
	if rc.ActorID == "" {
		return nil, apierr.Unauthenticated("Missing token")
	}
	// R1: admin only
	if rc.ActorRole != "admin" {
		return nil, apierr.Forbidden("Admin only")
	}
	target, err := s.users.GetByID(ctx, targetID)
	if err == sql.ErrNoRows || (err == nil && target.DeletedAt.Valid) {
		return nil, apierr.NotFound("USER_NOT_FOUND", "User not found")
	}
	if err != nil {
		return nil, err
	}
	// R3: 不可对自己
	if target.ID == rc.ActorID {
		return nil, apierr.New("SELF_TARGET_NOT_ALLOWED", 403, "Cannot change own role")
	}
	prior := target.Role
	// R5: 同 role 幂等
	if prior == req.Role {
		pub := dto.ToUserPublic(target)
		return &pub, nil
	}
	// R4: 最后一个 admin 不可降级
	if target.Role == "admin" && req.Role != "admin" {
		n, err := s.users.CountActiveAdmins(ctx)
		if err != nil {
			return nil, err
		}
		if n <= 1 {
			return nil, apierr.Unprocessable("LAST_ADMIN_PROTECTED", "Cannot demote the last admin")
		}
	}
	if err := s.users.UpdateRole(ctx, target.ID, req.Role); err != nil {
		return nil, err
	}
	target.Role = req.Role
	_ = s.audit.Log(ctx, rc, audit.Entry{
		ActorID: rc.ActorID, TargetID: target.ID, TargetType: "user", Action: "user.set_role",
		ChangedFields: []string{"role"},
		Details:       map[string]any{"from": prior, "to": req.Role},
	})
	s.events.Publish(ctx, "user.role_changed", map[string]any{
		"user_id": target.ID, "from": prior, "to": req.Role, "by": rc.ActorID,
	})
	pub := dto.ToUserPublic(target)
	return &pub, nil
}

// ---------------- listUserThreads ----------------

func (s *UserService) ListUserThreads(ctx context.Context, username string, limit int) (*dto.Page[dto.ThreadSummary], error) {
	if limit < 1 || limit > 50 {
		limit = 20
	}
	// R1: target 存在,deleted_at IS NULL AND status != 'banned'
	target, err := s.users.GetByUsername(ctx, username)
	if err == sql.ErrNoRows {
		return nil, apierr.NotFound("USER_NOT_FOUND", "User not found")
	}
	if err != nil {
		return nil, err
	}
	if target.DeletedAt.Valid || target.Status == "banned" {
		return nil, apierr.NotFound("USER_NOT_FOUND", "User not found")
	}
	// R2/R3: 仅 open|locked,排除 draft/hidden/软删;R4: 按 created_at DESC
	ts, err := s.threads.ListByUser(ctx, target.ID, limit)
	if err != nil {
		return nil, err
	}
	pub := dto.ToUserPublic(target)
	out := make([]dto.ThreadSummary, 0, len(ts))
	for i := range ts {
		t := &ts[i]
		out = append(out, dto.ThreadSummary{
			ID: t.ID, BoardID: t.BoardID, Title: t.Title, Status: t.Status,
			IsPinned: t.IsPinned, PostCount: t.PostCount, ViewCount: t.ViewCount,
			LastPostAt: nullTimePtr(t.LastPostAt), CreatedAt: t.CreatedAt, CreatedBy: t.CreatedBy,
			Author: &pub,
		})
	}
	return &dto.Page[dto.ThreadSummary]{Items: out, Pagination: dto.Pagination{HasMore: false}}, nil
}

// silence unused warnings (auth/models referenced via other files in same pkg)
var _ = models.User{}
var _ = auth.HashPassword
