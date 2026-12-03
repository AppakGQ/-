package services

import (
	"context"
	"database/sql"
	"time"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/repository"
)

// monthNames — массив названий месяцев.
var monthNames = [12]string{"Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
	"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"}

// LoanService — выдача/возврат книг (транзакции) и статистика.
type LoanService struct {
	books   *repository.BookRepository
	readers *repository.ReaderRepository
	loans   *repository.LoanRepository
	tx      *repository.TxManager
	now     func() time.Time // подменяется в тестах
}

// NewLoanService создаёт сервис выдач.
func NewLoanService(books *repository.BookRepository, readers *repository.ReaderRepository,
	loans *repository.LoanRepository, tx *repository.TxManager) *LoanService {
	return &LoanService{books: books, readers: readers, loans: loans, tx: tx, now: time.Now}
}

// SetClock подменяет источник времени (для тестов).
func (s *LoanService) SetClock(now func() time.Time) { s.now = now }

// GetAll возвращает все выдачи.
func (s *LoanService) GetAll(ctx context.Context) ([]models.Loan, error) { return s.loans.List(ctx) }

// GetActive возвращает невозвращённые выдачи.
func (s *LoanService) GetActive(ctx context.Context) ([]models.Loan, error) {
	return s.loans.ListActive(ctx)
}

// GetByID возвращает выдачу по ID.
func (s *LoanService) GetByID(ctx context.Context, id int) (*models.Loan, error) {
	l, err := s.loans.GetByID(ctx, id)
	return l, orNotFound(err, ErrLoanNotFound)
}

// Create выдаёт книгу в ОДНОЙ транзакции:
//  1. SELECT … FOR UPDATE книги — параллельные выдачи этой книги ждут;
//  2. SELECT … FOR UPDATE читателя — сериализует проверку лимита выдач;
//  3. проверки: активность читателя, лимит 5 выдач, AvailableCopies > 0;
//  4. UPDATE books (available_copies - 1) и INSERT INTO loans.
//
// Любая ошибка → ROLLBACK (TxManager.WithTx), данные не меняются.
func (s *LoanService) Create(ctx context.Context, in models.LoanInput) (*models.Loan, error) {
	if err := ValidateLoanInput(&in); err != nil {
		return nil, err
	}
	var loan *models.Loan
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		books, readers, loans := s.books.WithTx(tx), s.readers.WithTx(tx), s.loans.WithTx(tx)

		book, err := books.GetForUpdate(ctx, in.BookID)
		if err != nil {
			return orNotFound(err, ErrBookNotFound)
		}
		reader, err := readers.GetForUpdate(ctx, in.ReaderID)
		if err != nil {
			return orNotFound(err, ErrReaderNotFound)
		}
		if !reader.IsActive {
			return ErrReaderInactive
		}
		active, err := loans.CountActiveByReader(ctx, reader.ID)
		if err != nil {
			return err
		}
		if active >= MaxActiveLoans {
			return ErrLoanLimitExceeded
		}
		if err := borrowCopy(book); err != nil {
			return err
		}
		if err := books.SetAvailable(ctx, book.ID, book.AvailableCopies); err != nil {
			return err
		}
		now := s.now().UTC().Truncate(time.Microsecond)
		loan = &models.Loan{BookID: book.ID, ReaderID: reader.ID, BorrowedAt: now, DueDate: now.AddDate(0, 0, in.Days)}
		return loans.Create(ctx, loan)
	})
	if err != nil {
		return nil, err
	}
	return loan, nil
}

// Return оформляет возврат книги в транзакции.
func (s *LoanService) Return(ctx context.Context, id int) (*models.Loan, error) {
	var loan *models.Loan
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		books, loans := s.books.WithTx(tx), s.loans.WithTx(tx)
		l, err := loans.GetForUpdate(ctx, id)
		if err != nil {
			return orNotFound(err, ErrLoanNotFound)
		}
		if l.IsReturned {
			return ErrAlreadyReturned
		}
		markReturned(l, s.now().UTC().Truncate(time.Microsecond))
		if err := loans.MarkReturned(ctx, l.ID, *l.ReturnedAt); err != nil {
			return err
		}
		book, err := books.GetForUpdate(ctx, l.BookID)
		if err != nil {
			return orNotFound(err, ErrBookNotFound)
		}
		returnCopy(book)
		loan = l
		return books.SetAvailable(ctx, book.ID, book.AvailableCopies)
	})
	if err != nil {
		return nil, err
	}
	return loan, nil
}

// Statistics — статистика по данным PostgreSQL.
func (s *LoanService) Statistics(ctx context.Context) (*models.Statistics, error) {
	st, byMonth, err := s.loans.Stats(ctx, s.now())
	if err != nil {
		return nil, err
	}
	st.AvailabilityPercent = AvailabilityPercent(st.AvailableCopies, st.TotalCopies)
	st.LoansByMonth = monthStats(byMonth)
	return st, nil
}

// ---------- вспомогательные функции ----------

// borrowCopy уменьшает количество доступных экземпляров через указатель.
func borrowCopy(b *models.Book) error {
	if b.AvailableCopies == 0 {
		return ErrBookNotAvailable
	}
	b.AvailableCopies--
	return nil
}

// returnCopy увеличивает количество доступных экземпляров.
func returnCopy(b *models.Book) {
	if b.AvailableCopies < b.TotalCopies {
		b.AvailableCopies++
	}
}

// markReturned отмечает выдачу как возвращённую.
func markReturned(l *models.Loan, at time.Time) {
	l.IsReturned = true
	l.ReturnedAt = &at
}

// IsOverdue — выдача просрочена, если книга не возвращена и срок прошёл.
func IsOverdue(l models.Loan, now time.Time) bool {
	return !l.IsReturned && now.After(l.DueDate)
}

// AvailabilityPercent — процент доступных экземпляров (float64, 2 знака).
func AvailabilityPercent(available, total int) float64 {
	if total == 0 {
		return 0
	}
	p := float64(available) / float64(total) * 100
	return float64(int(p*100+0.5)) / 100
}

// monthStats превращает массив [12]int в срез с названиями месяцев.
func monthStats(byMonth [12]int) []models.MonthCount {
	result := make([]models.MonthCount, 0, 12)
	for i := 0; i < len(byMonth); i++ {
		result = append(result, models.MonthCount{Month: i + 1, Name: monthNames[i], Count: byMonth[i]})
	}
	return result
}
