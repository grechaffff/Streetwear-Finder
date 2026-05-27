-- 006_feedback_and_metrics.sql
-- Две таблицы для сбора пользовательской обратной связи и общих событий:
--
-- feedback — оценка качества распознавания. Юзер на экране Result жмёт
--   "✓ Распознали правильно" / "✗ Не то", и опционально подсказывает реальный
--   бренд. Эти данные:
--     1) дают внешнюю метрику точности модели (в отличие от self-reported
--        confidence_score от Vision);
--     2) позволяют находить системные провалы (на каких брендах модель часто
--        ошибается);
--     3) копят размеченные данные на будущее (fine-tune, retrieval-augmented).
--
-- metric_events — общий лог продуктовых событий. Сейчас используется для
--   shop_click (на какой магазин ушёл юзер), share_click (нажал на «Поделиться»),
--   feedback_submit. Дальше можно добавлять без миграций — meta JSONB.

CREATE TABLE IF NOT EXISTS feedback (
    id         BIGSERIAL PRIMARY KEY,
    query_id   BIGINT NOT NULL REFERENCES queries(id) ON DELETE CASCADE,
    user_id    BIGINT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    verdict    VARCHAR(20) NOT NULL,        -- 'correct' | 'wrong' | 'unknown'
    real_brand VARCHAR(255),                -- опционально: что юзер указал
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    UNIQUE (query_id, user_id)              -- один фидбек на пару (query, user)
);

CREATE INDEX IF NOT EXISTS idx_feedback_query ON feedback(query_id);
CREATE INDEX IF NOT EXISTS idx_feedback_user  ON feedback(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_feedback_verdict_time ON feedback(verdict, created_at DESC);

CREATE TABLE IF NOT EXISTS metric_events (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT REFERENCES users(id) ON DELETE SET NULL,
    event      VARCHAR(64) NOT NULL,        -- 'shop_click' / 'share_click' / 'feedback_submit' / ...
    target     VARCHAR(128),                -- 'Wildberries' / 'Ozon' / ... для shop_click
    query_id   BIGINT REFERENCES queries(id) ON DELETE SET NULL,
    meta       JSONB NOT NULL DEFAULT '{}',
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_metric_events_event_time ON metric_events(event, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_metric_events_user       ON metric_events(user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_metric_events_target     ON metric_events(target, created_at DESC);
