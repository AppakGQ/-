package services

import (
	"strings"
	"time"

	"github.com/AppakGQ/library-management-api/internal/models"
)

// Ограничения предметной области.
const (
	MaxActiveLoans  = 5   // максимум активных выдач на одного читателя
	DefaultLoanDays = 14  // срок выдачи по умолчанию
	MaxLoanDays     = 90  // максимальный срок выдачи
	MinReaderAge    = 6   // минимальный возраст читателя
	MaxReaderAge    = 120 // максимальный возраст читателя
	MinBookYear     = 1450
)

// normalizeBookInput убирает лишние пробелы (изменяет структуру через указатель).
func normalizeBookInput(in *models.BookInput) {
	in.Title = strings.TrimSpace(in.Title)
	in.Author = strings.TrimSpace(in.Author)
	in.Genre = strings.TrimSpace(in.Genre)
}

// ValidateBookInput проверяет обязательные поля книги.
func ValidateBookInput(in *models.BookInput) error {
	normalizeBookInput(in)
	switch {
	case in.Title == "":
		return BadRequest("VALIDATION_ERROR", "Поле title обязательно")
	case in.Author == "":
		return BadRequest("VALIDATION_ERROR", "Поле author обязательно")
	case in.Genre == "":
		return BadRequest("VALIDATION_ERROR", "Поле genre обязательно")
	case in.Year < MinBookYear || in.Year > time.Now().Year():
		return BadRequest("VALIDATION_ERROR", "Некорректный год издания")
	case in.TotalCopies < 1:
		return BadRequest("VALIDATION_ERROR", "totalCopies должно быть не меньше 1")
	}
	return nil
}

// ValidateReaderInput проверяет обязательные поля читателя.
func ValidateReaderInput(in *models.ReaderInput) error {
	in.FirstName = strings.TrimSpace(in.FirstName)
	in.LastName = strings.TrimSpace(in.LastName)
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	if in.FirstName == "" || in.LastName == "" {
		return BadRequest("VALIDATION_ERROR", "Поля firstName и lastName обязательны")
	}
	if !IsValidEmail(in.Email) {
		return BadRequest("VALIDATION_ERROR", "Некорректный Email")
	}
	if in.Age < MinReaderAge || in.Age > MaxReaderAge {
		return BadRequest("VALIDATION_ERROR", "Возраст должен быть от 6 до 120")
	}
	return nil
}

// IsValidEmail — простая проверка формата Email: local@domain.tld.
func IsValidEmail(email string) bool {
	at := strings.Index(email, "@")
	if at < 1 || at != strings.LastIndex(email, "@") || strings.Contains(email, " ") {
		return false
	}
	domain := email[at+1:]
	dot := strings.LastIndex(domain, ".")
	return dot > 0 && dot < len(domain)-1
}

// ValidateLoanInput проверяет запрос на выдачу и подставляет срок по умолчанию.
func ValidateLoanInput(in *models.LoanInput) error {
	if in.BookID <= 0 || in.ReaderID <= 0 {
		return BadRequest("VALIDATION_ERROR", "Поля bookId и readerId обязательны")
	}
	if in.Days == 0 {
		in.Days = DefaultLoanDays
	}
	if in.Days < 1 || in.Days > MaxLoanDays {
		return BadRequest("VALIDATION_ERROR", "days должно быть от 1 до 90")
	}
	return nil
}
