package repos

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"

	"bbs/internal/models"
)

type RefreshTokenRepo struct{ db *sqlx.DB }

func NewRefreshTokenRepo(db *sqlx.DB) *RefreshTokenRepo { return &RefreshTokenRepo{db: db} }

func (r *RefreshTokenRepo) Insert(ctx context.Context, t *models.RefreshToken) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO refresh_tokens (jti, user_id, token_hash, expires_at, ip, user_agent)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		t.JTI, t.UserID, t.TokenHash, t.ExpiresAt, t.IP, t.UserAgent,
	)
	return err
}

func (r *RefreshTokenRepo) GetByJTI(ctx context.Context, jti string) (*models.RefreshToken, error) {
	var t models.RefreshToken
	err := r.db.GetContext(ctx, &t, `SELECT * FROM refresh_tokens WHERE jti = ?`, jti)
	return &t, err
}

// Revoke 把指定 jti 标 revoked,返回是否实际更新(用于乐观锁防并发刷新)。
func (r *RefreshTokenRepo) Revoke(ctx context.Context, jti string) (bool, error) {
	res, err := r.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = ? WHERE jti = ? AND revoked_at IS NULL`,
		time.Now().UTC(), jti,
	)
	if err != nil {
		return false, err
	}
	n, _ := res.RowsAffected()
	return n > 0, nil
}

// RevokeAllForUser R5 链式吊销(检测 token 重用攻击)。
func (r *RefreshTokenRepo) RevokeAllForUser(ctx context.Context, userID string) error {
	_, err := r.db.ExecContext(ctx,
		`UPDATE refresh_tokens SET revoked_at = ? WHERE user_id = ? AND revoked_at IS NULL`,
		time.Now().UTC(), userID,
	)
	return err
}
