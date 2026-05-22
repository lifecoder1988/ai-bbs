// auth service:registerUser / loginUser / refreshToken / logoutUser
// 所有 R 规则按业务契约 yaml 在对应位置标注。
package services

import (
	"context"
	"database/sql"
	"log/slog"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	"bbs/internal/audit"
	"bbs/internal/auth"
	"bbs/internal/dto"
	apierr "bbs/internal/errors"
	"bbs/internal/events"
	"bbs/internal/httpx"
	"bbs/internal/models"
	"bbs/internal/repos"
)

type AuthService struct {
	users    *repos.UserRepo
	tokens   *repos.RefreshTokenRepo
	jwt      *auth.JWTService
	audit    *audit.Service
	events   *events.Bus
	log      *slog.Logger
}

func NewAuth(u *repos.UserRepo, t *repos.RefreshTokenRepo, jw *auth.JWTService, a *audit.Service, eb *events.Bus, l *slog.Logger) *AuthService {
	return &AuthService{users: u, tokens: t, jwt: jw, audit: a, events: eb, log: l}
}

// ---------------- registerUser ----------------

func (s *AuthService) Register(ctx context.Context, rc httpx.RequestContext, req dto.RegisterRequest) (*dto.AuthResponse, error) {
	// R1: username trim 后非空且匹配正则(已由 validator 兜底)
	if req.Username == "" {
		return nil, apierr.InvalidInput("username required")
	}

	// R3: username 全局唯一(含已软删,永久冻结 D3)
	exists, err := s.users.ExistsUsername(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apierr.Conflict("USERNAME_TAKEN", "Username already in use")
	}

	// R2: email 全局唯一(含已软删)
	exists, err = s.users.ExistsEmail(ctx, req.Email)
	if err != nil {
		return nil, err
	}
	if exists {
		return nil, apierr.Conflict("EMAIL_TAKEN", "Email already in use")
	}

	// R4: password 强制 argon2 哈希
	hash, err := auth.HashPassword(req.Password)
	if err != nil {
		return nil, err
	}

	// R5: 新建用户默认 role=user, status=active
	displayName := req.DisplayName
	if displayName == "" {
		displayName = req.Username
	}
	u := &models.User{
		ID:           uuid.NewString(),
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: hash,
		DisplayName:  displayName,
		Role:         "user",
		Status:       "active",
	}
	if err := s.users.Insert(ctx, u); err != nil {
		// 兜底:DB UNIQUE 命中(R2/R3 防并发)
		if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
			return nil, apierr.Conflict("USERNAME_TAKEN", "Username or email already in use")
		}
		return nil, err
	}
	// re-read 取 DB 默认 timestamp(CURRENT_TIMESTAMP)
	u, err = s.users.GetByID(ctx, u.ID)
	if err != nil {
		return nil, err
	}

	// R6: 颁发 access + refresh token,refresh_token 落库
	tokens, err := s.issueTokens(ctx, rc, u)
	if err != nil {
		return nil, err
	}

	// --- side effects ---
	_ = s.audit.Log(ctx, rc, audit.Entry{
		ActorID: u.ID, TargetID: u.ID, TargetType: "user", Action: "user.register",
		ChangedFields: []string{"username", "email", "role", "status"},
		Details:       map[string]any{},
	})
	// R7: 发布事件 user.registered
	s.events.Publish(ctx, "user.registered", map[string]any{"user_id": u.ID})
	s.log.InfoContext(ctx, "user_registered", slog.String("user_id", u.ID), slog.String("trace_id", rc.TraceID))

	return &dto.AuthResponse{User: dto.ToUserPrivate(u), Tokens: *tokens}, nil
}

// ---------------- loginUser ----------------

func (s *AuthService) Login(ctx context.Context, rc httpx.RequestContext, req dto.LoginRequest) (*dto.AuthResponse, error) {
	// R1: identifier 先按 username,后按 email(由 repo 用 OR 实现)
	u, err := s.users.GetByIdentifier(ctx, req.Identifier)
	if err != nil {
		if err == sql.ErrNoRows {
			// R2: 不区分用户不存在 vs 密码错
			return nil, apierr.New("INVALID_CREDENTIALS", 401, "Invalid username or password")
		}
		return nil, err
	}
	// R3: suspended / banned / 软删 → 403
	if u.DeletedAt.Valid || u.Status == "banned" || u.Status == "suspended" {
		return nil, apierr.New("ACCOUNT_DISABLED", 403, "Account suspended or banned")
	}
	// R2: 密码 hash 比对失败 → 401
	if !auth.VerifyPassword(req.Password, u.PasswordHash) {
		return nil, apierr.New("INVALID_CREDENTIALS", 401, "Invalid username or password")
	}

	// R4: 更新 last_login_at(异步语义,这里同步执行;失败容忍)
	_ = s.users.UpdateLastLogin(ctx, u.ID)
	u.LastLoginAt.Valid = true
	u.LastLoginAt.Time = time.Now().UTC()

	// R5: 颁发 token
	tokens, err := s.issueTokens(ctx, rc, u)
	if err != nil {
		return nil, err
	}

	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: u.ID, TargetID: u.ID, TargetType: "user", Action: "user.login", Details: map[string]any{}})
	s.events.Publish(ctx, "user.logged_in", map[string]any{"user_id": u.ID})
	s.log.InfoContext(ctx, "user_logged_in", slog.String("user_id", u.ID), slog.String("trace_id", rc.TraceID))

	return &dto.AuthResponse{User: dto.ToUserPrivate(u), Tokens: *tokens}, nil
}

