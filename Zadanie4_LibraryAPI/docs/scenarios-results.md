# Результаты 20 сценариев (Задание 4)

Получено командой `RESTART_CMD=... bash scripts/scenarios.sh` на PostgreSQL 16 после выполнения
`001_init.sql`, `002_create_admin.sql`, `003_seed_demo.sql`. Сценарий 15 перезапускал сервер между созданием и чтением книги.

| № | Сценарий | Ожидалось | Получено |
|---|---|---|---|
| 1 | Проверка работоспособности сервера | 200 | 200 ✅ |
| 2 | Проверка подключения к PostgreSQL | 200 | 200 ✅ |
| 3 | Регистрация нового пользователя | 201 | 201, роль USER ✅ |
| 4 | Повторная регистрация Email | 409 | 409 EMAIL_ALREADY_EXISTS ✅ |
| 5 | Авторизация с корректными данными | 200, JWT | 200, accessToken ✅ |
| 6 | Авторизация с неверным паролем | 401 | 401 INVALID_CREDENTIALS ✅ |
| 7 | Защищённый API без токена | 401 | 401 UNAUTHORIZED ✅ |
| 8 | Некорректный JWT | 401 | 401 INVALID_TOKEN ✅ |
| 9 | Просроченный JWT | 401 | 401 TOKEN_EXPIRED ✅ |
| 10 | Список книг с ролью USER | 200 | 200 ✅ |
| 11 | Создание книги с ролью USER | 403 | 403 FORBIDDEN ✅ |
| 12 | Создание книги с ролью ADMIN | 201 | 201 ✅ |
| 13 | Получение книги из PostgreSQL | 200 | 200 ✅ |
| 14 | Обновление и удаление книги | 200 | 200 / 200 ✅ |
| 15 | Сохранность данных после перезапуска | Данные сохранены | книга найдена после рестарта ✅ |
| 16 | Выдача книги в транзакции | 201 | 201 ✅ |
| 17 | Ошибка выдачи и ROLLBACK | Данные не изменились | 409 READER_INACTIVE; availableCopies и число выдач до/после одинаковы ✅ |
| 18 | Одновременная выдача последнего экземпляра | Одна успешная | 1×201, 2×409 BOOK_NOT_AVAILABLE, availableCopies = 0 ✅ |
| 19 | SQL-инъекция через параметры | Безопасно | 200, пустой список, таблица books цела ✅ |
| 20 | Статистика из PostgreSQL | 200 | 200, значения совпадают с данными ✅ |

Дополнительно проверено: при остановленном PostgreSQL `/api/health/db` и `/api/books` возвращают
**503 DB_UNAVAILABLE** (без реквизитов БД), после запуска PostgreSQL сервис восстанавливается без перезапуска.

## Полный вывод

