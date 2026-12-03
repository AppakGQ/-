package services

import (
	"errors"
	"net/http"

	"github.com/AppakGQ/library-management-api/internal/repository"
)

// AppError — ошибка бизнес-логики с HTTP-статусом и кодом ошибки.
type AppError struct {
	Status  int
	Code    string
	Message string
}

func (e *AppError) Error() string { return e.Code + ": " + e.Message }

func newError(status int, code, msg string) *AppError {
	return &AppError{Status: status, Code: code, Message: msg}
}

// BadRequest — ошибка валидации (400).
func BadRequest(code, msg string) *AppError { return newError(http.StatusBadRequest, code, msg) }

// Предопределённые ошибки.
var (
	ErrBookNotFound       = newError(http.StatusNotFound, "BOOK_NOT_FOUND", "Книга не найдена")
	ErrReaderNotFound     = newError(http.StatusNotFound, "READER_NOT_FOUND", "Читатель не найден")
	ErrLoanNotFound       = newError(http.StatusNotFound, "LOAN_NOT_FOUND", "Выдача не найдена")
	ErrBookNotAvailable   = newError(http.StatusConflict, "BOOK_NOT_AVAILABLE", "Нет доступных экземпляров книги")
	ErrReaderInactive     = newError(http.StatusConflict, "READER_INACTIVE", "Читатель неактивен")
	ErrLoanLimitExceeded  = newError(http.StatusConflict, "LOAN_LIMIT_EXCEEDED", "У читателя уже 5 активных выдач")
	ErrAlreadyReturned    = newError(http.StatusConflict, "LOAN_ALREADY_RETURNED", "Книга уже возвращена")
	ErrEmailExists        = newError(http.StatusConflict, "EMAIL_ALREADY_EXISTS", "Читатель с таким Email уже зарегистрирован")
	ErrBookHasActiveLoans = newError(http.StatusConflict, "BOOK_HAS_ACTIVE_LOANS", "Нельзя удалить книгу с активными выдачами")
	ErrReaderHasLoans     = newError(http.StatusConflict, "READER_HAS_ACTIVE_LOANS", "Нельзя удалить читателя с активными выдачами")
	ErrCopiesBelowIssued  = newError(http.StatusConflict, "COPIES_BELOW_ISSUED", "Общее количество экземпляров меньше числа выданных")

	// Аутентификация и авторизация (Задание 4).
	ErrUserEmailExists    = newError(http.StatusConflict, "EMAIL_ALREADY_EXISTS", "Пользователь с таким Email уже зарегистрирован")
	ErrUsernameExists     = newError(http.StatusConflict, "USERNAME_ALREADY_EXISTS", "Имя пользователя уже занято")
	ErrInvalidCredentials = newError(http.StatusUnauthorized, "INVALID_CREDENTIALS", "Неверный Email или пароль")
	ErrUserNotFound       = newError(http.StatusNotFound, "USER_NOT_FOUND", "Пользователь не найден")
)

// orNotFound заменяет repository.ErrNotFound на доменную ошибку 404.
func orNotFound(err error, notFound *AppError) error {
	if errors.Is(err, repository.ErrNotFound) {
		return notFound
	}
	return err
}
