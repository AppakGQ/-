package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/AppakGQ/library-management-api/internal/models"
)

const bookColumns = `id, title, author, year, genre, total_copies, available_copies`

// BookRepository — SQL-операции с таблицей books.
type BookRepository struct{ db DBTX }

// NewBookRepository создаёт репозиторий книг.
func NewBookRepository(db DBTX) *BookRepository { return &BookRepository{db: db} }

// WithTx возвращает копию репозитория, работающую внутри транзакции.
func (r *BookRepository) WithTx(tx *sql.Tx) *BookRepository { return &BookRepository{db: tx} }

func scanBook(row interface{ Scan(...any) error }) (*models.Book, error) {
	var b models.Book
	if err := row.Scan(&b.ID, &b.Title, &b.Author, &b.Year, &b.Genre, &b.TotalCopies, &b.AvailableCopies); err != nil {
		return nil, mapError(err)
	}
	return &b, nil
}

func (r *BookRepository) query(ctx context.Context, q string, args ...any) ([]models.Book, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	books := make([]models.Book, 0)
	for rows.Next() {
		b, err := scanBook(rows)
		if err != nil {
			return nil, err
		}
		books = append(books, *b)
	}
	return books, rows.Err()
}

// List — все книги.
func (r *BookRepository) List(ctx context.Context) ([]models.Book, error) {
	return r.query(ctx, `SELECT `+bookColumns+` FROM books ORDER BY id`)
}

// Search — фильтрация. WHERE собирается только из плейсхолдеров $n,
// пользовательские значения передаются отдельно как параметры.
func (r *BookRepository) Search(ctx context.Context, f models.BookFilter) ([]models.Book, error) {
	var conds []string
	var args []any
	add := func(cond string, val any) {
		args = append(args, val)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	if f.Title != "" {
		add("title ILIKE $%d", likePattern(f.Title))
	}
	if f.Author != "" {
		add("author ILIKE $%d", likePattern(f.Author))
	}
	if f.Genre != "" {
		add("lower(genre) = lower($%d)", f.Genre)
	}
	if f.Year != 0 {
		add("year = $%d", f.Year)
	}
	q := `SELECT ` + bookColumns + ` FROM books`
	if len(conds) > 0 {
		q += " WHERE " + strings.Join(conds, " AND ")
	}
	return r.query(ctx, q+" ORDER BY id", args...)
}

// GetByID — книга по ID.
func (r *BookRepository) GetByID(ctx context.Context, id int) (*models.Book, error) {
	return scanBook(r.db.QueryRowContext(ctx, `SELECT `+bookColumns+` FROM books WHERE id = $1`, id))
}

// GetForUpdate — книга по ID с блокировкой строки (SELECT … FOR UPDATE).
// Параллельные транзакции, выдающие эту же книгу, ждут COMMIT/ROLLBACK.
func (r *BookRepository) GetForUpdate(ctx context.Context, id int) (*models.Book, error) {
	return scanBook(r.db.QueryRowContext(ctx, `SELECT `+bookColumns+` FROM books WHERE id = $1 FOR UPDATE`, id))
}

// Create — вставка книги.
func (r *BookRepository) Create(ctx context.Context, b *models.Book) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO books (title, author, year, genre, total_copies, available_copies)
		 VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		b.Title, b.Author, b.Year, b.Genre, b.TotalCopies, b.AvailableCopies).Scan(&b.ID)
	return mapError(err)
}

// Update — обновление всех полей книги.
func (r *BookRepository) Update(ctx context.Context, b *models.Book) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE books SET title=$1, author=$2, year=$3, genre=$4, total_copies=$5, available_copies=$6
		 WHERE id=$7`,
		b.Title, b.Author, b.Year, b.Genre, b.TotalCopies, b.AvailableCopies, b.ID)
	return checkAffected(res, err)
}

// SetAvailable — изменение количества доступных экземпляров.
func (r *BookRepository) SetAvailable(ctx context.Context, id, available int) error {
	res, err := r.db.ExecContext(ctx, `UPDATE books SET available_copies = $1 WHERE id = $2`, available, id)
	return checkAffected(res, err)
}

// Delete — удаление книги.
func (r *BookRepository) Delete(ctx context.Context, id int) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM books WHERE id = $1`, id)
	return checkAffected(res, err)
}

func checkAffected(res sql.Result, err error) error {
	if err != nil {
		return mapError(err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
