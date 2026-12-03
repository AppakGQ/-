#!/usr/bin/env bash
# 15 сценариев защиты (Задание 3). Запуск: сервер на :8080 (с демо-данными), затем bash scripts/scenarios.sh
B=${BASE_URL:-http://localhost:8080}
run() { # $1 №, $2 описание, $3 метод, $4 путь, $5 тело
  echo "### $1. $2"
  echo "\$ curl -X $3 $4 ${5:+-d '$5'}"
  if [ -n "$5" ]; then curl -s -X "$3" "$B$4" -H 'Content-Type: application/json' -d "$5"
  else curl -s -X "$3" "$B$4"; fi
  echo
}
run 1  "Получение списка книг"                  GET  /api/books
run 2  "Создание книги"                         POST /api/books '{"title":"Алгоритмы","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":2}'
run 3  "Получение книги по ID"                  GET  /api/books/5
run 4  "Обновление книги"                       PUT  /api/books/5 '{"title":"Алгоритмы: построение и анализ","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":3}'
run 5  "Поиск книг по автору"                   GET  "/api/books/search?author=Martin&genre=IT"
run 6  "Создание читателя"                      POST /api/readers '{"firstName":"Дана","lastName":"Нурланова","email":"dana@example.com","age":19}'
run 7  "Повторная регистрация Email"            POST /api/readers '{"firstName":"Дана","lastName":"Копия","email":"dana@example.com","age":19}'
run 8  "Выдача доступной книги"                 POST /api/loans '{"bookId":4,"readerId":1,"days":14}'
run 9  "Выдача книги без доступных экземпляров" POST /api/loans '{"bookId":4,"readerId":2}'
run 10 "Выдача книги несуществующему читателю"  POST /api/loans '{"bookId":1,"readerId":999}'
run 11 "Возврат книги"                          PUT  /api/loans/1/return
run 12 "Повторный возврат"                      PUT  /api/loans/1/return
run 13 "История выдач читателя"                 GET  /api/readers/1/loans
run 14 "Получение статистики"                   GET  /api/statistics
run 15 "Некорректный JSON / обязательные поля"  POST /api/books '{"title": "Без автора",'
run 15b "Отсутствуют обязательные поля"         POST /api/readers '{"firstName":"Без email"}'
