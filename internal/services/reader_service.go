package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/repository"
)

// ReaderService — бизнес-логика работы с читателями.
type ReaderService struct {
	readers *repository.ReaderRepository
	loans   *repository.LoanRepository
	tx      *repository.TxManager
}

// NewReaderService создаёт сервис читателей.
func NewReaderService(readers *repository.ReaderRepository, loans *repository.LoanRepository, tx *repository.TxManager) *ReaderService {
	return &ReaderService{readers: readers, loans: loans, tx: tx}
}

// GetAll возвращает читателей; если name не пустое — ищет по имени/фамилии.
func (s *ReaderService) GetAll(ctx context.Context, name string) ([]models.Reader, error) {
	return s.readers.List(ctx, name)
}

// GetByID возвращает читателя по ID.
func (s *ReaderService) GetByID(ctx context.Context, id int) (*models.Reader, error) {
	r, err := s.readers.GetByID(ctx, id)
	return r, orNotFound(err, ErrReaderNotFound)
}

// Create регистрирует читателя с проверкой уникальности Email
// (проверка в сервисе + ограничение UNIQUE в БД на случай гонки).
func (s *ReaderService) Create(ctx context.Context, in models.ReaderInput) (*models.Reader, error) {
	if err := ValidateReaderInput(&in); err != nil {
		return nil, err
	}
	taken, err := s.readers.EmailTaken(ctx, in.Email, 0)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, ErrEmailExists
	}
	r := &models.Reader{IsActive: true} // по умолчанию активен
	applyReaderInput(r, in)
	if err := s.readers.Create(ctx, r); err != nil {
		return nil, mapReaderDuplicate(err)
	}
	return r, nil
}

// Update изменяет данные читателя.
func (s *ReaderService) Update(ctx context.Context, id int, in models.ReaderInput) (*models.Reader, error) {
	if err := ValidateReaderInput(&in); err != nil {
		return nil, err
	}
	r, err := s.readers.GetByID(ctx, id)
	if err != nil {
		return nil, orNotFound(err, ErrReaderNotFound)
	}
	taken, err := s.readers.EmailTaken(ctx, in.Email, id)
	if err != nil {
		return nil, err
	}
	if taken {
		return nil, ErrEmailExists
	}
	applyReaderInput(r, in)
	if err := s.readers.Update(ctx, r); err != nil {
		return nil, orNotFound(mapReaderDuplicate(err), ErrReaderNotFound)
	}
	return r, nil
}

// Delete удаляет читателя без активных выдач (в транзакции с блокировкой строки).
func (s *ReaderService) Delete(ctx context.Context, id int) error {
	return s.tx.WithTx(ctx, func(tx *sql.Tx) error {
		readers := s.readers.WithTx(tx)
		if _, err := readers.GetForUpdate(ctx, id); err != nil {
			return orNotFound(err, ErrReaderNotFound)
		}
		active, err := s.loans.WithTx(tx).CountActiveByReader(ctx, id)
		if err != nil {
			return err
		}
		if active > 0 {
			return ErrReaderHasLoans
		}
		return readers.Delete(ctx, id)
	})
}

// Loans возвращает историю выдач читателя.
func (s *ReaderService) Loans(ctx context.Context, id int) ([]models.Loan, error) {
	if _, err := s.readers.GetByID(ctx, id); err != nil {
		return nil, orNotFound(err, ErrReaderNotFound)
	}
	return s.loans.ListByReader(ctx, id)
}

// applyReaderInput копирует данные запроса в читателя через указатель.
func applyReaderInput(r *models.Reader, in models.ReaderInput) {
	r.FirstName = in.FirstName
	r.LastName = in.LastName
	r.Email = in.Email
	r.Age = in.Age
	if in.IsActive != nil { // nil — поле не передано, статус не меняем
		r.IsActive = *in.IsActive
	}
}

// mapReaderDuplicate: нарушение UNIQUE(email) в БД → 409 EMAIL_ALREADY_EXISTS.
func mapReaderDuplicate(err error) error {
	if errors.Is(err, repository.ErrDuplicate) {
		return ErrEmailExists
	}
	return err
}
