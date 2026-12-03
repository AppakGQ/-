package services

import (
	"sort"

	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/storage"
)

// ReaderService — бизнес-логика работы с читателями.
type ReaderService struct {
	store *storage.MemoryStorage
}

// NewReaderService создаёт сервис читателей.
func NewReaderService(store *storage.MemoryStorage) *ReaderService {
	return &ReaderService{store: store}
}

// GetAll возвращает читателей; если name не пустое — ищет по имени/фамилии.
func (s *ReaderService) GetAll(name string) []models.Reader {
	result := make([]models.Reader, 0)
	_ = s.store.View(func(d *storage.Data) error {
		for _, r := range d.Readers {
			if name == "" || containsFold(r.FirstName+" "+r.LastName, name) {
				result = append(result, r)
			}
		}
		return nil
	})
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result
}

// GetByID возвращает читателя по ID.
func (s *ReaderService) GetByID(id int) (*models.Reader, error) {
	var reader models.Reader
	err := s.store.View(func(d *storage.Data) error {
		r, ok := d.Readers[id]
		if !ok {
			return ErrReaderNotFound
		}
		reader = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &reader, nil
}

// Create регистрирует читателя с проверкой уникальности Email.
func (s *ReaderService) Create(in models.ReaderInput) (*models.Reader, error) {
	if err := ValidateReaderInput(&in); err != nil {
		return nil, err
	}
	var reader models.Reader
	err := s.store.Update(func(d *storage.Data) error {
		if emailTaken(d, in.Email, 0) {
			return ErrEmailExists
		}
		reader = models.Reader{ID: d.NextReaderID(), IsActive: true} // по умолчанию активен
		applyReaderInput(&reader, in)
		d.Readers[reader.ID] = reader
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &reader, nil
}

// Update изменяет данные читателя.
func (s *ReaderService) Update(id int, in models.ReaderInput) (*models.Reader, error) {
	if err := ValidateReaderInput(&in); err != nil {
		return nil, err
	}
	var reader models.Reader
	err := s.store.Update(func(d *storage.Data) error {
		r, ok := d.Readers[id]
		if !ok {
			return ErrReaderNotFound
		}
		if emailTaken(d, in.Email, id) {
			return ErrEmailExists
		}
		applyReaderInput(&r, in)
		d.Readers[id] = r
		reader = r
		return nil
	})
	if err != nil {
		return nil, err
	}
	return &reader, nil
}

// Delete удаляет читателя без активных выдач.
func (s *ReaderService) Delete(id int) error {
	return s.store.Update(func(d *storage.Data) error {
		if _, ok := d.Readers[id]; !ok {
			return ErrReaderNotFound
		}
		if countActiveLoans(d, id) > 0 {
			return ErrReaderHasLoans
		}
		delete(d.Readers, id)
		return nil
	})
}

// Loans возвращает историю выдач читателя.
func (s *ReaderService) Loans(id int) ([]models.Loan, error) {
	result := make([]models.Loan, 0)
	err := s.store.View(func(d *storage.Data) error {
		if _, ok := d.Readers[id]; !ok {
			return ErrReaderNotFound
		}
		for _, l := range d.Loans {
			if l.ReaderID == id {
				result = append(result, l)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sortLoans(result)
	return result, nil
}

// ---------- вспомогательные функции ----------

// emailTaken проверяет уникальность Email (exceptID — ID самого читателя при обновлении).
func emailTaken(d *storage.Data, email string, exceptID int) bool {
	for id, r := range d.Readers {
		if id != exceptID && r.Email == email {
			return true
		}
	}
	return false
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
