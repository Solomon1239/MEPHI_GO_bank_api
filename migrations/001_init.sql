-- схема накатывается на каждом старте, все запросы идемпотентные
CREATE EXTENSION IF NOT EXISTS pgcrypto;

CREATE TABLE IF NOT EXISTS users (
    id            BIGSERIAL PRIMARY KEY,
    username      VARCHAR(50)  NOT NULL UNIQUE,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash TEXT         NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);

-- balance держим в numeric, а не float, чтобы не было ошибок округления на деньгах.
-- check не даёт уйти в минус даже если в коде что-то проглядели
CREATE TABLE IF NOT EXISTS accounts (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    number     VARCHAR(20)   NOT NULL UNIQUE,
    balance    NUMERIC(18,2) NOT NULL DEFAULT 0 CHECK (balance >= 0),
    currency   VARCHAR(3)    NOT NULL DEFAULT 'RUB',
    created_at TIMESTAMPTZ   NOT NULL DEFAULT now()
);

-- number_hmac лежит отдельно от шифртекста, по нему можно сверить карту,
-- не расшифровывая PGP
CREATE TABLE IF NOT EXISTS cards (
    id               BIGSERIAL PRIMARY KEY,
    account_id       BIGINT NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    user_id          BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    number_encrypted TEXT   NOT NULL,
    expiry_encrypted TEXT   NOT NULL,
    cvv_hash         TEXT   NOT NULL,
    number_hmac      TEXT   NOT NULL,
    created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- в type пишем тип операции (deposit, withdraw, transfer_in и т.д.),
-- по нему потом считается аналитика
CREATE TABLE IF NOT EXISTS transactions (
    id          BIGSERIAL PRIMARY KEY,
    account_id  BIGINT        NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    amount      NUMERIC(18,2) NOT NULL,
    type        VARCHAR(20)   NOT NULL,
    description TEXT          NOT NULL DEFAULT '',
    created_at  TIMESTAMPTZ   NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS credits (
    id              BIGSERIAL PRIMARY KEY,
    user_id         BIGINT        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    account_id      BIGINT        NOT NULL REFERENCES accounts(id) ON DELETE CASCADE,
    amount          NUMERIC(18,2) NOT NULL CHECK (amount > 0),
    interest_rate   NUMERIC(6,2)  NOT NULL,
    term_months     INT           NOT NULL CHECK (term_months > 0),
    monthly_payment NUMERIC(18,2) NOT NULL,
    created_at      TIMESTAMPTZ   NOT NULL DEFAULT now()
);

-- penalty копит штрафы за просрочку. amount тоже растёт, чтобы в следующий раз
-- списывать уже с учётом штрафа
CREATE TABLE IF NOT EXISTS payment_schedules (
    id             BIGSERIAL PRIMARY KEY,
    credit_id      BIGINT        NOT NULL REFERENCES credits(id) ON DELETE CASCADE,
    payment_number INT           NOT NULL,
    due_date       DATE          NOT NULL,
    amount         NUMERIC(18,2) NOT NULL,
    paid           BOOLEAN       NOT NULL DEFAULT FALSE,
    paid_at        TIMESTAMPTZ,
    penalty        NUMERIC(18,2) NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_accounts_user  ON accounts(user_id);
CREATE INDEX IF NOT EXISTS idx_cards_account  ON cards(account_id);
CREATE INDEX IF NOT EXISTS idx_cards_user     ON cards(user_id);
CREATE INDEX IF NOT EXISTS idx_tx_account     ON transactions(account_id);
CREATE INDEX IF NOT EXISTS idx_sched_credit   ON payment_schedules(credit_id);
-- частичный индекс, шедулер смотрит только неоплаченные платежи
CREATE INDEX IF NOT EXISTS idx_sched_due      ON payment_schedules(due_date) WHERE paid = FALSE;
