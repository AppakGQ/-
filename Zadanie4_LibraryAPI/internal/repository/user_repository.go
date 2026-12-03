package repository

import (
	"context"
	"database/sql"

	"github.com/AppakGQ/library-management-api/internal/models"
)

const userColumns = `id, username, email, password_hash, role, created_at`

// UserRepository — SQL-операции с таблицей users.
type UserRepository struct{ db DBTX }

// NewUserRepository создаёт репозиторий пользователей.
func NewUserRepository(db DBTX) *UserRepository { return &UserRepository{db: db} }

func scanUser(row *sql.Row) (*models.User, error) {
	var u models.User
	if err := row.Scan(&u.ID, &u.Username, &u.Email, &u.PasswordHash, &u.Role, &u.CreatedAt); err != nil {
		return nil, mapError(err)
	}
	return &u, nil
}

// Create — регистрация пользователя (хеш пароля уже вычислен в сервисе).
func (r *UserRepository) Create(ctx context.Context, u *models.User) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO users (username, email, password_hash, role)
		 VALUES ($1, $2, $3, $4) RETURNING id, created_at`,
		u.Username, u.Email, u.PasswordHash, u.Role).Scan(&u.ID, &u.CreatedAt)
	return mapError(err)
}

// GetByEmail — пользователь по Email.
func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
	return scanUser(r.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE email = $1`, email))
}

// GetByID — пользователь по ID.
func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
	return scanUser(r.db.QueryRowContext(ctx, `SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

// SetRole — смена роли (используется административной командой и тестами).
func (r *UserRepository) SetRole(ctx context.Context, email, role string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE users SET role = $1 WHERE email = $2`, role, email)
	return checkAffected(res, err)
}
