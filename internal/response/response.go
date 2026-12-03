// Package response — единый формат HTTP-ответов API.
package response

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/AppakGQ/library-management-api/internal/services"
)

// Envelope — обёртка для всех ответов.
type Envelope struct {
	StatusCode   int     `json:"statusCode"`
	IsSuccess    bool    `json:"isSuccess"`
	Result       any     `json:"result"`
	ErrorCode    *string `json:"errorCode"`
	ErrorMessage *string `json:"errorMessage"`
}

func write(w http.ResponseWriter, status int, env Envelope) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(env); err != nil {
		log.Printf("ошибка записи ответа: %v", err)
	}
}

// OK — успешный ответ с результатом.
func OK(w http.ResponseWriter, status int, result any) {
	write(w, status, Envelope{StatusCode: status, IsSuccess: true, Result: result})
}

// Error — ответ с ошибкой.
func Error(w http.ResponseWriter, status int, code, message string) {
	write(w, status, Envelope{StatusCode: status, IsSuccess: false, ErrorCode: &code, ErrorMessage: &message})
}

// FromError преобразует ошибку сервиса в HTTP-ответ.
// Неизвестные ошибки → 500 без раскрытия деталей.
func FromError(w http.ResponseWriter, err error) {
	var appErr *services.AppError
	if errors.As(err, &appErr) {
		Error(w, appErr.Status, appErr.Code, appErr.Message)
		return
	}
	log.Printf("внутренняя ошибка: %v", err)
	Error(w, http.StatusInternalServerError, "INTERNAL_ERROR", "Внутренняя ошибка сервера")
}
