package repos

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/jmoiron/sqlx"

	"bbs/internal/models"
)

type UserRepo struct{ db *sqlx.DB }

func NewUserRepo(db *sqlx.DB) *UserRepo { return &UserRepo{db: db} }

func (r *UserRepo) GetByID(ctx context.Context, id string) (*models.User, error) {
	var u models.User
	err := r.db.GetContext(ctx, &u, `SELECT * FROM users WHERE id = ?`, id)
	return &u, err
}

func (r *UserRepo) GetByUsername(ctx context.Context, username string) (*models.User, error) {
	var u models.User
	err := r.db.GetContext(ctx, &u, `SELECT * FROM users WHERE username = ?`, username)
	return &u, err
}

func (r *UserRepo) GetByIdentifier(ctx context.Context, id string) (*models.User, error) {
	// identifier 可能是 username 或 email
	var u models.User
	err := r.db.GetContext(ctx, &u, `SELECT * FROM users WHERE (username = ? OR email = ?) AND deleted_at IS NULL`, id, id)
	return &u, err
}

func (r *UserRepo) ExistsUsername(ctx context.Context, username string) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(1) FROM users WHERE username = ?`, username)
	return n > 0, err
}

func (r *UserRepo) ExistsEmail(ctx context.Context, email string) (bool, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(1) FROM users WHERE email = ?`, email)
	return n > 0, err
}

func (r *UserRepo) Insert(ctx context.Context, u *models.User) error {
	_, err := r.db.ExecContext(ctx,
		`INSERT INTO users (id, username, email, password_hash, display_name, avatar_url, bio, role, status, created_by)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		u.ID, u.Username, u.Email, u.PasswordHash, u.DisplayName,
		u.AvatarURL, u.Bio, u.Role, u.Status, u.CreatedBy,
	)
	return err
}

func (r *UserRepo) UpdateProfile(ctx context.Context, id string, display *string, avatar *string, bio *string) error {
	set := []string{}
	args := []any{}
	if display != nil {
		set = append(set, "display_name = ?")
		args = append(args, *display)
	}
	if avatar != nil {
		set = append(set, "avatar_url = ?")
		args = append(args, *avatar)
	}
	if bio != nil {
		set = append(set, "bio = ?")
		args = append(args, *bio)
	}
	if len(set) == 0 {
		return nil
	}
	args = append(args, id)
	_, err := r.db.ExecContext(ctx,
		`UPDATE users SET `+strings.Join(set, ", ")+` WHERE id = ?`, args...,
	)
	return err
}

func (r *UserRepo) UpdateLastLogin(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET last_login_at = ? WHERE id = ?`, time.Now().UTC(), id)
	return err
}

func (r *UserRepo) UpdateStatus(ctx context.Context, id, status string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET status = ? WHERE id = ?`, status, id)
	return err
}

func (r *UserRepo) UpdateRole(ctx context.Context, id, role string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET role = ? WHERE id = ?`, role, id)
	return err
}

func (r *UserRepo) CountActiveAdmins(ctx context.Context) (int, error) {
	var n int
	err := r.db.GetContext(ctx, &n, `SELECT COUNT(1) FROM users WHERE role = 'admin' AND deleted_at IS NULL`)
	return n, err
}

func (r *UserRepo) SoftDelete(ctx context.Context, id string) error {
	_, err := r.db.ExecContext(ctx, `UPDATE users SET deleted_at = ? WHERE id = ? AND deleted_at IS NULL`, time.Now().UTC(), id)
	return err
}

// MentionLookup: 前缀模糊查活跃用户(R1/R2),转义 %_。
func (r *UserRepo) MentionLookup(ctx context.Context, q string, limit int) ([]models.User, error) {
	esc := strings.NewReplacer("\\", "\\\\", "%", "\\%", "_", "\\_").Replace(q)
	var users []models.User
	err := r.db.SelectContext(ctx, &users,
		`SELECT * FROM users
		  WHERE status = 'active' AND deleted_at IS NULL
		    AND username LIKE ? ESCAPE '\\'
		  ORDER BY username ASC
		  LIMIT ?`,
		esc+"%", limit,
	)
	return users, err
}

func IsNoRows(err error) bool { return err == sql.ErrNoRows }
