// Package repository — слой доступа к PostgreSQL. Только здесь выполняются SQL-запросы;
// все запросы параметризованы ($1, $2, …) — защита от SQL-инъекций.
package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrNotFound — запись не найдена.
var ErrNotFound = errors.New("запись не найдена")

// ErrDuplicate — нарушение ограничения UNIQUE.
var ErrDuplicate = errors.New("нарушение уникальности")

// DuplicateError содержит имя нарушенного UNIQUE-ограничения.
type DuplicateError struct{ Constraint string }

func (e *DuplicateError) Error() string {
	return "нарушение уникальности: " + e.Constraint
}
func (e *DuplicateError) Is(target error) bool { return target == ErrDuplicate }

// DBTX — общий интерфейс *sql.DB и *sql.Tx: один и тот же репозиторий
// работает и вне транзакции, и внутри неё.
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// TxManager управляет транзакциями.
type TxManager struct{ db *sql.DB }

// NewTxManager создаёт менеджер транзакций.
func NewTxManager(db *sql.DB) *TxManager { return &TxManager{db: db} }

// WithTx выполняет fn в транзакции: COMMIT при успехе, ROLLBACK при любой ошибке или panic.
func (m *TxManager) WithTx(ctx context.Context, fn func(tx *sql.Tx) error) (err error) {
	tx, err := m.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelReadCommitted})
	if err != nil {
		return fmt.Errorf("begin: %w", err)
	}
	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p)
		}
		if err != nil {
			_ = tx.Rollback() // ROLLBACK: все изменения транзакции отменяются
		}
	}()
	if err = fn(tx); err != nil {
		return err
	}
	if err = tx.Commit(); err != nil {
		return fmt.Errorf("commit: %w", err)
	}
	return nil
}

// mapError переводит ошибки драйвера в ошибки репозитория.
func mapError(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23505" { // unique_violation
		return &DuplicateError{Constraint: pgErr.ConstraintName}
	}
	return err
}

// likePattern экранирует спецсимволы LIKE (%, _, \) в пользовательском вводе.
func likePattern(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return "%" + r.Replace(s) + "%"
}
