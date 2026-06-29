-- 009_credits.sql
-- Платная модель: 5 бесплатных распознаваний в день, дальше — за кредиты,
-- купленные через Telegram Stars. Кредиты не сгорают (в отличие от дневного
-- free-лимита, который живёт в Redis и сбрасывается сам).
--
-- За НЕудачные распознавания (failed / низкая уверенность) слот не списывается —
-- возвращается в runVision. Так юзер не платит за «бренд не определён».
--
-- purchases — лог покупок. charge_id (telegram_payment_charge_id) UNIQUE
-- обеспечивает идемпотентность: повторный апдейт об одном платеже не начислит
-- кредиты дважды.
--
-- ВАЖНО: на прод накатывать вручную (см. 007_feed.sql). Идемпотентно.

ALTER TABLE users
    ADD COLUMN IF NOT EXISTS credits INT NOT NULL DEFAULT 0;

CREATE TABLE IF NOT EXISTS purchases (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    pack       VARCHAR(32) NOT NULL,
    credits    INT NOT NULL,
    stars      INT NOT NULL,
    charge_id  VARCHAR(128) NOT NULL UNIQUE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_purchases_user ON purchases(user_id, created_at DESC);
