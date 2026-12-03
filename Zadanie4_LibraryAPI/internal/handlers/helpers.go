// Package handlers — HTTP-обработчики: разбирают запрос, вызывают сервис,
// формируют ответ. Бизнес-логики здесь нет.
package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/AppakGQ/library-management-api/internal/response"
)

const maxBodyBytes = 1 << 20 // 1 MB

// pathID читает path-параметр {id} и проверяет, что это положительное число.
func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		response.Error(w, http.StatusBadRequest, "INVALID_ID", "Идентификатор должен быть положительным числом")
		return 0, false
	}
	return id, true
}

// decodeJSON разбирает тело запроса в dst; при ошибке сразу отвечает 400.
func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		msg := "Некорректный JSON: " + err.Error()
		if errors.Is(err, io.EOF) {
			msg = "Тело запроса пустое"
		}
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", msg)
		return false
	}
	if dec.More() {
		response.Error(w, http.StatusBadRequest, "INVALID_JSON", "Ожидается один JSON-объект")
		return false
	}
	return true
}

// queryInt читает необязательный целочисленный query-параметр.
func queryInt(w http.ResponseWriter, r *http.Request, name string) (int, bool) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, true
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		response.Error(w, http.StatusBadRequest, "INVALID_QUERY", "Параметр "+name+" должен быть числом")
		return 0, false
	}
	return v, true
}

// reply — либо успешный ответ, либо централизованная обработка ошибки.
func reply(w http.ResponseWriter, status int, result any, err error) {
	if err != nil {
		response.FromError(w, err)
		return
	}
	response.OK(w, status, result)
}
