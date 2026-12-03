# Library Management API — Задание 4 (модули 12–15)

**Курс:** CSE5032 Разработка веб-сервисов · **Студент:** Абдали Аппақтілеу

Модернизация Library Management API из Задания 3 (папка `Zadanie3_LibraryAPI` рядом, тег `zadanie-3`):
данные теперь хранятся в **PostgreSQL**, выдача и возврат книг выполняются в **транзакциях**,
доступ защищён **JWT** с ролями **USER / ADMIN**. Все 19 endpoints и бизнес-правила первой части
сохранены, добавлено 5 новых — итого **24 endpoints**.

Стек: Go 1.23 · `net/http` + `http.ServeMux` · `database/sql` + `pgx/v5/stdlib` (без ORM) ·
`golang-jwt/jwt/v5` · `golang.org/x/crypto/bcrypt`.

---

## Быстрый старт

### 1. PostgreSQL

```bash
# создать пользователя и базы (от имени суперпользователя postgres)
psql -U postgres -c "CREATE USER library WITH PASSWORD 'library';"
psql -U postgres -c "CREATE DATABASE library OWNER library;"
psql -U postgres -c "CREATE DATABASE library_test OWNER library;"   # для интеграционных тестов
```

Либо через Docker:
```bash
docker run -d --name library-pg -e POSTGRES_USER=library -e POSTGRES_PASSWORD=library \
  -e POSTGRES_DB=library -p 5432:5432 postgres:16
```

### 2. SQL-скрипты

```bash
export DATABASE_URL="postgres://library:library@localhost:5432/library?sslmode=disable"
psql "$DATABASE_URL" -f migrations/001_init.sql          # таблицы, ключи, ограничения
psql "$DATABASE_URL" -f migrations/002_create_admin.sql  # администратор
psql "$DATABASE_URL" -f migrations/003_seed_demo.sql     # демо-книги и читатели (необязательно)
```

### 3. Создание администратора

Публичная регистрация всегда выдаёт роль **USER**. ADMIN назначается только вручную через SQL:

* `002_create_admin.sql` создаёт `admin@library.kz` / пароль **`Admin12345`** (демо — смените!).
  В БД лежит только bcrypt-хеш.
* или повысить своего пользователя после регистрации:
  ```sql
  UPDATE users SET role = 'ADMIN' WHERE email = 'your@email.com';
  ```

### 4. Настройки и запуск

```bash
cp .env.example .env      # указать DB_* (или DATABASE_URL) и JWT_SECRET (≥ 32 символов)
go run ./cmd/server       # http://localhost:8080
```

| Переменная | По умолчанию | Назначение |
|---|---|---|
| `PORT` | 8080 | порт HTTP |
| `DATABASE_URL` | — | строка подключения целиком (приоритетнее DB_*) |
| `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_SSLMODE` | localhost, 5432, postgres, —, library, disable | параметры подключения |
| `DB_QUERY_TIMEOUT` | 5s | таймаут обработки запроса (context) |
| `JWT_SECRET` | — (обязателен) | секрет подписи HS256 |
| `JWT_TTL` | 1h | срок действия токена |
| `TEST_DATABASE_URL` | — | БД для интеграционных тестов (таблицы пересоздаются!) |

Переменные окружения имеют приоритет над `.env`. Файл `.env` в git не попадает.

### 5. Получить JWT и вызвать защищённый API

```bash
# вход администратора
curl -s -X POST localhost:8080/api/auth/login -H "Content-Type: application/json" \
  -d '{"email":"admin@library.kz","password":"Admin12345"}'
# → {"statusCode":200,"isSuccess":true,"result":{"accessToken":"eyJ...","tokenType":"Bearer",...}}

TOKEN=eyJ...   # значение accessToken

curl -s localhost:8080/api/statistics -H "Authorization: Bearer $TOKEN"
curl -s -X POST localhost:8080/api/books -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"title":"Алгоритмы","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":2}'
```

### 6. Проверки

```bash
go build ./...
go vet ./...
go test ./...                                   # без БД интеграционные тесты пропускаются (SKIP)
TEST_DATABASE_URL="postgres://library:library@localhost:5432/library_test?sslmode=disable" \
  go test -race ./...                           # все 17 тестов, включая PostgreSQL
```

---

## Архитектура

