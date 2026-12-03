package services

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/storage"
)

func setup(t *testing.T) (*BookService, *ReaderService, *LoanService) {
	t.Helper()
	st := storage.NewMemoryStorage()
	return NewBookService(st), NewReaderService(st), NewLoanService(st)
}

func mustBook(t *testing.T, s *BookService, copies int) *models.Book {
	t.Helper()
	b, err := s.Create(models.BookInput{Title: "Go", Author: "Pike", Year: 2015, Genre: "IT", TotalCopies: copies})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func mustReader(t *testing.T, s *ReaderService, email string) *models.Reader {
	t.Helper()
	r, err := s.Create(models.ReaderInput{FirstName: "A", LastName: "B", Email: email, Age: 20})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

func TestBorrowAndReturnChangesAvailableCopies(t *testing.T) {
	books, readers, loans := setup(t)
	b := mustBook(t, books, 1)
	r := mustReader(t, readers, "a@b.kz")

	loan, err := loans.Create(models.LoanInput{BookID: b.ID, ReaderID: r.ID})
	if err != nil {
		t.Fatalf("выдача: %v", err)
	}
	if got, _ := books.GetByID(b.ID); got.AvailableCopies != 0 {
		t.Fatalf("ожидалось 0 доступных, получено %d", got.AvailableCopies)
	}
	if _, err := loans.Create(models.LoanInput{BookID: b.ID, ReaderID: r.ID}); !errors.Is(err, ErrBookNotAvailable) {
		t.Fatalf("ожидалась BOOK_NOT_AVAILABLE, получено %v", err)
	}
	if _, err := loans.Return(loan.ID); err != nil {
		t.Fatalf("возврат: %v", err)
	}
	if _, err := loans.Return(loan.ID); !errors.Is(err, ErrAlreadyReturned) {
		t.Fatalf("ожидалась LOAN_ALREADY_RETURNED, получено %v", err)
	}
	if got, _ := books.GetByID(b.ID); got.AvailableCopies != 1 {
		t.Fatalf("ожидался 1 доступный, получено %d", got.AvailableCopies)
	}
}

func TestMaxFiveActiveLoans(t *testing.T) {
	books, readers, loans := setup(t)
	b := mustBook(t, books, 10)
	r := mustReader(t, readers, "limit@b.kz")
	for i := 0; i < MaxActiveLoans; i++ {
		if _, err := loans.Create(models.LoanInput{BookID: b.ID, ReaderID: r.ID}); err != nil {
			t.Fatalf("выдача %d: %v", i+1, err)
		}
	}
	if _, err := loans.Create(models.LoanInput{BookID: b.ID, ReaderID: r.ID}); !errors.Is(err, ErrLoanLimitExceeded) {
		t.Fatalf("ожидалась LOAN_LIMIT_EXCEEDED, получено %v", err)
	}
}

func TestInactiveReaderAndDeleteRules(t *testing.T) {
	books, readers, loans := setup(t)
	b := mustBook(t, books, 2)
	off := false
	r, _ := readers.Create(models.ReaderInput{FirstName: "X", LastName: "Y", Email: "off@b.kz", Age: 30, IsActive: &off})
	if _, err := loans.Create(models.LoanInput{BookID: b.ID, ReaderID: r.ID}); !errors.Is(err, ErrReaderInactive) {
		t.Fatalf("ожидалась READER_INACTIVE, получено %v", err)
	}
	active := mustReader(t, readers, "on@b.kz")
	if _, err := loans.Create(models.LoanInput{BookID: b.ID, ReaderID: active.ID}); err != nil {
		t.Fatal(err)
	}
	if err := books.Delete(b.ID); !errors.Is(err, ErrBookHasActiveLoans) {
		t.Fatalf("ожидалась BOOK_HAS_ACTIVE_LOANS, получено %v", err)
	}
	if err := readers.Delete(active.ID); !errors.Is(err, ErrReaderHasLoans) {
		t.Fatalf("ожидалась READER_HAS_ACTIVE_LOANS, получено %v", err)
	}
}

func TestDuplicateEmail(t *testing.T) {
	_, readers, _ := setup(t)
	mustReader(t, readers, "dup@b.kz")
	_, err := readers.Create(models.ReaderInput{FirstName: "C", LastName: "D", Email: "DUP@b.kz", Age: 25})
	if !errors.Is(err, ErrEmailExists) {
		t.Fatalf("ожидалась EMAIL_ALREADY_EXISTS, получено %v", err)
	}
}

func TestConcurrentBorrowLastCopy(t *testing.T) {
	books, readers, loans := setup(t)
	b := mustBook(t, books, 1)
	var ids []int
	for i := 0; i < 20; i++ {
		ids = append(ids, mustReader(t, readers, "r"+string(rune('a'+i))+"@b.kz").ID)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	success := 0
	for _, id := range ids {
		wg.Add(1)
		go func(readerID int) {
			defer wg.Done()
			if _, err := loans.Create(models.LoanInput{BookID: b.ID, ReaderID: readerID}); err == nil {
				mu.Lock()
				success++
				mu.Unlock()
			}
		}(id)
	}
	wg.Wait()
	if success != 1 {
		t.Fatalf("ожидалась ровно 1 успешная выдача, получено %d", success)
	}
}

func TestStatistics(t *testing.T) {
	books, readers, loans := setup(t)
	b1 := mustBook(t, books, 2)
	b2 := mustBook(t, books, 2)
	r := mustReader(t, readers, "s@b.kz")
	march := time.Date(2026, time.March, 10, 12, 0, 0, 0, time.UTC)
	loans.SetClock(func() time.Time { return march })
	l1, _ := loans.Create(models.LoanInput{BookID: b1.ID, ReaderID: r.ID, Days: 7})
	_, _ = loans.Create(models.LoanInput{BookID: b1.ID, ReaderID: r.ID, Days: 7})
	_, _ = loans.Create(models.LoanInput{BookID: b2.ID, ReaderID: r.ID, Days: 30})
	_, _ = loans.Return(l1.ID)

	loans.SetClock(func() time.Time { return march.AddDate(0, 0, 10) }) // через 10 дней
	st := loans.Statistics()
	if st.TotalBooks != 2 || st.TotalCopies != 4 || st.AvailableCopies != 2 {
		t.Fatalf("неверные счётчики: %+v", st)
	}
	if st.ActiveLoans != 2 || st.OverdueLoans != 1 {
		t.Fatalf("active=%d overdue=%d", st.ActiveLoans, st.OverdueLoans)
	}
	if st.AvailabilityPercent != 50 {
		t.Fatalf("percent=%v", st.AvailabilityPercent)
	}
	if st.TopBooks[0].BookID != b1.ID || st.TopBooks[0].LoanCount != 2 {
		t.Fatalf("top=%+v", st.TopBooks)
	}
	if st.LoansByMonth[2].Count != 3 {
		t.Fatalf("март=%d", st.LoansByMonth[2].Count)
	}
}

func TestValidation(t *testing.T) {
	cases := []struct {
		email string
		ok    bool
	}{{"a@b.kz", true}, {"bad", false}, {"a@b", false}, {"@b.kz", false}, {"a@@b.kz", false}}
	for _, c := range cases {
		if IsValidEmail(c.email) != c.ok {
			t.Errorf("IsValidEmail(%q) != %v", c.email, c.ok)
		}
	}
	in := models.BookInput{Title: "  ", Author: "A", Genre: "G", Year: 2000, TotalCopies: 1}
	if err := ValidateBookInput(&in); err == nil {
		t.Error("пустой title должен вызывать ошибку")
	}
}
