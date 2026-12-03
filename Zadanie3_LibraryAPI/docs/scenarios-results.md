# Результаты 15 сценариев (Задание 3)

Получено командой `bash scripts/scenarios.sh` при запущенном сервере (`go run ./cmd/server`, демо-данные включены).

| № | Сценарий | Ожидалось | Получено |
|---|---|---|---|
| 1 | Получение списка книг | 200 | 200  ✅ |
| 2 | Создание книги | 201 | 201  ✅ |
| 3 | Получение книги по ID | 200 | 200  ✅ |
| 4 | Обновление книги | 200 | 200  ✅ |
| 5 | Поиск книг по автору | 200 | 200  ✅ |
| 6 | Создание читателя | 201 | 201  ✅ |
| 7 | Повторная регистрация Email | 409 | 409 EMAIL_ALREADY_EXISTS ✅ |
| 8 | Выдача доступной книги | 201 | 201  ✅ |
| 9 | Выдача книги без доступных экземпляров | 409 | 409 BOOK_NOT_AVAILABLE ✅ |
| 10 | Выдача книги несуществующему читателю | 404 | 404 READER_NOT_FOUND ✅ |
| 11 | Возврат книги | 200 | 200  ✅ |
| 12 | Повторный возврат | 409 | 409 LOAN_ALREADY_RETURNED ✅ |
| 13 | История выдач читателя | 200 | 200  ✅ |
| 14 | Получение статистики | 200 | 200  ✅ |
| 15 | Некорректный JSON / обязательные поля | 400 | 400 INVALID_JSON ✅ |
| 15b | Отсутствуют обязательные поля | 400 | 400 VALIDATION_ERROR ✅ |

## Полный вывод

