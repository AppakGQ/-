-- Library Management API — структура базы данных (PostgreSQL 13+)
-- Запуск: psql "$DATABASE_URL" -f migrations/001_init.sql
-- Скрипт идемпотентен (IF NOT EXISTS), его можно выполнять повторно.

BEGIN;

CREATE TABLE IF NOT EXISTS books (
    id               SERIAL       PRIMARY KEY,
    title            VARCHAR(255) NOT NULL CHECK (length(trim(title)) > 0),
    author           VARCHAR(255) NOT NULL CHECK (length(trim(author)) > 0),
    year             INTEGER      NOT NULL CHECK (year BETWEEN 1450 AND 2100),
    genre            VARCHAR(100) NOT NULL CHECK (length(trim(genre)) > 0),
    total_copies     INTEGER      NOT NULL CHECK (total_copies >= 1),
    available_copies INTEGER      NOT NULL,
    -- защитная сетка: доступных экземпляров не может быть меньше 0 или больше общего числа
    CONSTRAINT books_available_range CHECK (available_copies BETWEEN 0 AND total_copies)
);

CREATE TABLE IF NOT EXISTS readers (
    id         SERIAL       PRIMARY KEY,
    first_name VARCHAR(100) NOT NULL CHECK (length(trim(first_name)) > 0),
    last_name  VARCHAR(100) NOT NULL CHECK (length(trim(last_name)) > 0),
    email      VARCHAR(255) NOT NULL,
    age        INTEGER      NOT NULL CHECK (age BETWEEN 6 AND 120),
    is_active  BOOLEAN      NOT NULL DEFAULT TRUE,
    CONSTRAINT readers_email_unique UNIQUE (email)
);

CREATE TABLE IF NOT EXISTS loans (
    id          SERIAL      PRIMARY KEY,
    book_id     INTEGER     NOT NULL REFERENCES books (id)   ON DELETE CASCADE,
    reader_id   INTEGER     NOT NULL REFERENCES readers (id) ON DELETE CASCADE,
    borrowed_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    due_date    TIMESTAMPTZ NOT NULL,
    returned_at TIMESTAMPTZ NULL,
    is_returned BOOLEAN     NOT NULL DEFAULT FALSE,
    CONSTRAINT loans_due_after_borrow CHECK (due_date > borrowed_at),
    CONSTRAINT loans_returned_consistent CHECK (is_returned = (returned_at IS NOT NULL))
);

CREATE INDEX IF NOT EXISTS idx_loans_reader_active ON loans (reader_id) WHERE NOT is_returned;
CREATE INDEX IF NOT EXISTS idx_loans_book_active   ON loans (book_id)   WHERE NOT is_returned;
CREATE INDEX IF NOT EXISTS idx_books_author        ON books (lower(author));

CREATE TABLE IF NOT EXISTS users (
    id            SERIAL       PRIMARY KEY,
    username      VARCHAR(50)  NOT NULL,
    email         VARCHAR(255) NOT NULL,
    password_hash VARCHAR(255) NOT NULL,          -- только bcrypt-хеш, открытый пароль не хранится
    role          VARCHAR(10)  NOT NULL DEFAULT 'USER' CHECK (role IN ('USER', 'ADMIN')),
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now(),
    CONSTRAINT users_username_unique UNIQUE (username),
    CONSTRAINT users_email_unique    UNIQUE (email)
);

COMMIT;
