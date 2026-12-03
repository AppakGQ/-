package services

import (
	"context"
	"database/sql"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/repository"
)

// BookService — бизнес-логика работы с книгами (данные — через repository).
type BookService struct {
	books *repository.BookRepository
	loans *repository.LoanRepository
	tx    *repository.TxManager
}

// NewBookService создаёт сервис книг.
func NewBookService(books *repository.BookRepository, loans *repository.LoanRepository, tx *repository.TxManager) *BookService {
	return &BookService{books: books, loans: loans, tx: tx}
}

// GetAll возвращает все книги.
func (s *BookService) GetAll(ctx context.Context) ([]models.Book, error) {
	return s.books.List(ctx)
}

// GetByID возвращает книгу по идентификатору: (*Book, error).
func (s *BookService) GetByID(ctx context.Context, id int) (*models.Book, error) {
	b, err := s.books.GetByID(ctx, id)
	return b, orNotFound(err, ErrBookNotFound)
}

// Create добавляет новую книгу. Все экземпляры изначально доступны.
func (s *BookService) Create(ctx context.Context, in models.BookInput) (*models.Book, error) {
	if err := ValidateBookInput(&in); err != nil {
		return nil, err
	}
	b := &models.Book{
		Title: in.Title, Author: in.Author, Year: in.Year, Genre: in.Genre,
		TotalCopies: in.TotalCopies, AvailableCopies: in.TotalCopies,
	}
	if err := s.books.Create(ctx, b); err != nil {
		return nil, err
	}
	return b, nil
}

// Update изменяет книгу в транзакции; число выданных экземпляров сохраняется.
func (s *BookService) Update(ctx context.Context, id int, in models.BookInput) (*models.Book, error) {
	if err := ValidateBookInput(&in); err != nil {
		return nil, err
	}
	var book *models.Book
	err := s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		books := s.books.WithTx(tx)
		b, err := books.GetForUpdate(ctx, id)
		if err != nil {
			return orNotFound(err, ErrBookNotFound)
		}
		if err := applyTotalCopies(b, in.TotalCopies); err != nil {
			return err
		}
		b.Title, b.Author, b.Year, b.Genre = in.Title, in.Author, in.Year, in.Genre
		book = b
		return books.Update(ctx, b)
	})
	if err != nil {
		return nil, err
	}
	return book, nil
}

// Delete удаляет книгу, если по ней нет активных выдач (проверка и удаление — в одной транзакции).
func (s *BookService) Delete(ctx context.Context, id int) error {
	return s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		books := s.books.WithTx(tx)
		if _, err := books.GetForUpdate(ctx, id); err != nil {
			return orNotFound(err, ErrBookNotFound)
		}
		active, err := s.loans.WithTx(tx).CountActiveByBook(ctx, id)
		if err != nil {
			return err
		}
		if active > 0 {
			return ErrBookHasActiveLoans
		}
		return books.Delete(ctx, id)
	})
}

// Search фильтрует книги по названию, автору, жанру и году.
func (s *BookService) Search(ctx context.Context, f models.BookFilter) ([]models.Book, error) {
	return s.books.Search(ctx, f)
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
