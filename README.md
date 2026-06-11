# BaaS App

A self-hosted Backend-as-a-Service platform (Supabase-like) built on:

- **PostgreSQL** + [PostgREST](https://docs.postgrest.org/) — database as REST API
- **Centrifugo** — realtime WebSocket messaging
- **MinIO** — S3-compatible object storage
- **Go control plane** — project provisioning and API keys

## MVP status

| Component | Status |
|-----------|--------|
| Docker Compose stack | Done |
| Control plane (projects, API keys) | Done |
| PostgREST | Wired (infra) |
| MinIO | Wired (infra) |
| Centrifugo | Wired (infra) |
| Traefik gateway | Wired |
| Auth service | Planned |
| Storage API | Planned |
| Studio dashboard | Planned |
| JS SDK | Stub |

## Quick start

### Prerequisites

- Docker Desktop (or Docker Engine + Compose)
- Optional: `make`, `curl`, `jq`

### 1. Start the stack

```bash
cp .env.example .env
docker compose up -d --build
```

On Windows PowerShell:

```powershell
Copy-Item .env.example .env
docker compose up -d --build
```

### 2. Verify health

```bash
curl http://localhost:8080/health
```

### 3. Create a project

```bash
curl -X POST http://localhost:8080/projects \
  -H "Content-Type: application/json" \
  -d '{"name":"My App"}'
```

The response includes `anon` and `service_role` API keys (shown once — store them securely).

### 4. Service URLs

| Service | URL |
|---------|-----|
| Control plane | http://localhost:8080 |
| PostgREST | http://localhost:3000 |
| Gateway (Traefik) | http://localhost |
| REST via gateway | http://localhost/v1/rest |
| Realtime via gateway | http://localhost/v1/realtime |
| MinIO console | http://localhost:9001 |
| Traefik dashboard | http://localhost:8088 |

## Project structure

```
baas-app/
├── docker-compose.yml
├── services/control-plane/   # Go API — projects & provisioning
├── migrations/
│   ├── control/              # Platform schema
│   └── tenant/               # Per-project template SQL
├── deploy/                   # Traefik, Centrifugo configs
└── sdk/js/                   # @baas/sdk (stub)
```

## Next steps

1. Auth service — signup, login, JWT for PostgREST RLS
2. Storage API — MinIO upload/download/presign
3. Centrifugo — connection tokens + PostgreSQL publish
4. Studio — React developer dashboard
5. `@baas/react` — hooks for queries and realtime

## License

TBD
