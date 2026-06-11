-- Control plane schema for BaaS platform
CREATE SCHEMA IF NOT EXISTS baas;

CREATE EXTENSION IF NOT EXISTS "pgcrypto";

-- Platform operators (Studio login — expanded in auth phase)
CREATE TABLE baas.organizations (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name        TEXT NOT NULL,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE baas.projects (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    organization_id UUID NOT NULL REFERENCES baas.organizations(id) ON DELETE CASCADE,
    name            TEXT NOT NULL,
    slug            TEXT NOT NULL UNIQUE,
    db_schema       TEXT NOT NULL UNIQUE,
    status          TEXT NOT NULL DEFAULT 'active' CHECK (status IN ('active', 'suspended', 'deleted')),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE baas.api_keys (
    id          UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    project_id  UUID NOT NULL REFERENCES baas.projects(id) ON DELETE CASCADE,
    name        TEXT NOT NULL,
    key_hash    TEXT NOT NULL,
    key_prefix  TEXT NOT NULL,
    role        TEXT NOT NULL CHECK (role IN ('anon', 'service_role')),
    created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (project_id, role)
);

CREATE TABLE baas.project_secrets (
    project_id      UUID PRIMARY KEY REFERENCES baas.projects(id) ON DELETE CASCADE,
    jwt_secret      TEXT NOT NULL,
    minio_bucket    TEXT NOT NULL,
    centrifugo_ns   TEXT NOT NULL,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX idx_projects_org ON baas.projects(organization_id);
CREATE INDEX idx_api_keys_project ON baas.api_keys(project_id);

-- Default organization for self-hosted single-tenant MVP
INSERT INTO baas.organizations (id, name)
VALUES ('00000000-0000-0000-0000-000000000001', 'Default')
ON CONFLICT DO NOTHING;

-- PostgREST roles (used by tenant schemas)
DO $$
BEGIN
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'anon') THEN
        CREATE ROLE anon NOLOGIN;
    END IF;
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'authenticated') THEN
        CREATE ROLE authenticated NOLOGIN;
    END IF;
    IF NOT EXISTS (SELECT FROM pg_roles WHERE rolname = 'service_role') THEN
        CREATE ROLE service_role NOLOGIN BYPASSRLS;
    END IF;
END
$$;

GRANT USAGE ON SCHEMA baas TO anon, authenticated, service_role;
GRANT SELECT ON ALL TABLES IN SCHEMA baas TO service_role;