```
library-management-api/
├── cmd/
│   ├── server/main.go               # конфиг → БД → repository → services → handlers → router
│   └── jwtgen/main.go               # утилита: выпуск токена с заданным сроком (демо просроченного JWT)
├── internal/
│   ├── config/config.go             # переменные окружения + .env
│   ├── database/postgres.go         # пул pgx, Ping, распознавание «БД недоступна» → 503
│   ├── models/                      # Book, Reader, Loan, User, DTO, Statistics
│   ├── repository/                  # ВСЕ SQL-запросы (параметризованные), TxManager
│   │   ├── repository.go            #   DBTX, WithTx (COMMIT/ROLLBACK), маппинг ошибок
│   │   ├── book_repository.go
│   │   ├── reader_repository.go
│   │   ├── loan_repository.go       #   + агрегаты статистики
│   │   └── user_repository.go
│   ├── services/                    # бизнес-правила, валидация, JWT, bcrypt
│   ├── handlers/                    # HTTP: разбор запроса → сервис → ответ (без SQL)
│   ├── middleware/
│   │   ├── logging.go               #   логирование, Recovery (panic → 500), Timeout (context)
│   │   ├── authentication.go        #   проверка JWT → 401
│   │   └── authorization.go         #   проверка роли → 403
│   ├── router/router.go             # публичные / защищённые маршруты, 404 / 405
│   ├── response/response.go         # единый формат ответа + централизованная обработка ошибок
│   └── integration/                 # интеграционные тесты с PostgreSQL
├── migrations/
│   ├── 001_init.sql                 # структура БД
│   ├── 002_create_admin.sql         # администратор
│   └── 003_seed_demo.sql            # демо-данные
├── scripts/scenarios.sh             # 20 сценариев защиты (curl)
├── docs/scenarios-results.md        # результаты сценариев
├── .env.example
└── go.mod
```

### Путь запроса

```
HTTP → Recovery → Logging → Timeout(ctx) → ServeMux
     → [Authenticate: JWT → 401] → [RequireRole → 403]
     → Handler → Service (правила, транзакция) → Repository (SQL) → PostgreSQL
     ← response.FromError: AppError → 4xx | БД недоступна → 503 | прочее → 500
```

* **Handlers** не выполняют SQL — только вызывают сервисы.
* **Services** содержат все бизнес-правила первой части (лимит 5 выдач, активность читателя,
  уникальность Email, запрет удаления с активными выдачами, повторный возврат…).
* **Repository** — единственное место с SQL. Методы принимают `context.Context`
  (`QueryContext`, `ExecContext`), поэтому таймаут запроса прерывает и SQL.

---

## Endpoints (24)

| Метод | Endpoint | Доступ | Описание |
|---|---|---|---|
| GET | /api/health | публичный | работоспособность приложения |
| GET | /api/health/db | публичный | соединение с PostgreSQL (без реквизитов) |
| POST | /api/auth/register | публичный | регистрация (роль USER) |
| POST | /api/auth/login | публичный | вход, выдача JWT |
| GET | /api/auth/me | USER, ADMIN | текущий пользователь |
| GET | /api/books | USER, ADMIN | все книги |
| GET | /api/books/{id} | USER, ADMIN | книга по ID |
| GET | /api/books/search?title=&author=&genre=&year= | USER, ADMIN | фильтрация |
| POST | /api/books | ADMIN | добавить книгу |
| PUT | /api/books/{id} | ADMIN | обновить книгу |
| DELETE | /api/books/{id} | ADMIN | удалить книгу |
| GET | /api/readers | ADMIN | все читатели (`?name=`) |
| GET | /api/readers/search?name= | ADMIN | поиск по имени/фамилии |
| GET | /api/readers/{id} | ADMIN | читатель по ID |
| POST | /api/readers | ADMIN | регистрация читателя |
| PUT | /api/readers/{id} | ADMIN | обновление |
| DELETE | /api/readers/{id} | ADMIN | удаление |
| GET | /api/readers/{id}/loans | ADMIN | история выдач |
| GET | /api/loans | ADMIN | все выдачи |
| GET | /api/loans/{id} | ADMIN | выдача по ID |
| GET | /api/loans/active | ADMIN | активные выдачи |
| POST | /api/loans | ADMIN | выдать книгу (транзакция) |
| PUT | /api/loans/{id}/return | ADMIN | вернуть книгу (транзакция) |
| GET | /api/statistics | ADMIN | статистика |

Неизвестный маршрут → **404 ROUTE_NOT_FOUND**; известный путь с другим методом → **405 METHOD_NOT_ALLOWED**.

## Формат ответов и коды

```json
{ "statusCode": 200, "isSuccess": true, "result": {}, "errorCode": null, "errorMessage": null }
```
```json
{ "statusCode": 403, "isSuccess": false, "result": null,
  "errorCode": "FORBIDDEN", "errorMessage": "Недостаточно прав доступа" }
```

