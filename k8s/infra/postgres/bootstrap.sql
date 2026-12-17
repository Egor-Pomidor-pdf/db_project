\set ON_ERROR_STOP on
\getenv identity_password IDENTITY_PASSWORD
\getenv orders_password ORDERS_PASSWORD
\getenv logistics_password LOGISTICS_PASSWORD
-- Passwords are supplied by Secret references, never interpolated by a shell.
SELECT format('CREATE ROLE %I LOGIN', name)
FROM (VALUES ('identity_app'), ('orders_app'), ('logistics_app')) AS roles(name)
WHERE NOT EXISTS (SELECT FROM pg_roles WHERE rolname = name)
\gexec
ALTER ROLE identity_app PASSWORD :'identity_password';
ALTER ROLE orders_app PASSWORD :'orders_password';
ALTER ROLE logistics_app PASSWORD :'logistics_password';

SELECT format('CREATE DATABASE %I', name)
FROM (VALUES ('identity_service'), ('orders'), ('logistics')) AS dbs(name)
WHERE NOT EXISTS (SELECT FROM pg_database WHERE datname = name)
\gexec

\connect identity_service
GRANT USAGE, CREATE ON SCHEMA public TO identity_app;
GRANT SELECT, INSERT, UPDATE, DELETE ON ALL TABLES IN SCHEMA public TO identity_app;

\connect logistics
GRANT USAGE, CREATE ON SCHEMA public TO logistics_app;
SET ROLE logistics_app;
\ir logistics.sql
RESET ROLE;

\connect orders
GRANT USAGE, CREATE ON SCHEMA public TO orders_app;
SET ROLE orders_app;
\ir schema.sql
RESET ROLE;
-- Installation of the analytics roles and views requires the cluster administrator.
\ir install-analytics.sql
