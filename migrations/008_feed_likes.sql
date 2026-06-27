-- 008_feed_likes.sql
-- Лайки в ленте находок. Лёгкий крючок вовлечения (один тап) + сигнал вкусов
-- пользователей + социальное доказательство (счётчик). Позже на этих данных
-- можно ранжировать ленту по популярности, а не только по свежести.
--
-- Связь many-to-many (один юзер — один лайк на находку). PRIMARY KEY
-- (query_id, user_id) обеспечивает идемпотентность (повторный лайк не создаёт
-- дубль) и служит индексом для подсчёта лайков по query_id.
--
-- ВАЖНО: на прод накатывать вручную (см. 007_feed.sql). Идемпотентно.

CREATE TABLE IF NOT EXISTS feed_likes (
    query_id   BIGINT NOT NULL REFERENCES queries(id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users(id)   ON DELETE CASCADE,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    PRIMARY KEY (query_id, user_id)
);
