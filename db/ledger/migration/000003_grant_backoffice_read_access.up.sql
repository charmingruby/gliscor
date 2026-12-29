DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'backoffice') THEN
        CREATE ROLE backoffice LOGIN PASSWORD 'backoffice';
    END IF;
END;
$$;

GRANT USAGE ON SCHEMA public TO backoffice;
GRANT SELECT ON ALL TABLES IN SCHEMA public TO backoffice;
ALTER DEFAULT PRIVILEGES IN SCHEMA public GRANT SELECT ON TABLES TO backoffice;
