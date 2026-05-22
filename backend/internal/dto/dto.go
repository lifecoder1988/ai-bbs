// API DTO(request/response 与 OpenAPI schema 一一对应)。所有 JSON 字段 snake_case。
package dto

import (
	"database/sql"
	"encoding/json"
	"time"

	"bbs/internal/models"
)

// ---------- common ----------

type Pagination struct {
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}

func PageOf[T any](items []T) Page[T] { return Page[T]{Items: items, Pagination: Pagination{HasMore: false}} }

type Page[T any] struct {
	Items      []T        `json:"items"`
	Pagination Pagination `json:"pagination"`
}

// ---------- user ----------

type UserPublic struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"display_name"`
	AvatarURL   *string   `json:"avatar_url"`
	Bio         *string   `json:"bio"`
	Role        string    `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
}

type UserPrivate struct {
	UserPublic
	Email       string     `json:"email"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

func ToUserPublic(u *models.User) UserPublic {
	return UserPublic{
		ID: u.ID, Username: u.Username, DisplayName: u.DisplayName,
		AvatarURL: nullStringP(u.AvatarURL), Bio: nullStringP(u.Bio),
		Role: u.Role, CreatedAt: u.CreatedAt,
	}
}

func ToUserPrivate(u *models.User) UserPrivate {
	return UserPrivate{
		UserPublic:  ToUserPublic(u),
		Email:       u.Email,
		Status:      u.Status,
		LastLoginAt: nullTimeP(u.LastLoginAt),
		UpdatedAt:   u.UpdatedAt,
		DeletedAt:   nullTimeP(u.DeletedAt),
	}
}

type RegisterRequest struct {
	Username    string `json:"username" validate:"required,min=3,max=32,username"`
	Email       string `json:"email" validate:"required,email"`
	Password    string `json:"password" validate:"required,min=8,max=128"`
	DisplayName string `json:"display_name,omitempty" validate:"omitempty,min=1,max=50"`
}

type LoginRequest struct {
	Identifier string `json:"identifier" validate:"required"`
	Password   string `json:"password" validate:"required"`
}

type TokenPair struct {
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresIn    int    `json:"expires_in"`
	TokenType    string `json:"token_type"`
}

type AuthResponse struct {
	User   UserPrivate `json:"user"`
	Tokens TokenPair   `json:"tokens"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" validate:"required"`
}

type UpdateMeRequest struct {
	DisplayName *string `json:"display_name,omitempty" validate:"omitempty,min=1,max=50"`
	AvatarURL   *string `json:"avatar_url,omitempty"`
	Bio         *string `json:"bio,omitempty" validate:"omitempty,max=500"`
}

type DeleteMeRequest struct {
	Password string `json:"password" validate:"required"`
}

type SetUserStatusRequest struct {
	Status string `json:"status" validate:"required,oneof=active suspended banned"`
	Reason string `json:"reason,omitempty" validate:"max=500"`
}

type SetUserRoleRequest struct {
	Role string `json:"role" validate:"required,oneof=user moderator admin"`
}

// ---------- board ----------

type Board struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	SortOrder   int        `json:"sort_order"`
	IsArchived  bool       `json:"is_archived"`
	ThreadCount int64      `json:"thread_count"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CreatedBy   string     `json:"created_by"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

func ToBoard(b *models.Board) Board {
	return Board{
		ID: b.ID, Slug: b.Slug, Name: b.Name, Description: nullStringP(b.Description),
		SortOrder: b.SortOrder, IsArchived: b.IsArchived, ThreadCount: b.ThreadCount,
		CreatedAt: b.CreatedAt, UpdatedAt: b.UpdatedAt, CreatedBy: b.CreatedBy,
		DeletedAt: nullTimeP(b.DeletedAt),
	}
}

type CreateBoardRequest struct {
	Slug        string `json:"slug" validate:"required,min=3,max=32,slug"`
	Name        string `json:"name" validate:"required,min=1,max=50"`
	Description string `json:"description,omitempty" validate:"omitempty,max=500"`
	SortOrder   int    `json:"sort_order,omitempty"`
}

type UpdateBoardRequest struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=50"`
	Description *string `json:"description,omitempty"`
	SortOrder   *int    `json:"sort_order,omitempty"`
}

// ---------- thread ----------

type Thread struct {
	ID          string       `json:"id"`
	BoardID     string       `json:"board_id"`
	Title       string       `json:"title"`
	Body        string       `json:"body,omitempty"`
	Status      string       `json:"status"`
	IsPinned    bool         `json:"is_pinned"`
	PostCount   int64        `json:"post_count"`
	ViewCount   int64        `json:"view_count"`
	LastPostAt  *time.Time   `json:"last_post_at"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at,omitempty"`
	CreatedBy   string       `json:"created_by"`
	DeletedAt   *time.Time   `json:"deleted_at,omitempty"`
	Author      *UserPublic  `json:"author,omitempty"`
	Tags        []Tag        `json:"tags,omitempty"`
}

