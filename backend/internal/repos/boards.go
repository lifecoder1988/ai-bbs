package repos

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"bbs/internal/models"
)

type BoardRepo struct{ db *sqlx.DB }

func NewBoardRepo(db *sqlx.DB) *BoardRepo { return &BoardRepo{db: db} }

func (r *BoardRepo) GetByID(ctx context.Context, id string) (*models.Board, error) {
	var b models.Board
	err := r.db.GetContext(ctx, &b, `SELECT * FROM boards WHERE id = ?`, id)
	return &b, err
}

func (r *BoardRepo) GetBySlug(ctx context.Context, slug string) (*models.Board, error) {
	var b models.Board
	err := r.db.GetContext(ctx, &b, `SELECT * FROM boards WHERE slug = ? AND deleted_at IS NULL`, slug)
	return &b, err
}

func (r *BoardRepo) ExistsSlug(ctx context.Context, slug string) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(1) FROM boards WHERE slug = ?`, slug)
	return n > 0, err
}

func (r *BoardRepo) List(ctx context.Context, includeArchived bool) ([]models.Board, error) {
	q := `SELECT * FROM boards WHERE deleted_at IS NULL`
	if !includeArchived {
		q += ` AND is_archived = 0`
	}
	q += ` ORDER BY sort_order ASC, created_at ASC`
	var bs []models.Board
	err := r.db.SelectContext(ctx, &bs, q)
	return bs, err
}

func (r *BoardRepo) Insert(ctx context.Context, b *models.Board) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO boards (id, slug, name, description, sort_order, created_by)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		b.ID, b.Slug, b.Name, b.Description, b.SortOrder, b.CreatedBy,
	)
	return err
}

func (r *BoardRepo) Update(ctx context.Context, id string, name *string, description *string, sortOrder *int) error {
	set := []string{}
	args := []any{}
	if name != nil {
		set = append(set, "name = ?")
		args = append(args, *name)
	}
	if description != nil {
		set = append(set, "description = ?")
		args = append(args, *description)
	}
	if sortOrder != nil {
		set = append(set, "sort_order = ?")
		args = append(args, *sortOrder)
	}
	if len(set) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := r.db.ExecContext(ctx,
		`UPDATE boards SET `+strings.Join(set, ", ")+` WHERE id = ?`, args...,
	)
	return err
}

// SetArchived 幂等设置 is_archived,返回是否实际变化。
func (r *BoardRepo) SetArchived(ctx context.Context, id string, archived bool) (bool, error) {
	prior := 0
	if archived {
		prior = 0
	} else {
		prior = 1
	}
	v := 0
	if archived {
		v = 1
	}
	res, err := r.db.ExecContext(ctx, `UPDATE boards SET is_archived = ? WHERE id = ? AND is_archived = ?`, v, id, prior)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *BoardRepo) SoftDelete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE boards SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`, time.Now().UTC(), id)
	return err
}

func (r *BoardRepo) IncrementThreadCount(ctx context.Context, id string, delta int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE boards SET thread_count = GREATEST(thread_count + ?, 0) WHERE id = ?`, delta, id)
	return err
}