```text
### 1. Получение списка книг
$ curl -X GET /api/books 
{"statusCode":200,"isSuccess":true,"result":[{"id":1,"title":"Чистый код","author":"Robert Martin","year":2008,"genre":"IT","totalCopies":3,"availableCopies":3},{"id":2,"title":"Чистая архитектура","author":"Robert Martin","year":2017,"genre":"IT","totalCopies":2,"availableCopies":2},{"id":3,"title":"Абай жолы","author":"Мухтар Ауэзов","year":1942,"genre":"Роман","totalCopies":4,"availableCopies":4},{"id":4,"title":"The Go Programming Language","author":"Alan Donovan","year":2015,"genre":"IT","totalCopies":1,"availableCopies":1}],"errorCode":null,"errorMessage":null}

### 2. Создание книги
$ curl -X POST /api/books -d '{"title":"Алгоритмы","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":2}'
{"statusCode":201,"isSuccess":true,"result":{"id":5,"title":"Алгоритмы","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":2,"availableCopies":2},"errorCode":null,"errorMessage":null}

### 3. Получение книги по ID
$ curl -X GET /api/books/5 
{"statusCode":200,"isSuccess":true,"result":{"id":5,"title":"Алгоритмы","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":2,"availableCopies":2},"errorCode":null,"errorMessage":null}

### 4. Обновление книги
$ curl -X PUT /api/books/5 -d '{"title":"Алгоритмы: построение и анализ","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":3}'
{"statusCode":200,"isSuccess":true,"result":{"id":5,"title":"Алгоритмы: построение и анализ","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":3,"availableCopies":3},"errorCode":null,"errorMessage":null}

### 5. Поиск книг по автору
$ curl -X GET /api/books/search?author=Martin&genre=IT 
{"statusCode":200,"isSuccess":true,"result":[{"id":1,"title":"Чистый код","author":"Robert Martin","year":2008,"genre":"IT","totalCopies":3,"availableCopies":3},{"id":2,"title":"Чистая архитектура","author":"Robert Martin","year":2017,"genre":"IT","totalCopies":2,"availableCopies":2}],"errorCode":null,"errorMessage":null}

### 6. Создание читателя
$ curl -X POST /api/readers -d '{"firstName":"Дана","lastName":"Нурланова","email":"dana@example.com","age":19}'
{"statusCode":201,"isSuccess":true,"result":{"id":4,"firstName":"Дана","lastName":"Нурланова","email":"dana@example.com","age":19,"isActive":true},"errorCode":null,"errorMessage":null}

### 7. Повторная регистрация Email
$ curl -X POST /api/readers -d '{"firstName":"Дана","lastName":"Копия","email":"dana@example.com","age":19}'
{"statusCode":409,"isSuccess":false,"result":null,"errorCode":"EMAIL_ALREADY_EXISTS","errorMessage":"Читатель с таким Email уже зарегистрирован"}

### 8. Выдача доступной книги
$ curl -X POST /api/loans -d '{"bookId":4,"readerId":1,"days":14}'
{"statusCode":201,"isSuccess":true,"result":{"id":1,"bookId":4,"readerId":1,"borrowedAt":"2026-12-03T20:02:28.642912168+06:00","dueDate":"2026-12-17T20:02:28.642912168+06:00","returnedAt":null,"isReturned":false},"errorCode":null,"errorMessage":null}

### 9. Выдача книги без доступных экземпляров
$ curl -X POST /api/loans -d '{"bookId":4,"readerId":2}'
{"statusCode":409,"isSuccess":false,"result":null,"errorCode":"BOOK_NOT_AVAILABLE","errorMessage":"Нет доступных экземпляров книги"}

### 10. Выдача книги несуществующему читателю
$ curl -X POST /api/loans -d '{"bookId":1,"readerId":999}'
{"statusCode":404,"isSuccess":false,"result":null,"errorCode":"READER_NOT_FOUND","errorMessage":"Читатель не найден"}

### 11. Возврат книги
$ curl -X PUT /api/loans/1/return 
{"statusCode":200,"isSuccess":true,"result":{"id":1,"bookId":4,"readerId":1,"borrowedAt":"2026-12-03T20:02:28.642912168+06:00","dueDate":"2026-12-17T20:02:28.642912168+06:00","returnedAt":"2026-12-03T20:02:28.657209685+06:00","isReturned":true},"errorCode":null,"errorMessage":null}

### 12. Повторный возврат
$ curl -X PUT /api/loans/1/return 
{"statusCode":409,"isSuccess":false,"result":null,"errorCode":"LOAN_ALREADY_RETURNED","errorMessage":"Книга уже возвращена"}

### 13. История выдач читателя
$ curl -X GET /api/readers/1/loans 
{"statusCode":200,"isSuccess":true,"result":[{"id":1,"bookId":4,"readerId":1,"borrowedAt":"2026-12-03T20:02:28.642912168+06:00","dueDate":"2026-12-17T20:02:28.642912168+06:00","returnedAt":"2026-12-03T20:02:28.657209685+06:00","isReturned":true}],"errorCode":null,"errorMessage":null}

### 14. Получение статистики
$ curl -X GET /api/statistics 
{"statusCode":200,"isSuccess":true,"result":{"totalBooks":5,"totalCopies":13,"availableCopies":13,"availabilityPercent":100,"totalReaders":4,"activeLoans":0,"overdueLoans":0,"topBooks":[{"bookId":4,"title":"The Go Programming Language","author":"Alan Donovan","loanCount":1}],"loansByMonth":[{"month":1,"name":"Январь","count":0},{"month":2,"name":"Февраль","count":0},{"month":3,"name":"Март","count":0},{"month":4,"name":"Апрель","count":0},{"month":5,"name":"Май","count":0},{"month":6,"name":"Июнь","count":0},{"month":7,"name":"Июль","count":0},{"month":8,"name":"Август","count":0},{"month":9,"name":"Сентябрь","count":0},{"month":10,"name":"Октябрь","count":0},{"month":11,"name":"Ноябрь","count":0},{"month":12,"name":"Декабрь","count":1}]},"errorCode":null,"errorMessage":null}

### 15. Некорректный JSON / обязательные поля
$ curl -X POST /api/books -d '{"title": "Без автора",'
{"statusCode":400,"isSuccess":false,"result":null,"errorCode":"INVALID_JSON","errorMessage":"Некорректный JSON: unexpected EOF"}

### 15b. Отсутствуют обязательные поля
$ curl -X POST /api/readers -d '{"firstName":"Без email"}'
{"statusCode":400,"isSuccess":false,"result":null,"errorCode":"VALIDATION_ERROR","errorMessage":"Поля firstName и lastName обязательны"}

```