type ThreadSummary struct {
	ID         string      `json:"id"`
	BoardID    string      `json:"board_id"`
	Title      string      `json:"title"`
	Status     string      `json:"status"`
	IsPinned   bool        `json:"is_pinned"`
	PostCount  int64       `json:"post_count"`
	ViewCount  int64       `json:"view_count"`
	LastPostAt *time.Time  `json:"last_post_at"`
	CreatedAt  time.Time   `json:"created_at"`
	CreatedBy  string      `json:"created_by"`
	Author     *UserPublic `json:"author,omitempty"`
	Tags       []Tag       `json:"tags,omitempty"`
}

type CreateThreadRequest struct {
	Title  string   `json:"title" validate:"required,min=1,max=200"`
	Body   string   `json:"body" validate:"required,min=1,max=50000"`
	Status string   `json:"status,omitempty" validate:"omitempty,oneof=draft open"`
	TagIDs []string `json:"tag_ids,omitempty" validate:"omitempty,max=5,dive,uuid"`
}

type UpdateThreadRequest struct {
	Title *string `json:"title,omitempty" validate:"omitempty,min=1,max=200"`
	Body  *string `json:"body,omitempty" validate:"omitempty,min=1,max=50000"`
}

type AttachThreadTagRequest struct {
	TagID string `json:"tag_id" validate:"required,uuid"`
}

type LockThreadRequest struct {
	Reason string `json:"reason,omitempty" validate:"max=500"`
}

// ---------- post ----------

type Post struct {
	ID            string             `json:"id"`
	ThreadID      string             `json:"thread_id"`
	ParentPostID  *string            `json:"parent_post_id"`
	Body          string             `json:"body"`
	Status        string             `json:"status"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
	CreatedBy     string             `json:"created_by"`
	DeletedAt     *time.Time         `json:"deleted_at"`
	Author        *UserPublic        `json:"author,omitempty"`
	ParentPreview *PostParentPreview `json:"parent_preview,omitempty"`
}

type PostParentPreview struct {
	ID        string      `json:"id"`
	Body      string      `json:"body"`
	CreatedBy string      `json:"created_by"`
	Author    *UserPublic `json:"author,omitempty"`
}

type CreatePostRequest struct {
	Body         string  `json:"body" validate:"required,min=1,max=20000"`
	ParentPostID *string `json:"parent_post_id,omitempty" validate:"omitempty,uuid"`
}

type UpdatePostRequest struct {
	Body string `json:"body" validate:"required,min=1,max=20000"`
}

// ---------- tag ----------

type Tag struct {
	ID          string     `json:"id"`
	Slug        string     `json:"slug"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	UsageCount  int64      `json:"usage_count"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
	CreatedBy   string     `json:"created_by"`
	DeletedAt   *time.Time `json:"deleted_at"`
}

func ToTag(t *models.Tag) Tag {
	return Tag{
		ID: t.ID, Slug: t.Slug, Name: t.Name, Description: nullStringP(t.Description),
		UsageCount: t.UsageCount, CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
		CreatedBy: t.CreatedBy, DeletedAt: nullTimeP(t.DeletedAt),
	}
}

type CreateTagRequest struct {
	Slug        string `json:"slug" validate:"required,min=2,max=32,slug"`
	Name        string `json:"name" validate:"required,min=1,max=50"`
	Description string `json:"description,omitempty" validate:"max=200"`
}

type UpdateTagRequest struct {
	Name        *string `json:"name,omitempty" validate:"omitempty,min=1,max=50"`
	Description *string `json:"description,omitempty"`
}

// ---------- notification ----------

type Notification struct {
	ID          string          `json:"id"`
	RecipientID string          `json:"recipient_id"`
	ActorID     *string         `json:"actor_id"`
	Type        string          `json:"type"`
	TargetType  string          `json:"target_type"`
	TargetID    *string         `json:"target_id"`
	Payload     json.RawMessage `json:"payload"`
	ReadAt      *time.Time      `json:"read_at"`
	CreatedAt   time.Time       `json:"created_at"`
	Actor       *UserPublic     `json:"actor,omitempty"`
}

// ---------- helpers ----------

func nullStringP(v sql.NullString) *string {
	if !v.Valid {
		return nil
	}
	s := v.String
	return &s
}

func nullTimeP(v sql.NullTime) *time.Time {
	if !v.Valid {
		return nil
	}
	t := v.Time
	return &t
}
