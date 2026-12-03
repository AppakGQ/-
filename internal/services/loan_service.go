package services

import (
	"sort"
	"time"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/storage"
)

// monthNames — массив названий месяцев.
var monthNames = [12]string{"Январь", "Февраль", "Март", "Апрель", "Май", "Июнь",
	"Июль", "Август", "Сентябрь", "Октябрь", "Ноябрь", "Декабрь"}

// LoanService — выдача/возврат книг и статистика.
type LoanService struct {
	store *storage.MemoryStorage
	now   func() time.Time // подменяется в тестах
}

// NewLoanService создаёт сервис выдач.
func NewLoanService(store *storage.MemoryStorage) *LoanService {
	return &LoanService{store: store, now: time.Now}
}

// SetClock подменяет источник времени (для тестов и демонстрации просрочки).
func (s *LoanService) SetClock(now func() time.Time) { s.now = now }

// GetAll возвращает все выдачи.
func (s *LoanService) GetAll() []models.Loan {
	return s.collect(func(models.Loan) bool { return true })
}

// GetActive возвращает невозвращённые выдачи.
func (s *LoanService) GetActive() []models.Loan {
	return s.collect(func(l models.Loan) bool { return !l.IsReturned })
}

// GetByID возвращает выдачу по ID.
func (s *LoanService) GetByID(id int) (*models.Loan, error) {
	var loan models.Loan
	err := s.store.View(func(d *storage.Data) error {
		l, ok := d.Loans[id]
		if !ok {
			return ErrLoanNotFound
		}
		loan = l
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &loan, nil
}

// Create выдаёт книгу читателю. Все проверки и изменения выполняются
// под одной эксклюзивной блокировкой — атомарно.
func (s *LoanService) Create(in models.LoanInput) (*models.Loan, error) {
	if err := ValidateLoanInput(&in); err != nil {
		return nil, err
	}
	var loan models.Loan
	err := s.store.Update(func(d *storage.Data) error {
		book, ok := d.Books[in.BookID]
		if !ok {
			return ErrBookNotFound
		}
		reader, ok := d.Readers[in.ReaderID]
		if !ok {
			return ErrReaderNotFound
		}
		if !reader.IsActive {
			return ErrReaderInactive
		}
		if countActiveLoans(d, reader.ID) >= MaxActiveLoans {
			return ErrLoanLimitExceeded
		}
		if err := borrowCopy(&book); err != nil {
			return err
		}
		now := s.now()
		loan = models.Loan{
			ID:         d.NextLoanID(),
			BookID:     book.ID,
			ReaderID:   reader.ID,
			BorrowedAt: now,
			DueDate:    now.AddDate(0, 0, in.Days),
		}
		d.Books[book.ID] = book
		d.Loans[loan.ID] = loan
		d.LoansByMonth[now.Month()-1]++
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &loan, nil
}

// Return оформляет возврат книги.
func (s *LoanService) Return(id int) (*models.Loan, error) {
	var loan models.Loan
	err := s.store.Update(func(d *storage.Data) error {
		l, ok := d.Loans[id]
		if !ok {
			return ErrLoanNotFound
		}
		if l.IsReturned {
			return ErrAlreadyReturned
		}
		markReturned(&l, s.now())
		if book, ok := d.Books[l.BookID]; ok {
			returnCopy(&book)
			d.Books[book.ID] = book
		}
		d.Loans[id] = l
		loan = l
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &loan, nil
}

// Statistics вычисляет статистику по текущим данным.
func (s *LoanService) Statistics() models.Statistics {
	var st models.Statistics
	now := s.now()
	_ = s.store.View(func(d *storage.Data) error {
		st.TotalBooks = len(d.Books)
		for _, b := range d.Books {
			st.TotalCopies += b.TotalCopies
			st.AvailableCopies += b.AvailableCopies
		}
		st.AvailabilityPercent = AvailabilityPercent(st.AvailableCopies, st.TotalCopies)
		st.TotalReaders = len(d.Readers)
		for _, l := range d.Loans {
			if !l.IsReturned {
				st.ActiveLoans++
			}
			if IsOverdue(l, now) {
				st.OverdueLoans++
			}
		}
		st.TopBooks = topBooks(d, 3)
		st.LoansByMonth = monthStats(d.LoansByMonth)
		return nil
	})
	return st
}

// ---------- вспомогательные функции ----------

func (s *LoanService) collect(keep func(models.Loan) bool) []models.Loan {
	result := make([]models.Loan, 0)
	_ = s.store.View(func(d *storage.Data) error {
		for _, l := range d.Loans {
			if keep(l) {
				result = append(result, l)
			}
		}
		return nil
	})
	sortLoans(result)
	return result
}

// countActiveLoans — количество активных выдач читателя.
func countActiveLoans(d *storage.Data, readerID int) int {
	count := 0
	for _, l := range d.Loans {
		if l.ReaderID == readerID && !l.IsReturned {
			count++
		}
	}
	return count
}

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

// topBooks — n самых часто выдаваемых книг.
func topBooks(d *storage.Data, n int) []models.TopBook {
	counts := make(map[int]int)
	for _, l := range d.Loans {
		counts[l.BookID]++
	}
	top := make([]models.TopBook, 0, len(counts))
	for bookID, c := range counts {
		t := models.TopBook{BookID: bookID, LoanCount: c}
		if b, ok := d.Books[bookID]; ok {
			t.Title, t.Author = b.Title, b.Author
		}
		top = append(top, t)
	}
	sort.Slice(top, func(i, j int) bool {
		if top[i].LoanCount != top[j].LoanCount {
			return top[i].LoanCount > top[j].LoanCount
		}
		return top[i].BookID < top[j].BookID
	})
	if len(top) > n {
		top = top[:n]
	}
	return top
}

// monthStats превращает массив [12]int в срез с названиями месяцев.
func monthStats(byMonth [12]int) []models.MonthCount {
	result := make([]models.MonthCount, 0, 12)
	for i := 0; i < len(byMonth); i++ {
		result = append(result, models.MonthCount{Month: i + 1, Name: monthNames[i], Count: byMonth[i]})
	}
	return result
}

// sortLoans сортирует выдачи по ID.
func sortLoans(loans []models.Loan) {
	sort.Slice(loans, func(i, j int) bool { return loans[i].ID < loans[j].ID })
}
