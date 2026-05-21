// 数据库实体 struct。和 schema 一一对应。
package models

import (
	"database/sql"
	"time"
)

type User struct {
	ID           string         `db:"id"`
	Username     string         `db:"username"`
	Email        string         `db:"email"`
	PasswordHash string         `db:"password_hash"`
	DisplayName  string         `db:"display_name"`
	AvatarURL    sql.NullString `db:"avatar_url"`
	Bio          sql.NullString `db:"bio"`
	Role         string         `db:"role"`
	Status       string         `db:"status"`
	LastLoginAt  sql.NullTime   `db:"last_login_at"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
	CreatedBy    sql.NullString `db:"created_by"`
	DeletedAt    sql.NullTime   `db:"deleted_at"`
}

type RefreshToken struct {
	JTI        string         `db:"jti"`
	UserID     string         `db:"user_id"`
	TokenHash  string         `db:"token_hash"`
	IssuedAt   time.Time      `db:"issued_at"`
	ExpiresAt  time.Time      `db:"expires_at"`
	RevokedAt  sql.NullTime   `db:"revoked_at"`
	IP         sql.NullString `db:"ip"`
	UserAgent  sql.NullString `db:"user_agent"`
}

type Board struct {
	ID           string         `db:"id"`
	Slug         string         `db:"slug"`
	Name         string         `db:"name"`
	Description  sql.NullString `db:"description"`
	SortOrder    int            `db:"sort_order"`
	IsArchived   bool           `db:"is_archived"`
	ThreadCount  int64          `db:"thread_count"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
	CreatedBy    string         `db:"created_by"`
	DeletedAt    sql.NullTime   `db:"deleted_at"`
}

type Thread struct {
	ID           string         `db:"id"`
	BoardID      string         `db:"board_id"`
	Title        string         `db:"title"`
	Body         string         `db:"body"`
	Status       string         `db:"status"`
	IsPinned     bool           `db:"is_pinned"`
	PostCount    int64          `db:"post_count"`
	ViewCount    int64          `db:"view_count"`
	LastPostAt   sql.NullTime   `db:"last_post_at"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
	CreatedBy    string         `db:"created_by"`
	DeletedAt    sql.NullTime   `db:"deleted_at"`
}

type Post struct {
	ID           string         `db:"id"`
	ThreadID     string         `db:"thread_id"`
	ParentPostID sql.NullString `db:"parent_post_id"`
	Body         string         `db:"body"`
	Status       string         `db:"status"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
	CreatedBy    string         `db:"created_by"`
	DeletedAt    sql.NullTime   `db:"deleted_at"`
}

type Tag struct {
	ID          string         `db:"id"`
	Slug        string         `db:"slug"`
	Name        string         `db:"name"`
	Description sql.NullString `db:"description"`
	UsageCount  int64          `db:"usage_count"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at"`
	CreatedBy   string         `db:"created_by"`
	DeletedAt   sql.NullTime   `db:"deleted_at"`
}

type ThreadTag struct {
	ThreadID  string    `db:"thread_id"`
	TagID     string    `db:"tag_id"`
	CreatedAt time.Time `db:"created_at"`
}

type Notification struct {
	ID          string         `db:"id"`
	RecipientID string         `db:"recipient_id"`
	ActorID     sql.NullString `db:"actor_id"`
	Type        string         `db:"type"`
	TargetType  string         `db:"target_type"`
	TargetID    sql.NullString `db:"target_id"`
	Payload     string         `db:"payload"` // JSON string
	ReadAt      sql.NullTime   `db:"read_at"`
	CreatedAt   time.Time      `db:"created_at"`
	UpdatedAt   time.Time      `db:"updated_at"`
}
