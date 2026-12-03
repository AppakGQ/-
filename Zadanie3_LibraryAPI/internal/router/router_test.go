package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/AppakGQ/library-management-api/internal/handlers"
	"github.com/AppakGQ/library-management-api/internal/services"
	"github.com/AppakGQ/library-management-api/internal/storage"
)

type envelope struct {
	StatusCode   int             `json:"statusCode"`
	IsSuccess    bool            `json:"isSuccess"`
	Result       json.RawMessage `json:"result"`
	ErrorCode    *string         `json:"errorCode"`
	ErrorMessage *string         `json:"errorMessage"`
}

func newTestServer() http.Handler {
	st := storage.NewMemoryStorage()
	return New(
		handlers.NewBookHandler(services.NewBookService(st)),
		handlers.NewReaderHandler(services.NewReaderService(st)),
		handlers.NewLoanHandler(services.NewLoanService(st)),
	)
}

func do(t *testing.T, h http.Handler, method, path, body string) (int, envelope) {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var env envelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil {
		t.Fatalf("ответ не JSON: %s", rec.Body.String())
	}
	if env.StatusCode != rec.Code {
		t.Fatalf("statusCode в теле (%d) != HTTP-статус (%d)", env.StatusCode, rec.Code)
	}
	return rec.Code, env
}

func TestCreateAndGetBookHTTP(t *testing.T) {
	h := newTestServer()
	code, env := do(t, h, "POST", "/api/books",
		`{"title":"Чистый код","author":"Robert Martin","year":2008,"genre":"IT","totalCopies":2}`)
	if code != http.StatusCreated || !env.IsSuccess {
		t.Fatalf("создание: %d", code)
	}
	code, env = do(t, h, "GET", "/api/books/1", "")
	if code != http.StatusOK || !strings.Contains(string(env.Result), "Чистый код") {
		t.Fatalf("получение: %d %s", code, env.Result)
	}
	code, env = do(t, h, "GET", "/api/books/search?author=martin", "")
	if code != http.StatusOK || !strings.Contains(string(env.Result), "Robert Martin") {
		t.Fatalf("поиск: %d %s", code, env.Result)
	}
}

func TestInvalidJSONReturns400(t *testing.T) {
	h := newTestServer()
	code, env := do(t, h, "POST", "/api/books", `{"title": "x",`)
	if code != http.StatusBadRequest || env.ErrorCode == nil || *env.ErrorCode != "INVALID_JSON" {
		t.Fatalf("ожидался 400 INVALID_JSON, получено %d", code)
	}
	code, _ = do(t, h, "POST", "/api/readers", `{"firstName":"A"}`)
	if code != http.StatusBadRequest {
		t.Fatalf("ожидался 400 VALIDATION_ERROR, получено %d", code)
	}
}

func TestLoanToMissingReaderReturns404(t *testing.T) {
	h := newTestServer()
	do(t, h, "POST", "/api/books", `{"title":"Go","author":"Pike","year":2015,"genre":"IT","totalCopies":1}`)
	code, env := do(t, h, "POST", "/api/loans", `{"bookId":1,"readerId":999}`)
	if code != http.StatusNotFound || *env.ErrorCode != "READER_NOT_FOUND" {
		t.Fatalf("ожидался 404 READER_NOT_FOUND, получено %d", code)
	}
}

func TestUnknownRouteAndMethod(t *testing.T) {
	h := newTestServer()
	if code, _ := do(t, h, "GET", "/api/unknown", ""); code != http.StatusNotFound {
		t.Fatalf("ожидался 404, получено %d", code)
	}
	if code, _ := do(t, h, "PATCH", "/api/books/1", ""); code != http.StatusMethodNotAllowed {
		t.Fatalf("ожидался 405, получено %d", code)
	}
	if code, _ := do(t, h, "DELETE", "/api/statistics", ""); code != http.StatusMethodNotAllowed {
		t.Fatalf("ожидался 405, получено %d", code)
	}
	if code, _ := do(t, h, "GET", "/api/readers/search?name=x", ""); code != http.StatusOK {
		t.Fatalf("поиск читателей: ожидался 200, получено %d", code)
	}
	if code, _ := do(t, h, "GET", "/api/books/abc", ""); code != http.StatusBadRequest {
		t.Fatalf("ожидался 400 для некорректного id, получено %d", code)
	}
}
