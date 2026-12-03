#!/usr/bin/env bash
# 20 сценариев защиты (Задание 4).
# Подготовка: БД создана, выполнены migrations/001_init.sql, 002_create_admin.sql, 003_seed_demo.sql,
# сервер запущен (go run ./cmd/server). Затем: bash scripts/scenarios.sh
# Для сценария 15 скрипт попросит перезапустить сервер (или выполнит $RESTART_CMD).
B=${BASE_URL:-http://localhost:8080}
SUF=$(date +%s)   # уникальный суффикс, чтобы скрипт можно было запускать повторно

req() { # метод путь [токен] [тело]
  local args=(-s -X "$1" "$B$2")
  [ -n "$3" ] && args+=(-H "Authorization: Bearer $3")
  [ -n "$4" ] && args+=(-H 'Content-Type: application/json' -d "$4")
  curl "${args[@]}"
}
show() { echo; echo "### $1"; }
field() { python3 -c "import sys,json;d=json.load(sys.stdin);print(eval('d'+sys.argv[1]))" "$1"; }

show "1. Проверка работоспособности сервера (200)";          req GET /api/health
show "2. Проверка подключения к PostgreSQL (200)";           req GET /api/health/db
show "3. Регистрация нового пользователя (201)"
req POST /api/auth/register "" "{\"username\":\"student$SUF\",\"email\":\"student$SUF@example.com\",\"password\":\"Student123\"}"
show "4. Повторная регистрация Email (409)"
req POST /api/auth/register "" "{\"username\":\"copy$SUF\",\"email\":\"student$SUF@example.com\",\"password\":\"Student123\"}"
show "5. Авторизация с корректными данными (200, JWT)"
LOGIN=$(req POST /api/auth/login "" "{\"email\":\"student$SUF@example.com\",\"password\":\"Student123\"}"); echo "$LOGIN"
USER_TOKEN=$(echo "$LOGIN" | field "['result']['accessToken']")
ADMIN_TOKEN=$(req POST /api/auth/login "" '{"email":"admin@library.kz","password":"Admin12345"}' | field "['result']['accessToken']")
show "6. Авторизация с неверным паролем (401)"
req POST /api/auth/login "" "{\"email\":\"student$SUF@example.com\",\"password\":\"wrong-pass\"}"
show "7. Защищённый API без токена (401)";                    req GET /api/books
show "8. Некорректный JWT (401)";                             req GET /api/books "not.a.jwt"
show "9. Просроченный JWT (401)"
EXPIRED=$(go run ./cmd/jwtgen -uid 1 -role ADMIN -ttl -1m 2>/dev/null); req GET /api/books "$EXPIRED"
show "10. Список книг с ролью USER (200)";                    req GET /api/books "$USER_TOKEN"
show "11. Создание книги с ролью USER (403)"
req POST /api/books "$USER_TOKEN" '{"title":"Запрещено","author":"User","year":2020,"genre":"IT","totalCopies":1}'
show "12. Создание книги с ролью ADMIN (201)"
NEW=$(req POST /api/books "$ADMIN_TOKEN" '{"title":"Алгоритмы","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":2}'); echo "$NEW"
BOOK_ID=$(echo "$NEW" | field "['result']['id']")
show "13. Получение книги из PostgreSQL (200)";               req GET /api/books/$BOOK_ID "$USER_TOKEN"
show "14. Обновление и удаление книги (200, 200)"
req PUT /api/books/$BOOK_ID "$ADMIN_TOKEN" '{"title":"Алгоритмы: построение и анализ","author":"Thomas Cormen","year":2009,"genre":"IT","totalCopies":3}'; echo
req DELETE /api/books/$BOOK_ID "$ADMIN_TOKEN"
show "15. Сохранность данных после перезапуска"
KEEP=$(req POST /api/books "$ADMIN_TOKEN" "{\"title\":\"Persistent $SUF\",\"author\":\"Restart Test\",\"year\":2024,\"genre\":\"IT\",\"totalCopies\":1}" | field "['result']['id']")
echo "создана книга id=$KEEP, перезапуск сервера…"
if [ -n "$RESTART_CMD" ]; then eval "$RESTART_CMD"; else read -rp "Перезапустите сервер и нажмите Enter "; fi
req GET /api/books/$KEEP "$ADMIN_TOKEN"
show "16. Выдача книги с использованием транзакции (201)"
R1=$(req POST /api/readers "$ADMIN_TOKEN" "{\"firstName\":\"Дана\",\"lastName\":\"Нурланова\",\"email\":\"dana$SUF@example.com\",\"age\":19}" | field "['result']['id']")
LAST=$(req POST /api/books "$ADMIN_TOKEN" "{\"title\":\"Последний экземпляр $SUF\",\"author\":\"Demo\",\"year\":2020,\"genre\":\"IT\",\"totalCopies\":2}" | field "['result']['id']")
req POST /api/loans "$ADMIN_TOKEN" "{\"bookId\":$LAST,\"readerId\":$R1,\"days\":14}"
show "17. Ошибка выдачи и проверка ROLLBACK (409, данные не изменились)"
OFF=$(req POST /api/readers "$ADMIN_TOKEN" "{\"firstName\":\"Неактивный\",\"lastName\":\"Читатель\",\"email\":\"off$SUF@example.com\",\"age\":30,\"isActive\":false}" | field "['result']['id']")
echo "до:    $(req GET /api/books/$LAST "$ADMIN_TOKEN" | field "['result']['availableCopies']") доступно, активных выдач: $(req GET /api/loans/active "$ADMIN_TOKEN" | field "['result'].__len__()")"
req POST /api/loans "$ADMIN_TOKEN" "{\"bookId\":$LAST,\"readerId\":$OFF}"; echo
echo "после: $(req GET /api/books/$LAST "$ADMIN_TOKEN" | field "['result']['availableCopies']") доступно, активных выдач: $(req GET /api/loans/active "$ADMIN_TOKEN" | field "['result'].__len__()")"
show "18. Одновременная выдача последнего экземпляра (одна 201, остальные 409)"
R2=$(req POST /api/readers "$ADMIN_TOKEN" "{\"firstName\":\"Арман\",\"lastName\":\"Серик\",\"email\":\"arman$SUF@example.com\",\"age\":21}" | field "['result']['id']")
R3=$(req POST /api/readers "$ADMIN_TOKEN" "{\"firstName\":\"Мадина\",\"lastName\":\"Ким\",\"email\":\"madina$SUF@example.com\",\"age\":23}" | field "['result']['id']")
for r in $R1 $R2 $R3; do
  ( req POST /api/loans "$ADMIN_TOKEN" "{\"bookId\":$LAST,\"readerId\":$r}" | field "['statusCode'], d['errorCode']" ) &
done; wait
echo "availableCopies: $(req GET /api/books/$LAST "$ADMIN_TOKEN" | field "['result']['availableCopies']")"
show "19. Попытка SQL-инъекции через параметры (200, пустой результат, таблица цела)"
curl -s -G "$B/api/books/search" -H "Authorization: Bearer $USER_TOKEN" --data-urlencode "title=' OR '1'='1"; echo
curl -s -G "$B/api/books/search" -H "Authorization: Bearer $USER_TOKEN" --data-urlencode "author='; DROP TABLE books; --"; echo
echo "книг в таблице после атаки: $(req GET /api/books "$USER_TOKEN" | field "['result'].__len__()")"
show "20. Статистика из PostgreSQL (200)";                    req GET /api/statistics "$ADMIN_TOKEN"
echo
