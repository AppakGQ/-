# Library Management API (Задание 3, модули 9–12)

**Курс:** CSE5032 Разработка веб-сервисов · **Студент:** Абдали Аппақтілеу

REST API библиотеки на Go: книги, читатели, выдача/возврат книг и статистика.
Только стандартная библиотека (`net/http`, `encoding/json`, `sync`), без фреймворков и без БД —
данные хранятся в оперативной памяти в `map` и `slice`.

## Запуск

Требуется Go **1.22+** (шаблоны маршрутов `GET /api/books/{id}`).

```bash
go run ./cmd/server          # сервер на http://localhost:8080
go build ./...
go vet ./...
go test ./...                # 11 автотестов (4 из них — HTTP через httptest)
```

При старте добавляются демо-данные (4 книги, 3 читателя, один из них неактивен).
Отключить: `SEED=false go run ./cmd/server`. Порт меняется переменной `PORT`.

## Архитектура

```
library-management-api/
├── cmd/server/main.go            # точка входа, сборка зависимостей, демо-данные
├── internal/
│   ├── models/                   # структуры Book, Reader, Loan, Statistics, DTO запросов
│   ├── storage/memory.go         # map-хранилище + sync.RWMutex (View/Update)
│   ├── services/                 # бизнес-логика и правила, валидация, ошибки
│   ├── handlers/                 # HTTP-обработчики: JSON ⇄ сервисы
│   ├── router/router.go          # http.ServeMux, 19 маршрутов, 404/405
│   ├── middleware/logging.go     # логирование запросов, recovery от panic
│   └── response/response.go      # единый формат ответа
├── scripts/scenarios.sh          # 15 сценариев защиты (curl)
└── docs/scenarios-results.md     # результаты сценариев
```

Поток запроса: `Recovery → Logging → ServeMux → Handler → Service → MemoryStorage`.

* **Handler** только разбирает запрос (path/query/JSON) и формирует ответ.
* **Service** проверяет все бизнес-правила и возвращает `*AppError` (HTTP-статус + код ошибки).
* **Storage** хранит данные; `Update` берёт `Lock`, `View` — `RLock`. Проверка правил и изменение
  данных при выдаче/возврате выполняются внутри **одной** блокировки, поэтому одновременная выдача
  последнего экземпляра невозможна (см. тест `TestConcurrentBorrowLastCopy`, запуск с `-race`).

## Endpoints (19)

| Метод | Endpoint | Описание | Успех |
|---|---|---|---|
| GET | /api/books | Все книги | 200 |
| GET | /api/books/{id} | Книга по ID | 200 |
| POST | /api/books | Добавить книгу | 201 |
| PUT | /api/books/{id} | Обновить книгу | 200 |
| DELETE | /api/books/{id} | Удалить книгу | 200 |
| GET | /api/books/search?title=&author=&genre=&year= | Фильтрация книг | 200 |
| GET | /api/readers | Все читатели (можно `?name=`) | 200 |
| GET | /api/readers/search?name= | Поиск читателей по имени/фамилии | 200 |
| GET | /api/readers/{id} | Читатель по ID | 200 |
| POST | /api/readers | Регистрация читателя | 201 |
| PUT | /api/readers/{id} | Обновление | 200 |
| DELETE | /api/readers/{id} | Удаление | 200 |
| GET | /api/readers/{id}/loans | История выдач читателя | 200 |
| GET | /api/loans | Все выдачи | 200 |
| GET | /api/loans/{id} | Выдача по ID | 200 |
| POST | /api/loans | Выдать книгу | 201 |
| PUT | /api/loans/{id}/return | Вернуть книгу | 200 |
| GET | /api/loans/active | Активные выдачи | 200 |
| GET | /api/statistics | Статистика | 200 |

В таблице задания перечислено 18 маршрутов при заявленных 19 — девятнадцатым добавлен
`GET /api/readers/search` (требование «поиск по имени» из п. 3.2).

Неизвестный маршрут → **404 ROUTE_NOT_FOUND**, известный путь с другим методом → **405 METHOD_NOT_ALLOWED**,
нечисловой `{id}` → **400 INVALID_ID**, panic → **500 INTERNAL_ERROR**.

## Формат ответа

```json
{ "statusCode": 201, "isSuccess": true,
  "result": { "id": 5, "title": "Алгоритмы", "author": "Thomas Cormen", "year": 2009,
              "genre": "IT", "totalCopies": 2, "availableCopies": 2 },
  "errorCode": null, "errorMessage": null }
```
```json
{ "statusCode": 409, "isSuccess": false, "result": null,
  "errorCode": "BOOK_NOT_AVAILABLE", "errorMessage": "Нет доступных экземпляров книги" }
```

### Примеры запросов

```bash
curl -X POST localhost:8080/api/books -H "Content-Type: application/json" \
  -d '{"title":"Алгоритмы","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":2}'

curl -X POST localhost:8080/api/readers -H "Content-Type: application/json" \
  -d '{"firstName":"Дана","lastName":"Нурланова","email":"dana@example.com","age":19}'

curl -X POST localhost:8080/api/loans -H "Content-Type: application/json" \
  -d '{"bookId":1,"readerId":1,"days":14}'        # days необязателен, по умолчанию 14

curl -X PUT  localhost:8080/api/loans/1/return
curl "localhost:8080/api/books/search?author=Martin&genre=IT"
```

