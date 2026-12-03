// Package integration — интеграционные тесты с настоящим PostgreSQL.
//
// Запуск:  TEST_DATABASE_URL=postgres://library:library@localhost:5432/library_test?sslmode=disable go test ./...
// Без TEST_DATABASE_URL тесты пропускаются (skip), чтобы `go test ./...` проходил на любой машине.
// ВНИМАНИЕ: тесты пересоздают таблицы в указанной базе — используйте отдельную тестовую БД.
package integration

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/AppakGQ/library-management-api/internal/database"
	"github.com/AppakGQ/library-management-api/internal/handlers"
	"github.com/AppakGQ/library-management-api/internal/models"
	"github.com/AppakGQ/library-management-api/internal/repository"
	"github.com/AppakGQ/library-management-api/internal/router"
	"github.com/AppakGQ/library-management-api/internal/services"
)

type env struct {
	db      *sql.DB
	books   *services.BookService
	readers *services.ReaderService
	loans   *services.LoanService
	auth    *services.AuthService
	tokens  *services.TokenManager
	users   *repository.UserRepository
	tx      *repository.TxManager
	bookRep *repository.BookRepository
	loanRep *repository.LoanRepository
}

var dbMu sync.Mutex // тесты используют одну БД — выполняем их последовательно

func setup(t *testing.T) *env {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL не задан — интеграционный тест пропущен")
	}
	dbMu.Lock()
	t.Cleanup(dbMu.Unlock)

	ctx := context.Background()
	db, err := database.Open(ctx, dsn)
	if err != nil {
		t.Fatalf("подключение: %v", err)
	}
	t.Cleanup(func() { db.Close() })

	schema, err := os.ReadFile("../../migrations/001_init.sql")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS loans, books, readers, users CASCADE`); err != nil {
		t.Fatal(err)
	}
	if _, err := db.ExecContext(ctx, string(schema)); err != nil {
		t.Fatalf("миграция: %v", err)
	}

	e := &env{db: db, tx: repository.NewTxManager(db)}
	e.bookRep = repository.NewBookRepository(db)
	readerRep := repository.NewReaderRepository(db)
	e.loanRep = repository.NewLoanRepository(db)
	e.users = repository.NewUserRepository(db)
	e.tokens = services.NewTokenManager("integration-secret-integration-secret-1", time.Hour)
	e.books = services.NewBookService(e.bookRep, e.loanRep, e.tx)
	e.readers = services.NewReaderService(readerRep, e.loanRep, e.tx)
	e.loans = services.NewLoanService(e.bookRep, readerRep, e.loanRep, e.tx)
	e.auth = services.NewAuthService(e.users, e.tokens)
	e.auth.SetBcryptCost(bcrypt.MinCost)
	return e
}

func (e *env) book(t *testing.T, copies int) *models.Book {
	t.Helper()
	b, err := e.books.Create(context.Background(), models.BookInput{Title: "Чистый код", Author: "Robert Martin", Year: 2008, Genre: "IT", TotalCopies: copies})
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func (e *env) reader(t *testing.T, email string, active bool) *models.Reader {
	t.Helper()
	r, err := e.readers.Create(context.Background(), models.ReaderInput{FirstName: "Аппак", LastName: "Абдали", Email: email, Age: 20, IsActive: &active})
	if err != nil {
		t.Fatal(err)
	}
	return r
}

// 1. CRUD книги в PostgreSQL + сохранность данных (чтение новым пулом соединений).
func TestPostgresBookCRUDAndPersistence(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	b := e.book(t, 3)

	// «перезапуск»: новый пул соединений и новый репозиторий читают те же данные
	db2, err := database.Open(ctx, os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		t.Fatal(err)
	}
	defer db2.Close()
	got, err := repository.NewBookRepository(db2).GetByID(ctx, b.ID)
	if err != nil || got.Title != "Чистый код" || got.AvailableCopies != 3 {
		t.Fatalf("данные не сохранились: %+v %v", got, err)
	}

	upd, err := e.books.Update(ctx, b.ID, models.BookInput{Title: "Clean Code", Author: "Robert Martin", Year: 2008, Genre: "IT", TotalCopies: 5})
	if err != nil || upd.TotalCopies != 5 || upd.AvailableCopies != 5 {
		t.Fatalf("обновление: %+v %v", upd, err)
	}
	if err := e.books.Delete(ctx, b.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.books.GetByID(ctx, b.ID); !errors.Is(err, services.ErrBookNotFound) {
		t.Fatalf("после удаления ожидалась BOOK_NOT_FOUND, получено %v", err)
	}
}

// 2. Бизнес-правила первой части на PostgreSQL.
func TestPostgresLoanBusinessRules(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	b := e.book(t, 10)
	r := e.reader(t, "rules@example.com", true)

	if _, err := e.readers.Create(ctx, models.ReaderInput{FirstName: "X", LastName: "Y", Email: "RULES@example.com", Age: 30}); !errors.Is(err, services.ErrEmailExists) {
		t.Fatalf("уникальность Email: %v", err)
	}
	var first *models.Loan
	for i := 0; i < services.MaxActiveLoans; i++ {
		l, err := e.loans.Create(ctx, models.LoanInput{BookID: b.ID, ReaderID: r.ID})
		if err != nil {
			t.Fatalf("выдача %d: %v", i+1, err)
		}
		if first == nil {
			first = l
		}
	}
	if _, err := e.loans.Create(ctx, models.LoanInput{BookID: b.ID, ReaderID: r.ID}); !errors.Is(err, services.ErrLoanLimitExceeded) {
		t.Fatalf("лимит 5 выдач: %v", err)
	}
	if err := e.books.Delete(ctx, b.ID); !errors.Is(err, services.ErrBookHasActiveLoans) {
		t.Fatalf("удаление книги с выдачами: %v", err)
	}
	if err := e.readers.Delete(ctx, r.ID); !errors.Is(err, services.ErrReaderHasLoans) {
		t.Fatalf("удаление читателя с выдачами: %v", err)
	}
	if _, err := e.loans.Return(ctx, first.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := e.loans.Return(ctx, first.ID); !errors.Is(err, services.ErrAlreadyReturned) {
		t.Fatalf("повторный возврат: %v", err)
	}
	got, _ := e.books.GetByID(ctx, b.ID)
	if got.AvailableCopies != 6 {
		t.Fatalf("ожидалось 6 доступных, получено %d", got.AvailableCopies)
	}
}

// 3. Корректность транзакции: при ошибке все изменения откатываются (ROLLBACK).
func TestTransactionRollback(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	b := e.book(t, 1)
	r := e.reader(t, "tx@example.com", true)

	boom := errors.New("искусственная ошибка после изменений")
	err := e.tx.WithTx(ctx, func(tx *sql.Tx) error {
		if err := e.bookRep.WithTx(tx).SetAvailable(ctx, b.ID, 0); err != nil {
			return err
		}
		now := time.Now()
		if err := e.loanRep.WithTx(tx).Create(ctx, &models.Loan{BookID: b.ID, ReaderID: r.ID, BorrowedAt: now, DueDate: now.Add(time.Hour)}); err != nil {
			return err
		}
		return boom // ошибка уже после UPDATE и INSERT
	})
	if !errors.Is(err, boom) {
		t.Fatalf("ожидалась ошибка транзакции, получено %v", err)
	}
	got, _ := e.books.GetByID(ctx, b.ID)
	loans, _ := e.loans.GetAll(ctx)
	if got.AvailableCopies != 1 || len(loans) != 0 {
		t.Fatalf("ROLLBACK не выполнен: available=%d loans=%d", got.AvailableCopies, len(loans))
	}

	// Неудачная выдача через сервис (неактивный читатель) тоже не меняет данные.
	off := e.reader(t, "off@example.com", false)
	if _, err := e.loans.Create(ctx, models.LoanInput{BookID: b.ID, ReaderID: off.ID}); !errors.Is(err, services.ErrReaderInactive) {
		t.Fatalf("ожидалась READER_INACTIVE, получено %v", err)
	}
	got, _ = e.books.GetByID(ctx, b.ID)
	if got.AvailableCopies != 1 {
		t.Fatalf("данные изменились после ошибки: %d", got.AvailableCopies)
	}
}

// 4. Одновременная выдача последнего экземпляра: успешна ровно одна.
func TestConcurrentBorrowOfLastCopy(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	b := e.book(t, 1)
	var readers []int
	for i := 0; i < 15; i++ {
		readers = append(readers, e.reader(t, "c"+string(rune('a'+i))+"@example.com", true).ID)
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	ok, conflicts := 0, 0
	for _, id := range readers {
		wg.Add(1)
		go func(readerID int) {
			defer wg.Done()
			_, err := e.loans.Create(ctx, models.LoanInput{BookID: b.ID, ReaderID: readerID})
			mu.Lock()
			defer mu.Unlock()
			switch {
			case err == nil:
				ok++
			case errors.Is(err, services.ErrBookNotAvailable):
				conflicts++
			default:
				t.Errorf("неожиданная ошибка: %v", err)
			}
		}(id)
	}
	wg.Wait()
	got, _ := e.books.GetByID(ctx, b.ID)
	if ok != 1 || conflicts != 14 || got.AvailableCopies != 0 {
		t.Fatalf("успешных=%d конфликтов=%d available=%d", ok, conflicts, got.AvailableCopies)
	}
}

// 5. SQL-инъекция в параметрах поиска обрабатывается как обычный текст.
func TestSQLInjectionInSearchIsHarmless(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	e.book(t, 1)
	for _, evil := range []string{"' OR '1'='1", "'; DROP TABLE books; --", "%", "_"} {
		res, err := e.books.Search(ctx, models.BookFilter{Title: evil})
		if err != nil || len(res) != 0 {
			t.Fatalf("%q: ожидался пустой результат, получено %d %v", evil, len(res), err)
		}
	}
	all, err := e.books.GetAll(ctx)
	if err != nil || len(all) != 1 {
		t.Fatalf("таблица books повреждена: %d %v", len(all), err)
	}
}

// 6. Статистика из PostgreSQL.
func TestStatisticsFromPostgres(t *testing.T) {
	e := setup(t)
	ctx := context.Background()
	b1, b2 := e.book(t, 2), e.book(t, 2)
	r := e.reader(t, "stats@example.com", true)
	march := time.Date(2026, time.March, 10, 12, 0, 0, 0, time.UTC)
	e.loans.SetClock(func() time.Time { return march })
	l1, _ := e.loans.Create(ctx, models.LoanInput{BookID: b1.ID, ReaderID: r.ID, Days: 7})
	_, _ = e.loans.Create(ctx, models.LoanInput{BookID: b1.ID, ReaderID: r.ID, Days: 7})
	_, _ = e.loans.Create(ctx, models.LoanInput{BookID: b2.ID, ReaderID: r.ID, Days: 30})
	_, _ = e.loans.Return(ctx, l1.ID)
	e.loans.SetClock(func() time.Time { return march.AddDate(0, 0, 10) })

	st, err := e.loans.Statistics(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if st.TotalBooks != 2 || st.TotalCopies != 4 || st.AvailableCopies != 2 || st.AvailabilityPercent != 50 {
		t.Fatalf("счётчики: %+v", st)
	}
	if st.ActiveLoans != 2 || st.OverdueLoans != 1 || st.TotalReaders != 1 {
		t.Fatalf("active=%d overdue=%d", st.ActiveLoans, st.OverdueLoans)
	}
	if len(st.TopBooks) != 2 || st.TopBooks[0].BookID != b1.ID || st.TopBooks[0].LoanCount != 2 {
		t.Fatalf("топ: %+v", st.TopBooks)
	}
	if st.LoansByMonth[2].Count != 3 {
		t.Fatalf("март: %d", st.LoansByMonth[2].Count)
	}
}

// 7. Полный HTTP-сценарий: регистрация → вход → роли USER/ADMIN (httptest + PostgreSQL).
func TestAuthFlowOverHTTP(t *testing.T) {
	e := setup(t)
	h := router.New(router.Handlers{
		Health:  handlers.NewHealthHandler(e.db),
		Auth:    handlers.NewAuthHandler(e.auth),
		Books:   handlers.NewBookHandler(e.books),
		Readers: handlers.NewReaderHandler(e.readers),
		Loans:   handlers.NewLoanHandler(e.loans),
	}, router.Config{Tokens: e.tokens})

	call := func(method, path, token, body string) (int, map[string]any) {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		var m map[string]any
		_ = json.Unmarshal(rec.Body.Bytes(), &m)
		return rec.Code, m
	}
	login := func(email, pass string) (int, string) {
		c, m := call("POST", "/api/auth/login", "", `{"email":"`+email+`","password":"`+pass+`"}`)
		if c != http.StatusOK {
			return c, ""
		}
		return c, m["result"].(map[string]any)["accessToken"].(string)
	}

	if c, _ := call("GET", "/api/health/db", "", ""); c != 200 {
		t.Fatalf("health/db: %d", c)
	}
	if c, m := call("POST", "/api/auth/register", "", `{"username":"student","email":"student@example.com","password":"Student123"}`); c != 201 || m["result"].(map[string]any)["role"] != "USER" {
		t.Fatalf("регистрация: %d %v", c, m)
	}
	if c, _ := call("POST", "/api/auth/register", "", `{"username":"other","email":"student@example.com","password":"Student123"}`); c != 409 {
		t.Fatalf("повторный Email: ожидался 409, получено %d", c)
	}
	var hash string
	_ = e.db.QueryRow(`SELECT password_hash FROM users WHERE email='student@example.com'`).Scan(&hash)
	if !strings.HasPrefix(hash, "$2a$") {
		t.Fatalf("пароль хранится не как bcrypt-хеш: %q", hash)
	}
	if c, _ := login("student@example.com", "wrong-password"); c != 401 {
		t.Fatalf("неверный пароль: ожидался 401, получено %d", c)
	}
	_, userTok := login("student@example.com", "Student123")
	if c, _ := call("GET", "/api/books", userTok, ""); c != 200 {
		t.Fatalf("USER GET books: %d", c)
	}
	if c, _ := call("POST", "/api/books", userTok, `{"title":"T","author":"A","year":2000,"genre":"G","totalCopies":1}`); c != 403 {
		t.Fatalf("USER POST books: ожидался 403, получено %d", c)
	}
	if c, m := call("GET", "/api/auth/me", userTok, ""); c != 200 || m["result"].(map[string]any)["email"] != "student@example.com" {
		t.Fatalf("me: %d %v", c, m)
	}

	// ADMIN назначается только отдельным административным механизмом (SQL)
	if err := e.users.Create(context.Background(), &models.User{Username: "admin", Email: "admin@library.kz",
		PasswordHash: mustHash(t, "Admin12345"), Role: models.RoleUser}); err != nil {
		t.Fatal(err)
	}
	if err := e.users.SetRole(context.Background(), "admin@library.kz", models.RoleAdmin); err != nil {
		t.Fatal(err)
	}
	_, adminTok := login("admin@library.kz", "Admin12345")
	if c, _ := call("POST", "/api/books", adminTok, `{"title":"Go","author":"Pike","year":2015,"genre":"IT","totalCopies":1}`); c != 201 {
		t.Fatalf("ADMIN POST books: %d", c)
	}
	if c, _ := call("GET", "/api/statistics", adminTok, ""); c != 200 {
		t.Fatalf("ADMIN statistics: %d", c)
	}
}

func mustHash(t *testing.T, p string) string {
	t.Helper()
	h, err := services.HashPassword(p, bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	return h
}
