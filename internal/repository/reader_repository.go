package repository

import (
	"context"
	"database/sql"

	"github.com/AppakGQ/library-management-api/internal/models"
)

const readerColumns = `id, first_name, last_name, email, age, is_active`

// ReaderRepository — SQL-операции с таблицей readers.
type ReaderRepository struct{ db DBTX }

// NewReaderRepository создаёт репозиторий читателей.
func NewReaderRepository(db DBTX) *ReaderRepository { return &ReaderRepository{db: db} }

// WithTx возвращает копию репозитория внутри транзакции.
func (r *ReaderRepository) WithTx(tx *sql.Tx) *ReaderRepository { return &ReaderRepository{db: tx} }

func scanReader(row interface{ Scan(...any) error }) (*models.Reader, error) {
	var rd models.Reader
	if err := row.Scan(&rd.ID, &rd.FirstName, &rd.LastName, &rd.Email, &rd.Age, &rd.IsActive); err != nil {
		return nil, mapError(err)
	}
	return &rd, nil
}

// List — все читатели; name — необязательный поиск по имени/фамилии.
func (r *ReaderRepository) List(ctx context.Context, name string) ([]models.Reader, error) {
	q := `SELECT ` + readerColumns + ` FROM readers`
	var args []any
	if name != "" {
		q += ` WHERE (first_name || ' ' || last_name) ILIKE $1`
		args = append(args, likePattern(name))
	}
	rows, err := r.db.QueryContext(ctx, q+` ORDER BY id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	readers := make([]models.Reader, 0)
	for rows.Next() {
		rd, err := scanReader(rows)
		if err != nil {
			return nil, err
		}
		readers = append(readers, *rd)
	}
	return readers, rows.Err()
}

// GetByID — читатель по ID.
func (r *ReaderRepository) GetByID(ctx context.Context, id int) (*models.Reader, error) {
	return scanReader(r.db.QueryRowContext(ctx, `SELECT `+readerColumns+` FROM readers WHERE id = $1`, id))
}

// GetForUpdate — читатель с блокировкой строки: сериализует проверку лимита выдач.
func (r *ReaderRepository) GetForUpdate(ctx context.Context, id int) (*models.Reader, error) {
	return scanReader(r.db.QueryRowContext(ctx, `SELECT `+readerColumns+` FROM readers WHERE id = $1 FOR UPDATE`, id))
}

// EmailTaken — занят ли Email другим читателем.
func (r *ReaderRepository) EmailTaken(ctx context.Context, email string, exceptID int) (bool, error) {
	var exists bool
	err := r.db.QueryRowContext(ctx,
		`SELECT EXISTS (SELECT 1 FROM readers WHERE email = $1 AND id <> $2)`, email, exceptID).Scan(&exists)
	return exists, err
}

// Create — вставка читателя.
func (r *ReaderRepository) Create(ctx context.Context, rd *models.Reader) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO readers (first_name, last_name, email, age, is_active)
		 VALUES ($1, $2, $3, $4, $5) RETURNING id`,
		rd.FirstName, rd.LastName, rd.Email, rd.Age, rd.IsActive).Scan(&rd.ID)
	return mapError(err)
}

// Update — обновление читателя.
func (r *ReaderRepository) Update(ctx context.Context, rd *models.Reader) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE readers SET first_name=$1, last_name=$2, email=$3, age=$4, is_active=$5 WHERE id=$6`,
		rd.FirstName, rd.LastName, rd.Email, rd.Age, rd.IsActive, rd.ID)
	return checkAffected(res, err)
}

// Delete — удаление читателя.
func (r *ReaderRepository) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM readers WHERE id = $1`, id)
	return checkAffected(res, err)
}
