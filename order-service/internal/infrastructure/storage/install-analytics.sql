-- Run with psql as the orders database owner, never as the HTTP reader.
\set ON_ERROR_STOP on
\getenv reader_password ORDER_ANALYTICS_PASSWORD
\getenv refresh_password ORDER_REFRESH_PASSWORD
BEGIN;
SELECT pg_advisory_xact_lock(6810051);
\ir schema.sql
SELECT set_config('setup.reader_password', :'reader_password', true) AS reader,
       set_config('setup.refresh_password', :'refresh_password', true) AS refresher
\gset
\ir analytics.sql
COMMIT;
\ir analytics-indexes.sql