| HTTP | errorCode | Когда |
|---|---|---|
| 400 | INVALID_JSON, VALIDATION_ERROR, INVALID_ID, INVALID_QUERY | некорректные данные |
| 401 | UNAUTHORIZED / INVALID_TOKEN / TOKEN_EXPIRED / INVALID_CREDENTIALS | нет токена, подделка, истёк срок, неверный пароль |
| 403 | FORBIDDEN | роль не позволяет |
| 404 | BOOK_NOT_FOUND, READER_NOT_FOUND, LOAN_NOT_FOUND, ROUTE_NOT_FOUND | нет ресурса |
| 405 | METHOD_NOT_ALLOWED | неподдерживаемый метод |
| 409 | BOOK_NOT_AVAILABLE, READER_INACTIVE, LOAN_LIMIT_EXCEEDED, LOAN_ALREADY_RETURNED, EMAIL_ALREADY_EXISTS, USERNAME_ALREADY_EXISTS, BOOK_HAS_ACTIVE_LOANS, READER_HAS_ACTIVE_LOANS, COPIES_BELOW_ISSUED | бизнес-правила |
| 500 | INTERNAL_ERROR | непредвиденная ошибка (детали только в логе) |
| 503 | DB_UNAVAILABLE | PostgreSQL недоступен / таймаут |

### Примеры запросов и ответов

```bash
# регистрация
curl -X POST localhost:8080/api/auth/register -H "Content-Type: application/json" \
  -d '{"username":"student","email":"student@example.com","password":"Student123"}'
# 201 → {"result":{"id":2,"username":"student","email":"student@example.com","role":"USER",...}}

# выдача книги (ADMIN)
curl -X POST localhost:8080/api/loans -H "Authorization: Bearer $TOKEN" \
  -H "Content-Type: application/json" -d '{"bookId":4,"readerId":1,"days":14}'
# 201 → {"result":{"id":1,"bookId":4,"readerId":1,"borrowedAt":"…","dueDate":"…","returnedAt":null,"isReturned":false}}

# повтор, когда экземпляров нет
# 409 → {"errorCode":"BOOK_NOT_AVAILABLE","errorMessage":"Нет доступных экземпляров книги"}
```

Полные ответы всех сценариев — в [docs/scenarios-results.md](docs/scenarios-results.md).

---

## PostgreSQL (модуль 14)

**Таблицы** (`migrations/001_init.sql`): `books`, `readers`, `loans`, `users`.

| Ограничение | Где |
|---|---|
| PRIMARY KEY | `id SERIAL` во всех таблицах |
| FOREIGN KEY | `loans.book_id → books.id`, `loans.reader_id → readers.id` |
| NOT NULL | все обязательные поля |
| UNIQUE | `readers.email`, `users.email`, `users.username` |
| CHECK | `available_copies BETWEEN 0 AND total_copies`, `total_copies >= 1`, `age BETWEEN 6 AND 120`, `year BETWEEN 1450 AND 2100`, `due_date > borrowed_at`, `is_returned = (returned_at IS NOT NULL)`, `role IN ('USER','ADMIN')`, непустые строки |

