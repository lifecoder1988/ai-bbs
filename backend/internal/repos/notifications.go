package repos

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"

	"bbs/internal/models"
)

type NotificationRepo struct{ db *sqlx.DB }

func NewNotificationRepo(db *sqlx.DB) *NotificationRepo { return &NotificationRepo{db: db} }

// 显式列名:避免 SELECT * 命中生成列 hour_bucket(struct 没此字段)
const notifCols = `id, recipient_id, actor_id, type, target_type, target_id, payload, read_at, created_at, updated_at`

func (r *NotificationRepo) GetByID(ctx context.Context, id string) (*models.Notification, error) {
	var n models.Notification
	err := r.db.GetContext(ctx, &n, `SELECT `+notifCols+` FROM notifications WHERE id = ?`, id)
	return &n, err
}

// Insert 失败若是 unique violation(I6 去重)→ 返回 nil 但 err = ErrDuplicate。
var ErrDuplicate = mysqlErr(1062)

func mysqlErr(code uint16) error { return &mysql.MySQLError{Number: code} }

func IsDuplicate(err error) bool {
	if me, ok := err.(*mysql.MySQLError); ok && me.Number == 1062 {
		return true
	}
	return false
}

func (r *NotificationRepo) Insert(ctx context.Context, n *models.Notification) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO notifications (id, recipient_id, actor_id, type, target_type, target_id, payload)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		n.ID, n.RecipientID, n.ActorID, n.Type, n.TargetType, n.TargetID, n.Payload,
	)
	return err
}

func (r *NotificationRepo) ListForUser(ctx context.Context, userID string, onlyUnread bool, limit int) ([]models.Notification, error) {
	q := `SELECT ` + notifCols + ` FROM notifications WHERE recipient_id = ?`
	args := []any{userID}
	if onlyUnread {
		q += ` AND read_at IS NULL`
	}
	q += ` ORDER BY (read_at IS NULL) DESC, created_at DESC, id DESC LIMIT ?`
	args = append(args, limit)
	var ns []models.Notification
	err := r.db.SelectContext(ctx, &ns, q, args...)
	return ns, err
}

func (r *NotificationRepo) CountUnread(ctx context.Context, userID string) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(1) FROM notifications WHERE recipient_id = ? AND read_at IS NULL`, userID)
	return n, err
}

// MarkRead 幂等:UPDATE WHERE read_at IS NULL,返回是否实际变化。
func (r *NotificationRepo) MarkRead(ctx context.Context, id, recipientID string) (changed bool, err error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE notifications SET read_at = ? WHERE id = ? AND recipient_id = ? AND read_at IS NULL`,
		time.Now().UTC(), id, recipientID,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

func (r *NotificationRepo) MarkAllRead(ctx context.Context, recipientID string) (int, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE notifications SET read_at = ? WHERE recipient_id = ? AND read_at IS NULL`,
		time.Now().UTC(), recipientID,
	)
	if err != nil {
		return 0, err
	}
	n, _ := res.RowsAffected()
	return int(n), nil
}

func IsNoRowsNotification(err error) bool { return err == sql.ErrNoRows }

// 为 IDE 标 strings 包使用,避免 unused 警告
var _ = strings.ToLower