## Бизнес-правила и коды ошибок

| Правило | HTTP | errorCode |
|---|---|---|
| Книга не существует | 404 | BOOK_NOT_FOUND |
| Читатель не существует | 404 | READER_NOT_FOUND |
| Читатель неактивен | 409 | READER_INACTIVE |
| `AvailableCopies == 0` | 409 | BOOK_NOT_AVAILABLE |
| Больше 5 активных выдач (`const MaxActiveLoans = 5`) | 409 | LOAN_LIMIT_EXCEEDED |
| Повторный возврат | 409 | LOAN_ALREADY_RETURNED |
| Email уже занят | 409 | EMAIL_ALREADY_EXISTS |
| Удаление книги/читателя с активными выдачами | 409 | BOOK_HAS_ACTIVE_LOANS / READER_HAS_ACTIVE_LOANS |
| totalCopies меньше числа выданных экземпляров | 409 | COPIES_BELOW_ISSUED |
| Битый JSON, лишние поля, пустое тело | 400 | INVALID_JSON |
| Пустые обязательные поля, неверный Email/возраст/год | 400 | VALIDATION_ERROR |

При выдаче `AvailableCopies` уменьшается на 1, при возврате — увеличивается на 1.

## Где используются конструкции Go (модули 1–4)

| Конструкция | Где |
|---|---|
| `int`, `string`, `bool`, `float64` | модели; `AvailabilityPercent()` возвращает `float64` (`services/loan_service.go`) |
| `if/else`, `switch` | `ValidateBookInput` (switch), правила выдачи в `LoanService.Create` |
| Циклы `for` | поиск/фильтрация (`Search`, `matchesFilter`), подсчёты (`countActiveLoans`, `Statistics`) |
| `struct` | `internal/models/*` |
| `const` | `MaxActiveLoans`, `DefaultLoanDays`, `MaxLoanDays`, … (`services/validation.go`) |
| `map[int]Book`, `map[int]Reader`, `map[int]Loan` | `storage/memory.go` |
| `[]Book` | результаты `GetAll`/`Search` (`mapToSortedBooks`) |
| `[12]int` | `Data.LoansByMonth` — выдачи по месяцам; `[12]string monthNames` |
| Указатели | `borrowCopy(*Book)`, `returnCopy(*Book)`, `applyTotalCopies(*Book)`, `markReturned(*Loan)`, `applyReaderInput(*Reader)`, `ReturnedAt *time.Time`, `IsActive *bool` в запросе |
| Несколько возвращаемых значений | `GetByID(id) (*models.Book, error)`, `pathID() (int, bool)` |
| `error` | `services.AppError` реализует `error`; `errors.As/Is` в `response.FromError` и тестах |
| Собственные функции (≥10, без обработчиков) | `ValidateBookInput`, `ValidateReaderInput`, `ValidateLoanInput`, `IsValidEmail`, `normalizeBookInput`, `mapToSortedBooks`, `matchesFilter`, `containsFold`, `applyTotalCopies`, `hasActiveLoansForBook`, `emailTaken`, `applyReaderInput`, `countActiveLoans`, `borrowCopy`, `returnCopy`, `markReturned`, `IsOverdue`, `AvailabilityPercent`, `topBooks`, `monthStats`, `sortLoans` |
| `net/http`, `encoding/json` | `handlers/`, `response/` |
| `http.ServeMux`, path/query-параметры | `router/router.go`, `r.PathValue("id")`, `r.URL.Query()` |
| Middleware | `middleware.Logging`, `middleware.Recovery` |
| `sync.RWMutex` | `storage.MemoryStorage.View/Update` |

## Статистика (`GET /api/statistics`)

Вычисляется из текущих данных: `totalBooks`, `totalCopies`, `availableCopies`, `availabilityPercent`,
`totalReaders`, `activeLoans`, `overdueLoans` (не возвращена и `dueDate` прошёл), `topBooks` (топ-3 по
числу выдач), `loansByMonth` (12 месяцев из массива `[12]int`).

## Тесты

| Тест | Что проверяет |
|---|---|
| `TestBorrowAndReturnChangesAvailableCopies` | выдача/возврат, 409 при 0 экземпляров, повторный возврат |
| `TestMaxFiveActiveLoans` | лимит 5 активных выдач |
| `TestInactiveReaderAndDeleteRules` | неактивный читатель, запрет удаления с активными выдачами |
| `TestDuplicateEmail` | уникальность Email (без учёта регистра) |
| `TestConcurrentBorrowLastCopy` | 20 горутин → ровно одна выдача последнего экземпляра |
| `TestStatistics` | счётчики, просрочка, топ-3, выдачи по месяцам |
| `TestValidation` | проверка Email и обязательных полей |
| `TestCreateAndGetBookHTTP` *(httptest)* | POST/GET/search по HTTP |
| `TestInvalidJSONReturns400` *(httptest)* | 400 на битый JSON и пустые поля |
| `TestLoanToMissingReaderReturns404` *(httptest)* | 404 при выдаче несуществующему читателю |
| `TestUnknownRouteAndMethod` *(httptest)* | 404, 405, 400 на некорректный id |

## Результаты 15 сценариев

Скрипт: `bash scripts/scenarios.sh` (при запущенном сервере). Все 15 сценариев дают ожидаемые коды —
полная таблица и ответы в [docs/scenarios-results.md](docs/scenarios-results.md).