* **Параметризованные запросы** — значения передаются только как `$1, $2…`. Динамический `WHERE`
  в поиске собирается из фиксированных фрагментов с плейсхолдерами; спецсимволы `LIKE` (`% _ \`)
  экранируются (`likePattern`). Сценарий 19 и тест `TestSQLInjectionInSearchIsHarmless`.
* **context.Context** — middleware `Timeout` задаёт срок обработки, он передаётся во все
  `QueryContext/ExecContext/BeginTx`; `database.Ping` ограничен 2 с.
* **Ошибки подключения** распознаёт `database.IsUnavailable` → **503**; сервер стартует и при
  недоступной БД и сам переподключается, когда PostgreSQL поднимется.

### Транзакции

`repository.TxManager.WithTx` — `BEGIN` → функция → `COMMIT`; при любой ошибке или panic — `ROLLBACK`.

**Выдача** (`LoanService.Create`) — всё в одной транзакции:
1. `SELECT … FROM books WHERE id=$1 FOR UPDATE` — строка книги блокируется: параллельные
   выдачи этой книги ждут завершения транзакции;
2. `SELECT … FROM readers WHERE id=$1 FOR UPDATE` — сериализует проверку лимита для читателя;
3. проверки: читатель активен, активных выдач < 5, `available_copies > 0`;
4. `UPDATE books SET available_copies = …` и `INSERT INTO loans …`;
5. `COMMIT` (или `ROLLBACK` при любой ошибке).

Порядок блокировок фиксирован (книга → читатель), поэтому взаимоблокировок нет. Дополнительная
защита — `CHECK (available_copies BETWEEN 0 AND total_copies)` в самой БД.

**Возврат** (`LoanService.Return`): `SELECT loan FOR UPDATE` (двойной возврат невозможен) →
`UPDATE loans` → `SELECT book FOR UPDATE` → `UPDATE books` → `COMMIT`.

Изменение и удаление книг/читателей тоже выполняются в транзакциях с `FOR UPDATE`, чтобы проверка
«нет активных выдач» и удаление были атомарными.

## Безопасность (модуль 15)

* **Пароли** — только bcrypt-хеш (`bcrypt.DefaultCost`), длина 8–72 байта. Поле
  `PasswordHash` помечено `json:"-"` и никогда не попадает в ответы.
* **Регистрация** — всегда роль `USER`; ADMIN — только через SQL (`002_create_admin.sql`).
* **Вход** — одинаковый ответ 401 для неверного Email и неверного пароля; для несуществующего
  Email выполняется сравнение с фиктивным хешем, чтобы время ответа не выдавало наличие аккаунта.
* **JWT (HS256)** содержит `uid` (ID пользователя), `role`, `sub`, `iss`, `iat`, `exp`. Секрет —
  в `JWT_SECRET` (≥ 32 символов, иначе сервер не стартует). При проверке разрешён только HS256
  (`alg=none` и подмена алгоритма отклоняются), обязательны `exp` и правильный `iss`.
* **Middleware**: `Authenticate` (нет/битый/просроченный токен → 401) → `RequireRole` (→ 403).
* `/api/health/db` возвращает только `UP` / `DB_UNAVAILABLE`, без хоста, логина и текста ошибки.
* Тела запросов ограничены 1 МБ, неизвестные JSON-поля отклоняются, panic → 500 без деталей.

---

## Тесты (17)

| Тест | Тип | Что проверяет |
|---|---|---|
| `router.TestHealthIsPublic` | httptest | `/api/health` без токена → 200 |
| `router.TestHealthDBUnavailableReturns503` | httptest | недоступная БД → 503 без реквизитов |
| `router.TestProtectedWithoutTokenReturns401` | httptest, auth | защищённые маршруты без токена → 401 |
| `router.TestInvalidAndExpiredTokenReturn401` | httptest, auth | битый, чужой, просроченный JWT → 401 |
| `router.TestUserRoleGetsForbidden403` | httptest, authz | USER на ADMIN-маршрутах → 403 |
| `router.TestUnknownRouteAndMethod` | httptest | 404, 405, 400 на битый JSON |
| `services.TestJWTContainsUserRoleAndExpiry` | auth | содержимое токена |
| `services.TestJWTRejectsExpiredForeignAndNoneAlg` | auth | просрочка, чужой секрет, `alg=none` |
| `services.TestPasswordIsStoredAsBcryptHash` | auth | bcrypt |
| `services.TestValidation` | unit | валидация, процент доступности |
| `integration.TestPostgresBookCRUDAndPersistence` | PostgreSQL | CRUD + чтение новым пулом (сохранность) |
| `integration.TestPostgresLoanBusinessRules` | PostgreSQL | правила части 1 на БД |
| `integration.TestTransactionRollback` | PostgreSQL, транзакция | ROLLBACK после UPDATE+INSERT, неудачная выдача не меняет данные |
| `integration.TestConcurrentBorrowOfLastCopy` | PostgreSQL, транзакция | 15 горутин → ровно 1 выдача |
| `integration.TestSQLInjectionInSearchIsHarmless` | PostgreSQL | SQL-инъекции в поиске |
| `integration.TestStatisticsFromPostgres` | PostgreSQL | статистика, просрочка, топ-3, месяцы |
| `integration.TestAuthFlowOverHTTP` | httptest + PostgreSQL | регистрация, 409, вход, 401, роли USER/ADMIN, bcrypt в БД |

## 20 сценариев защиты

```bash
bash scripts/scenarios.sh      # при запущенном сервере; для №15 попросит перезапустить сервер
```

Все 20 сценариев дают ожидаемый результат — таблица и полный вывод в
[docs/scenarios-results.md](docs/scenarios-results.md). Просроченный токен для сценария 9:
`go run ./cmd/jwtgen -uid 1 -role ADMIN -ttl -1m`.

## Что сохранено из Задания 3

Все URL, методы и назначение 19 endpoints; единый формат ответа; бизнес-правила (лимит 5 выдач,
неактивный читатель, `AvailableCopies == 0`, повторный возврат, уникальность Email, запрет удаления
с активными выдачами); статистика (`[12]int` по месяцам, топ-3, просрочки); middleware логирования;
обработка 404/405. Хранилище `memory.go` (map + `sync.RWMutex`) заменено слоем `repository`
поверх PostgreSQL, а защиту от гонок теперь обеспечивают транзакции и `SELECT … FOR UPDATE`.
