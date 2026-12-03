package repository

import (
	"context"
	"database/sql"
	"time"

	"github.com/AppakGQ/library-management-api/internal/models"
)

const loanColumns = `id, book_id, reader_id, borrowed_at, due_date, returned_at, is_returned`

// LoanRepository — SQL-операции с таблицей loans.
type LoanRepository struct{ db DBTX }

// NewLoanRepository создаёт репозиторий выдач.
func NewLoanRepository(db DBTX) *LoanRepository { return &LoanRepository{db: db} }

// WithTx возвращает копию репозитория внутри транзакции.
func (r *LoanRepository) WithTx(tx *sql.Tx) *LoanRepository { return &LoanRepository{db: tx} }

func scanLoan(row interface{ Scan(...any) error }) (*models.Loan, error) {
	var l models.Loan
	var returned sql.NullTime
	if err := row.Scan(&l.ID, &l.BookID, &l.ReaderID, &l.BorrowedAt, &l.DueDate, &returned, &l.IsReturned); err != nil {
		return nil, mapError(err)
	}
	if returned.Valid {
		t := returned.Time
		l.ReturnedAt = &t
	}
	return &l, nil
}

func (r *LoanRepository) query(ctx context.Context, q string, args ...any) ([]models.Loan, error) {
	rows, err := r.db.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	loans := make([]models.Loan, 0)
	for rows.Next() {
		l, err := scanLoan(rows)
		if err != nil {
			return nil, err
		}
		loans = append(loans, *l)
	}
	return loans, rows.Err()
}

// List — все выдачи.
func (r *LoanRepository) List(ctx context.Context) ([]models.Loan, error) {
	return r.query(ctx, `SELECT `+loanColumns+` FROM loans ORDER BY id`)
}

// ListActive — невозвращённые выдачи.
func (r *LoanRepository) ListActive(ctx context.Context) ([]models.Loan, error) {
	return r.query(ctx, `SELECT `+loanColumns+` FROM loans WHERE NOT is_returned ORDER BY id`)
}

// ListByReader — история выдач читателя.
func (r *LoanRepository) ListByReader(ctx context.Context, readerID int) ([]models.Loan, error) {
	return r.query(ctx, `SELECT `+loanColumns+` FROM loans WHERE reader_id = $1 ORDER BY id`, readerID)
}

// GetByID — выдача по ID.
func (r *LoanRepository) GetByID(ctx context.Context, id int) (*models.Loan, error) {
	return scanLoan(r.db.QueryRowContext(ctx, `SELECT `+loanColumns+` FROM loans WHERE id = $1`, id))
}

// GetForUpdate — выдача с блокировкой строки (защита от двойного возврата).
func (r *LoanRepository) GetForUpdate(ctx context.Context, id int) (*models.Loan, error) {
	return scanLoan(r.db.QueryRowContext(ctx, `SELECT `+loanColumns+` FROM loans WHERE id = $1 FOR UPDATE`, id))
}

// CountActiveByReader — число активных выдач читателя.
func (r *LoanRepository) CountActiveByReader(ctx context.Context, readerID int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT count(*) FROM loans WHERE reader_id = $1 AND NOT is_returned`, readerID).Scan(&n)
	return n, err
}

// CountActiveByBook — число активных выдач книги.
func (r *LoanRepository) CountActiveByBook(ctx context.Context, bookID int) (int, error) {
	var n int
	err := r.db.QueryRowContext(ctx,
		`SELECT count(*) FROM loans WHERE book_id = $1 AND NOT is_returned`, bookID).Scan(&n)
	return n, err
}

// Create — вставка выдачи.
func (r *LoanRepository) Create(ctx context.Context, l *models.Loan) error {
	err := r.db.QueryRowContext(ctx,
		`INSERT INTO loans (book_id, reader_id, borrowed_at, due_date, is_returned)
		 VALUES ($1, $2, $3, $4, FALSE) RETURNING id`,
		l.BookID, l.ReaderID, l.BorrowedAt, l.DueDate).Scan(&l.ID)
	return mapError(err)
}

// MarkReturned — отметка о возврате.
func (r *LoanRepository) MarkReturned(ctx context.Context, id int, at time.Time) error {
	res, err := r.db.ExecContext(ctx,
		`UPDATE loans SET is_returned = TRUE, returned_at = $1 WHERE id = $2`, at, id)
	return checkAffected(res, err)
}

// Stats — агрегаты для статистики, вычисляемые SQL-запросами.
func (r *LoanRepository) Stats(ctx context.Context, now time.Time) (*models.Statistics, [12]int, error) {
	var st models.Statistics
	var byMonth [12]int

	err := r.db.QueryRowContext(ctx, `
		SELECT
			(SELECT count(*)                          FROM books),
			(SELECT coalesce(sum(total_copies), 0)     FROM books),
			(SELECT coalesce(sum(available_copies), 0) FROM books),
			(SELECT count(*)                          FROM readers),
			(SELECT count(*) FROM loans WHERE NOT is_returned),
			(SELECT count(*) FROM loans WHERE NOT is_returned AND due_date < $1)`, now).
		Scan(&st.TotalBooks, &st.TotalCopies, &st.AvailableCopies, &st.TotalReaders, &st.ActiveLoans, &st.OverdueLoans)
	if err != nil {
		return nil, byMonth, err
	}

	rows, err := r.db.QueryContext(ctx, `
		SELECT b.id, b.title, b.author, count(*) AS cnt
		FROM loans l JOIN books b ON b.id = l.book_id
		GROUP BY b.id, b.title, b.author
		ORDER BY cnt DESC, b.id
		LIMIT 3`)
	if err != nil {
		return nil, byMonth, err
	}
	defer rows.Close()
	st.TopBooks = make([]models.TopBook, 0, 3)
	for rows.Next() {
		var t models.TopBook
		if err := rows.Scan(&t.BookID, &t.Title, &t.Author, &t.LoanCount); err != nil {
			return nil, byMonth, err
		}
		st.TopBooks = append(st.TopBooks, t)
	}
	if err := rows.Err(); err != nil {
		return nil, byMonth, err
	}

	mrows, err := r.db.QueryContext(ctx,
		`SELECT EXTRACT(MONTH FROM borrowed_at)::int AS m, count(*) FROM loans GROUP BY m`)
	if err != nil {
		return nil, byMonth, err
	}
	defer mrows.Close()
	for mrows.Next() {
		var m, c int
		if err := mrows.Scan(&m, &c); err != nil {
			return nil, byMonth, err
		}
		if m >= 1 && m <= 12 {
			byMonth[m-1] = c
		}
	}
	return &st, byMonth, mrows.Err()
}
