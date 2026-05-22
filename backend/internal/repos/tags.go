package repos

import (
	"context"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"bbs/internal/models"
)

type TagRepo struct{ db *sqlx.DB }

func NewTagRepo(db *sqlx.DB) *TagRepo { return &TagRepo{db: db} }

// 显式列名:避免 SELECT * 命中生成列 slug_active(struct 没此字段,sqlx 会 missing destination 报错)
const tagCols = `id, slug, name, description, usage_count, created_at, updated_at, created_by, deleted_at`

func (r *TagRepo) GetByID(ctx context.Context, id string) (*models.Tag, error) {
	var t models.Tag
	err := r.db.GetContext(ctx, &t, `SELECT `+tagCols+` FROM tags WHERE id = ?`, id)
	return &t, err
}

func (r *TagRepo) GetBySlugActive(ctx context.Context, slug string) (*models.Tag, error) {
	var t models.Tag
	err := r.db.GetContext(ctx, &t, `SELECT `+tagCols+` FROM tags WHERE slug = ? AND deleted_at IS NULL`, slug)
	return &t, err
}

func (r *TagRepo) ExistsActiveSlug(ctx context.Context, slug string) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(1) FROM tags WHERE slug = ? AND deleted_at IS NULL`, slug)
	return n > 0, err
}

func (r *TagRepo) Insert(ctx context.Context, t *models.Tag) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO tags (id, slug, name, description, created_by) VALUES (?, ?, ?, ?, ?)`,
		t.ID, t.Slug, t.Name, t.Description, t.CreatedBy,
	)
	return err
}

func (r *TagRepo) Update(ctx context.Context, id string, name *string, description *string) error {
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
	if len(set) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := r.db.ExecContext(ctx,
		`UPDATE tags SET `+strings.Join(set, ", ")+` WHERE id = ?`, args...,
	)
	return err
}

func (r *TagRepo) SoftDelete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE tags SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`, time.Now().UTC(), id)
	return err
}

func (r *TagRepo) IncrementUsage(ctx context.Context, id string, delta int64) error {
	_, err := r.db.ExecContext(ctx, `UPDATE tags SET usage_count = GREATEST(usage_count + ?, 0) WHERE id = ?`, delta, id)
	return err
}

func (r *TagRepo) List(ctx context.Context, sortBy, q string, limit int) ([]models.Tag, error) {
	query := `SELECT ` + tagCols + ` FROM tags WHERE deleted_at IS NULL`
	args := []any{}
	if q != "" {
		esc := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(strings.ToLower(q))
		query += ` AND (LOWER(name) LIKE ? ESCAPE '\\' OR LOWER(slug) LIKE ? ESCAPE '\\')`
		args = append(args, "%"+esc+"%", esc+"%")
	}
	switch sortBy {
	case "name":
		query += ` ORDER BY name ASC, id ASC`
	case "created_at":
		query += ` ORDER BY created_at DESC, id ASC`
	default:
		query += ` ORDER BY usage_count DESC, id ASC`
	}
	query += ` LIMIT ?`
	args = append(args, limit)
	var ts []models.Tag
	err := r.db.SelectContext(ctx, &ts, query, args...)
	return ts, err
}

// ----- thread_tags -----

func (r *TagRepo) AttachTag(ctx context.Context, threadID, tagID string) (added bool, err error) {
	res, err := r.db.ExecContext(ctx,
		`INSERT IGNORE INTO thread_tags (thread_id, tag_id) VALUES (?, ?)`,
		threadID, tagID,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *TagRepo) DetachTag(ctx context.Context, threadID, tagID string) (removed bool, err error) {
	res, err := r.db.ExecContext(ctx,
		`DELETE FROM thread_tags WHERE thread_id = ? AND tag_id = ?`,
		threadID, tagID,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *TagRepo) CountTagsOfThread(ctx context.Context, threadID string) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(1) FROM thread_tags WHERE thread_id = ?`, threadID)
	return n, err
}

func (r *TagRepo) ListTagsOfThreads(ctx context.Context, threadIDs []string) (map[string][]models.Tag, error) {
	out := map[string][]models.Tag{}
	if len(threadIDs) == 0 {
		return out, nil
	}
	q, args, err := sqlx.In(
		`SELECT tt.thread_id AS thread_id,
		        t.id, t.slug, t.name, t.description, t.usage_count, t.created_at, t.updated_at, t.created_by, t.deleted_at
		 FROM thread_tags tt
		 JOIN tags t ON t.id = tt.tag_id
		 WHERE tt.thread_id IN (?) AND t.deleted_at IS NULL`,
		threadIDs,
	)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.QueryxContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var threadID string
		var t models.Tag
		// 我们需要扫描第一列到 threadID,再把后面的扫到 tag
		// sqlx 不支持混合,改写为手工 cols
		// 简化:用一个结构体接收
		type row struct {
			ThreadID string `db:"thread_id"`
			models.Tag
		}
		var rr row
		if err := rows.StructScan(&rr); err != nil {
			return nil, err
		}
		threadID = rr.ThreadID
		t = rr.Tag
		out[threadID] = append(out[threadID], t)
	}
	return out, nil
}
