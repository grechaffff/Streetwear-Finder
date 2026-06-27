-- 007_feed.sql
-- Лента находок (Discovery feed). Показываем обезличенно чужие удачные
-- распознавания, чтобы превратить utility-flow ("зашёл, когда есть фото")
-- в browse-flow ("зашёл полистать") и удерживать юзера дольше одного-двух
-- запросов.
--
-- В ленту запись попадает ТОЛЬКО если выполнены все условия:
--   - confidence_score >= 70           — качество распознавания;
--   - бренд опознан (не "unknown")     — есть что показать и куда кликнуть;
--   - картинка на публичном S3         — отдаётся по http(s), не local://
--                                        и не внутренний minio-хост;
--   - юзер не скрыл её (hidden_from_feed=false).
--
-- Флаг is_public проставляется на этапе сохранения результата
-- (QueryRepository.UpdateResult) — там уже известны и confidence/brand,
-- и финальный image_url. Так лента читается одним дешёвым индексным запросом
-- без джойнов и пересчёта условий на каждый GET /feed.
--
-- ВАЖНО: миграции применяются через docker-entrypoint-initdb.d только при
-- первой инициализации БД. На существующую прод-базу этот файл нужно накатить
-- вручную (psql -f). Все выражения идемпотентны (IF NOT EXISTS), повторный
-- прогон безопасен.

ALTER TABLE queries
    ADD COLUMN IF NOT EXISTS is_public        BOOLEAN NOT NULL DEFAULT FALSE,
    ADD COLUMN IF NOT EXISTS hidden_from_feed BOOLEAN NOT NULL DEFAULT FALSE;

-- Частичный индекс: лента читает только feed-eligible строки, сортировка по
-- свежести. Индекс компактный — в него входят лишь публичные нескрытые записи.
CREATE INDEX IF NOT EXISTS idx_queries_feed
    ON queries (created_at DESC)
    WHERE is_public = TRUE AND hidden_from_feed = FALSE;
