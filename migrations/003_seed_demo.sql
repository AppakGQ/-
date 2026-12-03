-- Демо-данные (необязательно). Выполнять на пустой базе после 001_init.sql.
-- psql "$DATABASE_URL" -f migrations/003_seed_demo.sql

INSERT INTO books (title, author, year, genre, total_copies, available_copies) VALUES
    ('Чистый код',                  'Robert Martin', 2008, 'IT',    3, 3),
    ('Чистая архитектура',          'Robert Martin', 2017, 'IT',    2, 2),
    ('Абай жолы',                   'Мухтар Ауэзов', 1942, 'Роман', 4, 4),
    ('The Go Programming Language', 'Alan Donovan',  2015, 'IT',    1, 1);

INSERT INTO readers (first_name, last_name, email, age, is_active) VALUES
    ('Аппак',   'Абдали',   'appak@example.com',   20, TRUE),
    ('Айгерим', 'Сапарова', 'aigerim@example.com', 22, TRUE),
    ('Ерлан',   'Касымов',  'erlan@example.com',   35, FALSE);
