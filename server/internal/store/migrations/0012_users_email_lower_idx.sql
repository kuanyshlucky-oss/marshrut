-- Вход ищет логин и без учёта регистра (старые аккаунты с заглавными буквами в логине)
CREATE INDEX IF NOT EXISTS users_email_lower_idx ON users (lower(email));