```text

### 1. Проверка работоспособности сервера (200)
{"statusCode":200,"isSuccess":true,"result":{"status":"UP","uptimeSeconds":1},"errorCode":null,"errorMessage":null}

### 2. Проверка подключения к PostgreSQL (200)
{"statusCode":200,"isSuccess":true,"result":{"database":"UP","latencyMs":0},"errorCode":null,"errorMessage":null}

### 3. Регистрация нового пользователя (201)
{"statusCode":201,"isSuccess":true,"result":{"id":2,"username":"student1796307083","email":"student1796307083@example.com","role":"USER","createdAt":"2026-12-03T20:11:23.095619+06:00"},"errorCode":null,"errorMessage":null}

### 4. Повторная регистрация Email (409)
{"statusCode":409,"isSuccess":false,"result":null,"errorCode":"EMAIL_ALREADY_EXISTS","errorMessage":"Пользователь с таким Email уже зарегистрирован"}

### 5. Авторизация с корректными данными (200, JWT)
{"statusCode":200,"isSuccess":true,"result":{"accessToken":"eyJhbGciOiJIUzI1NiIs…","tokenType":"Bearer","expiresAt":"2026-12-03T21:11:23.221591936+06:00","user":{"id":2,"username":"student1796307083","email":"student1796307083@example.com","role":"USER","createdAt":"2026-12-03T20:11:23.095619+06:00"}},"errorCode":null,"errorMessage":null}

### 6. Авторизация с неверным паролем (401)
{"statusCode":401,"isSuccess":false,"result":null,"errorCode":"INVALID_CREDENTIALS","errorMessage":"Неверный Email или пароль"}

### 7. Защищённый API без токена (401)
{"statusCode":401,"isSuccess":false,"result":null,"errorCode":"UNAUTHORIZED","errorMessage":"Требуется авторизация: передайте JWT в заголовке Authorization"}

### 8. Некорректный JWT (401)
{"statusCode":401,"isSuccess":false,"result":null,"errorCode":"INVALID_TOKEN","errorMessage":"Недействительный токен"}

### 9. Просроченный JWT (401)
{"statusCode":401,"isSuccess":false,"result":null,"errorCode":"TOKEN_EXPIRED","errorMessage":"Срок действия токена истёк"}

### 10. Список книг с ролью USER (200)
{"statusCode":200,"isSuccess":true,"result":[{"id":1,"title":"Чистый код","author":"Robert Martin","year":2008,"genre":"IT","totalCopies":3,"availableCopies":3},{"id":2,"title":"Чистая архитектура","author":"Robert Martin","year":2017,"genre":"IT","totalCopies":2,"availableCopies":2},{"id":3,"title":"Абай жолы","author":"Мухтар Ауэзов","year":1942,"genre":"Роман","totalCopies":4,"availableCopies":4},{"id":4,"title":"The Go Programming Language","author":"Alan Donovan","year":2015,"genre":"IT","totalCopies":1,"availableCopies":1}],"errorCode":null,"errorMessage":null}

### 11. Создание книги с ролью USER (403)
{"statusCode":403,"isSuccess":false,"result":null,"errorCode":"FORBIDDEN","errorMessage":"Недостаточно прав доступа"}

### 12. Создание книги с ролью ADMIN (201)
{"statusCode":201,"isSuccess":true,"result":{"id":5,"title":"Алгоритмы","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":2,"availableCopies":2},"errorCode":null,"errorMessage":null}

### 13. Получение книги из PostgreSQL (200)
{"statusCode":200,"isSuccess":true,"result":{"id":5,"title":"Алгоритмы","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":2,"availableCopies":2},"errorCode":null,"errorMessage":null}

### 14. Обновление и удаление книги (200, 200)
{"statusCode":200,"isSuccess":true,"result":{"id":5,"title":"Алгоритмы: построение и анализ","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":3,"availableCopies":3},"errorCode":null,"errorMessage":null}

{"statusCode":200,"isSuccess":true,"result":{"deletedId":5},"errorCode":null,"errorMessage":null}

### 15. Сохранность данных после перезапуска
создана книга id=6, перезапуск сервера…
{"statusCode":200,"isSuccess":true,"result":{"id":6,"title":"Persistent 1796307083","author":"Restart Test","year":2024,"genre":"IT","totalCopies":1,"availableCopies":1},"errorCode":null,"errorMessage":null}

### 16. Выдача книги с использованием транзакции (201)
{"statusCode":201,"isSuccess":true,"result":{"id":1,"bookId":7,"readerId":4,"borrowedAt":"2026-12-03T14:11:26.361008Z","dueDate":"2026-12-17T14:11:26.361008Z","returnedAt":null,"isReturned":false},"errorCode":null,"errorMessage":null}

### 17. Ошибка выдачи и проверка ROLLBACK (409, данные не изменились)
до:    1 доступно, активных выдач: 1
{"statusCode":409,"isSuccess":false,"result":null,"errorCode":"READER_INACTIVE","errorMessage":"Читатель неактивен"}

после: 1 доступно, активных выдач: 1

### 18. Одновременная выдача последнего экземпляра (одна 201, остальные 409)
(409, 'BOOK_NOT_AVAILABLE')
(409, 'BOOK_NOT_AVAILABLE')
(201, None)
availableCopies: 0

### 19. Попытка SQL-инъекции через параметры (200, пустой результат, таблица цела)
{"statusCode":200,"isSuccess":true,"result":[],"errorCode":null,"errorMessage":null}

{"statusCode":200,"isSuccess":true,"result":[],"errorCode":null,"errorMessage":null}

книг в таблице после атаки: 6

### 20. Статистика из PostgreSQL (200)
{"statusCode":200,"isSuccess":true,"result":{"totalBooks":6,"totalCopies":13,"availableCopies":11,"availabilityPercent":84.62,"totalReaders":7,"activeLoans":2,"overdueLoans":0,"topBooks":[{"bookId":7,"title":"Последний экземпляр 1796307083","author":"Demo","loanCount":2}],"loansByMonth":[{"month":1,"name":"Январь","count":0},{"month":2,"name":"Февраль","count":0},{"month":3,"name":"Март","count":0},{"month":4,"name":"Апрель","count":0},{"month":5,"name":"Май","count":0},{"month":6,"name":"Июнь","count":0},{"month":7,"name":"Июль","count":0},{"month":8,"name":"Август","count":0},{"month":9,"name":"Сентябрь","count":0},{"month":10,"name":"Октябрь","count":0},{"month":11,"name":"Ноябрь","count":0},{"month":12,"name":"Декабрь","count":2}]},"errorCode":null,"errorMessage":null}

```
