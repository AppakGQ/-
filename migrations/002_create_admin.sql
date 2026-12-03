-- Создание администратора (защищённый административный механизм — выполняется
-- вручную владельцем БД, публичный endpoint регистрации выдаёт только роль USER).
--
-- Вариант А: готовый администратор.
--   email:    admin@library.kz
--   пароль:   Admin12345        ← ДЕМО-пароль, смените его в реальной среде!
--   В БД хранится только bcrypt-хеш (cost 10), открытого пароля в базе нет.
INSERT INTO users (username, email, password_hash, role)
VALUES ('admin', 'admin@library.kz',
        '$2a$10$wlEwY1JZQnvbKXh7LiUU6esHBnXaofTuCzytM2f9v/BBzkH94WYTy', 'ADMIN')
ON CONFLICT (email) DO UPDATE SET role = 'ADMIN';

-- Вариант Б: повысить уже зарегистрированного через /api/auth/register пользователя:
-- UPDATE users SET role = 'ADMIN' WHERE email = 'your@email.com';
