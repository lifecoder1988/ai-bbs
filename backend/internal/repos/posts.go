package repos

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"

	"bbs/internal/models"
)

type PostRepo struct{ db *sqlx.DB }

func NewPostRepo(db *sqlx.DB) *PostRepo { return &PostRepo{db: db} }

func (r *PostRepo) GetByID(ctx context.Context, id string) (*models.Post, error) {
	var p models.Post
	err := r.db.GetContext(ctx, &p, `SELECT * FROM posts WHERE id = ?`, id)
	return &p, err
}

func (r *PostRepo) Insert(ctx context.Context, p *models.Post) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO posts (id, thread_id, parent_post_id, body, status, created_by)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		p.ID, p.ThreadID, p.ParentPostID, p.Body, p.Status, p.CreatedBy,
	)
	return err
}

func (r *PostRepo) UpdateBody(ctx context.Context, id, body string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE posts SET body = ? WHERE id = ?`, body, id)
	return err
}

func (r *PostRepo) SetStatusFrom(ctx context.Context, id, from, to string) (bool, error) {
	res, err := r.db.ExecContext(ctx, `UPDATE posts SET status = ? WHERE id = ? AND status = ?`, to, id, from)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *PostRepo) SoftDelete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE posts SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`, time.Now().UTC(), id)
	return err
}

// ListByThread 升序时间。排序 / placeholder 处理(hidden/软删 → "[已隐藏]/[已删除]")由 service 层做。
func (r *PostRepo) ListByThread(ctx context.Context, threadID string, limit int) ([]models.Post, error) {
	var ps []models.Post
	err := r.db.SelectContext(ctx, &ps,
		`SELECT * FROM posts WHERE thread_id = ? ORDER BY created_at ASC, id ASC LIMIT ?`,
		threadID, limit,
	)
	return ps, err
}

// LastPostAt 返回 thread 下未软删 post 的最大 created_at,无回帖返回 zero time。
func (r *PostRepo) LastPostAt(ctx context.Context, threadID string) (time.Time, error) {
	var t time.Time
	err := r.db.GetContext(ctx, &t,
		`SELECT COALESCE(MAX(created_at), '1970-01-01 00:00:00') FROM posts WHERE thread_id = ? AND deleted_at IS NULL`,
		threadID,
	)
	return t, err
}
