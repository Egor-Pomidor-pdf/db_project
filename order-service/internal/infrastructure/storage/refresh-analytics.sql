BEGIN;
SET LOCAL lock_timeout = '5s';
SET LOCAL statement_timeout = '2min';
REFRESH MATERIALIZED VIEW CONCURRENTLY analytics.daily_sales;
UPDATE analytics.refresh_state SET refreshed_at = transaction_timestamp();
COMMIT;
