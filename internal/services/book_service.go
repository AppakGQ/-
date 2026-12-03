package services

import (
	"sort"
	"strings"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/storage"
)

// BookService — бизнес-логика работы с книгами.
type BookService struct {
	store *storage.MemoryStorage
}

// NewBookService создаёт сервис книг.
func NewBookService(store *storage.MemoryStorage) *BookService {
	return &BookService{store: store}
}

// GetAll возвращает все книги, отсортированные по ID (map → slice).
func (s *BookService) GetAll() []models.Book {
	var result []models.Book
	_ = s.store.View(func(d *storage.Data) error {
		result = mapToSortedBooks(d.Books)
		return nil
	})
	return result
}

// GetByID возвращает книгу по идентификатору: (*Book, error).
func (s *BookService) GetByID(id int) (*models.Book, error) {
	var book models.Book
	err := s.store.View(func(d *storage.Data) error {
		b, ok := d.Books[id]
		if !ok {
			return ErrBookNotFound
		}
		book = b
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &book, nil
}

// Create добавляет новую книгу. Все экземпляры изначально доступны.
func (s *BookService) Create(in models.BookInput) (*models.Book, error) {
	if err := ValidateBookInput(&in); err != nil {
		return nil, err
	}
	var book models.Book
	err := s.store.Update(func(d *storage.Data) error {
		book = models.Book{
			ID:              d.NextBookID(),
			Title:           in.Title,
			Author:          in.Author,
			Year:            in.Year,
			Genre:           in.Genre,
			TotalCopies:     in.TotalCopies,
			AvailableCopies: in.TotalCopies,
		}
		d.Books[book.ID] = book
		return nil
	})
	return &book, err
}

// Update изменяет книгу. Количество выданных экземпляров сохраняется.
func (s *BookService) Update(id int, in models.BookInput) (*models.Book, error) {
	if err := ValidateBookInput(&in); err != nil {
		return nil, err
	}
	var book models.Book
	err := s.store.Update(func(d *storage.Data) error {
		b, ok := d.Books[id]
		if !ok {
			return ErrBookNotFound
		}
		if err := applyTotalCopies(&b, in.TotalCopies); err != nil {
			return err
		}
		b.Title, b.Author, b.Year, b.Genre = in.Title, in.Author, in.Year, in.Genre
		d.Books[id] = b
		book = b
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &book, nil
}

// Delete удаляет книгу, если по ней нет активных выдач.
func (s *BookService) Delete(id int) error {
	return s.store.Update(func(d *storage.Data) error {
		if _, ok := d.Books[id]; !ok {
			return ErrBookNotFound
		}
		if hasActiveLoansForBook(d, id) {
			return ErrBookHasActiveLoans
		}
		delete(d.Books, id)
		return nil
	})
}

// Search фильтрует книги по названию, автору, жанру и году.
func (s *BookService) Search(f models.BookFilter) []models.Book {
	result := make([]models.Book, 0)
	_ = s.store.View(func(d *storage.Data) error {
		for _, b := range mapToSortedBooks(d.Books) {
			if matchesFilter(b, f) {
				result = append(result, b)
			}
		}
		return nil
	})
	return result
}

// ---------- вспомогательные функции ----------

// mapToSortedBooks превращает map[int]Book в отсортированный срез []Book.
func mapToSortedBooks(m map[int]models.Book) []models.Book {
	books := make([]models.Book, 0, len(m))
	for _, b := range m {
		books = append(books, b)
	}
	sort.Slice(books, func(i, j int) bool { return books[i].ID < books[j].ID })
	return books
}

// matchesFilter проверяет, подходит ли книга под все заданные условия.
func matchesFilter(b models.Book, f models.BookFilter) bool {
	if f.Title != "" && !containsFold(b.Title, f.Title) {
		return false
	}
	if f.Author != "" && !containsFold(b.Author, f.Author) {
		return false
	}
	if f.Genre != "" && !strings.EqualFold(b.Genre, f.Genre) {
		return false
	}
	if f.Year != 0 && b.Year != f.Year {
		return false
	}
	return true
}

// containsFold — регистронезависимый поиск подстроки.
func containsFold(s, substr string) bool {
	return strings.Contains(strings.ToLower(s), strings.ToLower(substr))
}

// applyTotalCopies меняет общее количество экземпляров через указатель *Book,
// пересчитывая доступные: выдано = Total - Available.
func applyTotalCopies(b *models.Book, newTotal int) error {
	issued := b.TotalCopies - b.AvailableCopies
	if newTotal < issued {
		return ErrCopiesBelowIssued
	}
	b.TotalCopies = newTotal
	b.AvailableCopies = newTotal - issued
	return nil
}

// hasActiveLoansForBook — есть ли невозвращённые выдачи книги.
func hasActiveLoansForBook(d *storage.Data, bookID int) bool {
	for _, l := range d.Loans {
		if l.BookID == bookID && !l.IsReturned {
			return true
		}
	}
	return false
}