// ---------------- refreshToken ----------------

func (s *AuthService) Refresh(ctx context.Context, rc httpx.RequestContext, refreshTokenStr string) (*dto.TokenPair, error) {
	// R1: 解析 refresh_token jti / user_id
	claims, err := s.jwt.ParseRefresh(refreshTokenStr)
	if err != nil {
		return nil, apierr.New("INVALID_REFRESH_TOKEN", 401, "Refresh token invalid")
	}
	rec, err := s.tokens.GetByJTI(ctx, claims.Jti)
	if err != nil || rec.TokenHash != auth.HashToken(refreshTokenStr) {
		return nil, apierr.New("INVALID_REFRESH_TOKEN", 401, "Refresh token invalid")
	}
	if rec.RevokedAt.Valid {
		// R5: 检测 token 重用 → 吊销该 user 全部 refresh_token + 告警审计
		_ = s.tokens.RevokeAllForUser(ctx, rec.UserID)
		_ = s.audit.Log(ctx, rc, audit.Entry{
			ActorID: rec.UserID, TargetID: rec.UserID, TargetType: "user",
			Action: "auth.token_reuse_detected", Details: map[string]any{"jti": claims.Jti},
		})
		s.log.WarnContext(ctx, "token_reuse_detected", slog.String("user_id", rec.UserID), slog.String("jti", claims.Jti))
		return nil, apierr.New("INVALID_REFRESH_TOKEN", 401, "Refresh token invalid")
	}
	if time.Now().After(rec.ExpiresAt) {
		return nil, apierr.New("INVALID_REFRESH_TOKEN", 401, "Refresh token expired")
	}

	// R2: 用户必须仍可用
	u, err := s.users.GetByID(ctx, rec.UserID)
	if err != nil || u.DeletedAt.Valid || u.Status == "banned" || u.Status == "suspended" {
		return nil, apierr.New("INVALID_REFRESH_TOKEN", 401, "Refresh token invalid")
	}

	// R3: 旧 refresh_token 立即 revoke(乐观锁防并发)
	revoked, err := s.tokens.Revoke(ctx, claims.Jti)
	if err != nil {
		return nil, err
	}
	if !revoked {
		// 已被另一并发 refresh 抢先 revoke
		return nil, apierr.New("INVALID_REFRESH_TOKEN", 401, "Refresh token invalid")
	}

	// R4: 颁发新 access + refresh
	tokens, err := s.issueTokens(ctx, rc, u)
	if err != nil {
		return nil, err
	}
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: u.ID, TargetID: u.ID, TargetType: "user", Action: "user.refresh_token"})
	return tokens, nil
}

// ---------------- logoutUser ----------------

func (s *AuthService) Logout(ctx context.Context, rc httpx.RequestContext, refreshTokenStr string) error {
	if rc.ActorID == "" {
		return apierr.Unauthenticated("Missing token")
	}
	claims, err := s.jwt.ParseRefresh(refreshTokenStr)
	if err != nil {
		// R1: 不存在 / 已 revoked → 幂等 204
		return nil
	}
	rec, err := s.tokens.GetByJTI(ctx, claims.Jti)
	if err == sql.ErrNoRows {
		return nil // R1: 幂等
	}
	if err != nil {
		return err
	}
	// R2: refresh_token 必须属于当前 actor
	if rec.UserID != rc.ActorID {
		return apierr.Unauthenticated("Token mismatch")
	}
	// R3: revoke(若已 revoked 则无操作)
	_, _ = s.tokens.Revoke(ctx, claims.Jti)
	_ = s.audit.Log(ctx, rc, audit.Entry{ActorID: rc.ActorID, TargetID: rc.ActorID, TargetType: "user", Action: "user.logout"})
	return nil
}

// ---------------- helpers ----------------

func (s *AuthService) issueTokens(ctx context.Context, rc httpx.RequestContext, u *models.User) (*dto.TokenPair, error) {
	access, ttl, err := s.jwt.IssueAccess(u.ID, u.Role, u.Status)
	if err != nil {
		return nil, err
	}
	refresh, jti, exp, err := s.jwt.IssueRefresh(u.ID)
	if err != nil {
		return nil, err
	}
	rt := &models.RefreshToken{
		JTI:       jti,
		UserID:    u.ID,
		TokenHash: auth.HashToken(refresh),
		ExpiresAt: exp,
	}
	if rc.IP != "" {
		rt.IP.String = rc.IP
		rt.IP.Valid = true
	}
	if rc.UserAgent != "" {
		rt.UserAgent.String = rc.UserAgent
		rt.UserAgent.Valid = true
	}
	if err := s.tokens.Insert(ctx, rt); err != nil {
		return nil, err
	}
	return &dto.TokenPair{
		AccessToken:  access,
		RefreshToken: refresh,
		ExpiresIn:    int(ttl.Seconds()),
		TokenType:    "Bearer",
	}, nil
}
