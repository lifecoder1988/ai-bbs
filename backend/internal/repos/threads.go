package repos

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"bbs/internal/models"
)

type ThreadRepo struct{ db *sqlx.DB }

func NewThreadRepo(db *sqlx.DB) *ThreadRepo { return &ThreadRepo{db: db} }

func (r *ThreadRepo) GetByID(ctx context.Context, id string) (*models.Thread, error) {
	var t models.Thread
	err := r.db.GetContext(ctx, &t, `SELECT * FROM threads WHERE id = ?`, id)
	return &t, err
}

func (r *ThreadRepo) Insert(ctx context.Context, t *models.Thread) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO threads (id, board_id, title, body, status, created_by)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		t.ID, t.BoardID, t.Title, t.Body, t.Status, t.CreatedBy,
	)
	return err
}

func (r *ThreadRepo) Update(ctx context.Context, id string, title *string, body *string) error {
	set := []string{}
	args := []any{}
	if title != nil {
		set = append(set, "title = ?")
		args = append(args, *title)
	}
	if body != nil {
		set = append(set, "body = ?")
		args = append(args, *body)
	}
	if len(set) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := r.db.ExecContext(ctx,
		`UPDATE threads SET `+strings.Join(set, ", ")+` WHERE id = ?`, args...,
	)
	return err
}

// SetStatusFrom 原子 status 切换:UPDATE WHERE status=oldStatus,返回是否变化。
func (r *ThreadRepo) SetStatusFrom(ctx context.Context, id, from, to string, extra string, extraArgs ...any) (bool, error) {
	q := `UPDATE threads SET status = ?`
	if extra != "" {
		q += ", " + extra
	}
	q += ` WHERE id = ? AND status = ?`
	args := append([]any{to}, extraArgs...)
	args = append(args, id, from)
	res, err := r.db.ExecContext(ctx, q, args...)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *ThreadRepo) SetPinned(ctx context.Context, id string, pinned bool) (bool, error) {
	v := 0
	prior := 1
	if pinned {
		v, prior = 1, 0
	}
	res, err := r.db.ExecContext(ctx, `UPDATE threads SET is_pinned = ? WHERE id = ? AND is_pinned = ?`, v, id, prior)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *ThreadRepo) SoftDelete(ctx context.Context, id string) (priorStatus string, err error) {
	t, err := r.GetByID(ctx, id)
	if err != nil {
		return "", err
	}
	priorStatus = t.Status
	_, err = r.db.ExecContext(ctx, `UPDATE threads SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`, time.Now().UTC(), id)
	return
}

func (r *ThreadRepo) IncrementViewCount(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE threads SET view_count = view_count + 1 WHERE id = ?`, id)
	return err
}

func (r *ThreadRepo) IncrementPostCount(ctx context.Context, id string, delta int64, lastPostAt time.Time) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE threads SET post_count = GREATEST(post_count + ?, 0), last_post_at = ? WHERE id = ?`,
		delta, lastPostAt, id,
	)
	return err
}

// ListByBoard 公开版块帖列表(R2: open|locked,排除 draft/hidden/软删)。
func (r *ThreadRepo) ListByBoard(ctx context.Context, boardID string, tagID string, limit int) ([]models.Thread, error) {
	q := `SELECT t.* FROM threads t`
	args := []any{}
	if tagID != "" {
		q += ` JOIN thread_tags tt ON tt.thread_id = t.id`
		args = append(args, tagID)
	}
	q += ` WHERE t.deleted_at IS NULL AND t.status IN ('open','locked') AND t.board_id = ?`
	args = append(args, boardID)
	if tagID != "" {
		q += ` AND tt.tag_id = ?`
	}
	q += ` ORDER BY t.is_pinned DESC, COALESCE(t.last_post_at, t.created_at) DESC, t.created_at DESC LIMIT ?`
	args = append(args, limit)
	var ts []models.Thread
	err := r.db.SelectContext(ctx, &ts, q, args...)
	return ts, err
}

// ListByUser 公开主页"TA 的主题"(listUserThreads):仅 open|locked,排除 draft/hidden/软删。
func (r *ThreadRepo) ListByUser(ctx context.Context, userID string, limit int) ([]models.Thread, error) {
	var ts []models.Thread
	err := r.db.SelectContext(ctx, &ts,
		`SELECT * FROM threads
		  WHERE created_by = ? AND deleted_at IS NULL AND status IN ('open','locked')
		  ORDER BY created_at DESC LIMIT ?`,
		userID, limit,
	)
	return ts, err
}

// ListMine 我的主题(listMyThreads):全 status,排除软删。
func (r *ThreadRepo) ListMine(ctx context.Context, userID string, statusFilter string, limit int) ([]models.Thread, error) {
	q := `SELECT * FROM threads WHERE created_by = ? AND deleted_at IS NULL`
	args := []any{userID}
	if statusFilter != "" {
		q += ` AND status = ?`
		args = append(args, statusFilter)
	}
	q += ` ORDER BY created_at DESC LIMIT ?`
	args = append(args, limit)
	var ts []models.Thread
	err := r.db.SelectContext(ctx, &ts, q, args...)
	return ts, err
}

// ListByTag for listTagThreads:跨 board 列出某 tag 的 thread。
func (r *ThreadRepo) ListByTag(ctx context.Context, tagID string, limit int) ([]models.Thread, error) {
	var ts []models.Thread
	err := r.db.SelectContext(ctx, &ts,
		`SELECT t.* FROM threads t
		  JOIN thread_tags tt ON tt.thread_id = t.id
		  WHERE tt.tag_id = ? AND t.deleted_at IS NULL AND t.status IN ('open','locked')
		  ORDER BY t.is_pinned DESC, COALESCE(t.last_post_at, t.created_at) DESC LIMIT ?`,
		tagID, limit,
	)
	return ts, err
}
