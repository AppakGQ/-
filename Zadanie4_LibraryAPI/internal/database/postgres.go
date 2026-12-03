// Package database — подключение к PostgreSQL через database/sql + pgx (stdlib).
package database

import (
	"context"
	"database/sql"
	"database/sql/driver"
	"errors"
	"fmt"
	"net"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	_ "github.com/jackc/pgx/v5/stdlib" // регистрирует драйвер "pgx"
)

// ErrUnavailable — база данных временно недоступна (→ HTTP 503).
var ErrUnavailable = errors.New("база данных недоступна")

// Open открывает пул соединений и проверяет подключение (Ping с таймаутом).
// Если Ping не прошёл, *sql.DB всё равно возвращается: пул переподключится
// автоматически, когда PostgreSQL станет доступен.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, fmt.Errorf("открытие пула: %w", err)
	}
	db.SetMaxOpenConns(25)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	if err := Ping(ctx, db); err != nil {
		return db, err
	}
	return db, nil
}

// Ping проверяет соединение с таймаутом 2 секунды.
func Ping(ctx context.Context, db *sql.DB) error {
	if db == nil {
		return ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	return nil
}

// IsUnavailable определяет ошибки подключения/таймаута (→ 503),
// в отличие от ошибок SQL-запроса (→ 500).
func IsUnavailable(err error) bool {
	if err == nil {
		return false
	}
	var connErr *pgconn.ConnectError
	var netErr net.Error
	return errors.Is(err, ErrUnavailable) ||
		errors.Is(err, driver.ErrBadConn) ||
		errors.Is(err, sql.ErrConnDone) ||
		errors.Is(err, context.DeadlineExceeded) ||
		errors.As(err, &connErr) ||
		errors.As(err, &netErr)
}
