-- Per-project template: auth helpers for RLS (applied when provisioning a project schema)
-- Placeholders {{SCHEMA}} are replaced at provision time.

CREATE SCHEMA IF NOT EXISTS {{SCHEMA}};

CREATE OR REPLACE FUNCTION {{SCHEMA}}.uid()
RETURNS UUID
LANGUAGE sql
STABLE
AS $$
  SELECT NULLIF(
    current_setting('request.jwt.claim.sub', true),
    ''
  )::UUID;
$$;

CREATE OR REPLACE FUNCTION {{SCHEMA}}.role()
RETURNS TEXT
LANGUAGE sql
STABLE
AS $$
  SELECT COALESCE(
    current_setting('request.jwt.claim.role', true),
    'anon'
  );
$$;

GRANT USAGE ON SCHEMA {{SCHEMA}} TO anon, authenticated, service_role;
GRANT EXECUTE ON ALL FUNCTIONS IN SCHEMA {{SCHEMA}} TO anon, authenticated, service_role;

ALTER DEFAULT PRIVILEGES IN SCHEMA {{SCHEMA}}
    GRANT SELECT, INSERT, UPDATE, DELETE ON TABLES TO anon, authenticated, service_role;
