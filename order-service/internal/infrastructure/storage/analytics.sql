-- Applied transactionally by install-analytics.sql. The API has no migration rights.
DO $$
DECLARE
    reader text := current_setting('setup.reader_password');
    refresher text := current_setting('setup.refresh_password');
BEGIN
    IF length(reader) < 24 OR length(refresher) < 24 OR reader = refresher THEN
        RAISE EXCEPTION 'Set two independent analytics passwords (at least 24 characters)';
    END IF;
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'order_analytics_reader') THEN
        CREATE ROLE order_analytics_reader LOGIN;
    END IF;
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'order_analytics_refresh') THEN
        CREATE ROLE order_analytics_refresh LOGIN;
    END IF;
    EXECUTE format('ALTER ROLE order_analytics_reader PASSWORD %L', reader);
    EXECUTE format('ALTER ROLE order_analytics_refresh PASSWORD %L', refresher);
END $$;

ALTER ROLE order_analytics_reader SET default_transaction_read_only = on;
CREATE SCHEMA IF NOT EXISTS analytics;
REVOKE ALL ON SCHEMA analytics FROM PUBLIC;
GRANT USAGE ON SCHEMA analytics TO order_analytics_reader, order_analytics_refresh;

CREATE OR REPLACE VIEW analytics.order_facts AS
SELECT o.id, o.user_id, o.pickup_point_id, o.created_at, o.completed_at,
       o.total_amount, s.code AS status
FROM public.orders o JOIN public.order_statuses s ON s.id = o.status_id;

CREATE OR REPLACE VIEW analytics.order_lines AS
SELECT i.order_id, i.article, i.variant_id, i.quantity, i.price * i.quantity AS amount
FROM public.order_items i;

CREATE OR REPLACE VIEW analytics.payments AS
SELECT e.order_id, min(e.occurred_at) AS paid_at
FROM public.order_status_events e
JOIN public.order_statuses s ON s.id = e.to_status_id
WHERE s.code = 'PAID'
GROUP BY e.order_id;

-- UTC days, monetary values in kopecks. Cancelled orders also have completed_at.
CREATE MATERIALIZED VIEW IF NOT EXISTS analytics.daily_sales AS
SELECT (completed_at AT TIME ZONE 'UTC')::date AS day,
       count(*) AS orders_count, sum(total_amount) AS revenue_kopecks
FROM analytics.order_facts
WHERE status = 'COMPLETED' AND completed_at IS NOT NULL
GROUP BY 1;
CREATE UNIQUE INDEX IF NOT EXISTS daily_sales_day ON analytics.daily_sales(day);

CREATE TABLE IF NOT EXISTS analytics.refresh_state (
    singleton boolean PRIMARY KEY DEFAULT true CHECK (singleton),
    refreshed_at timestamptz NOT NULL DEFAULT transaction_timestamp()
);
INSERT INTO analytics.refresh_state DEFAULT VALUES ON CONFLICT DO NOTHING;

GRANT SELECT ON analytics.order_facts, analytics.order_lines, analytics.payments,
    analytics.daily_sales, analytics.refresh_state TO order_analytics_reader;
GRANT MAINTAIN ON analytics.daily_sales TO order_analytics_refresh;
GRANT UPDATE (refreshed_at) ON analytics.refresh_state TO order_analytics_refresh;
