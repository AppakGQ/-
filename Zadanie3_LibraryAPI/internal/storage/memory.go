// Package storage — хранилище данных в оперативной памяти (map + slice).
package storage

import (
	"sync"

	"github.com/AppakGQ/library-management-api/internal/models"
)

// Data — все данные приложения. Доступ к ним возможен только
// внутри View/Update, которые берут sync.RWMutex.
type Data struct {
	Books   map[int]models.Book
	Readers map[int]models.Reader
	Loans   map[int]models.Loan

	// LoansByMonth — массив на 12 месяцев: индекс 0 = январь.
	LoansByMonth [12]int

	nextBookID   int
	nextReaderID int
	nextLoanID   int
}

// NextBookID выдаёт следующий идентификатор книги.
func (d *Data) NextBookID() int { d.nextBookID++; return d.nextBookID }

// NextReaderID выдаёт следующий идентификатор читателя.
func (d *Data) NextReaderID() int { d.nextReaderID++; return d.nextReaderID }

// NextLoanID выдаёт следующий идентификатор выдачи.
func (d *Data) NextLoanID() int { d.nextLoanID++; return d.nextLoanID }

// MemoryStorage — потокобезопасное in-memory хранилище.
// HTTP-сервер Go обрабатывает запросы конкурентно, поэтому все обращения
// к общим map защищены sync.RWMutex.
type MemoryStorage struct {
	mu   sync.RWMutex
	data *Data
}

// NewMemoryStorage создаёт пустое хранилище.
func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		data: &Data{
			Books:   make(map[int]models.Book),
			Readers: make(map[int]models.Reader),
			Loans:   make(map[int]models.Loan),
		},
	}
}

// View выполняет fn под блокировкой на чтение (RLock):
// несколько читателей могут работать одновременно.
func (s *MemoryStorage) View(fn func(d *Data) error) error {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return fn(s.data)
}

// Update выполняет fn под эксклюзивной блокировкой (Lock):
// проверка бизнес-правил и изменение данных происходят атомарно.
func (s *MemoryStorage) Update(fn func(d *Data) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	return fn(s.data)
}
