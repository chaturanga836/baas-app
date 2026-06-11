.PHONY: up down logs migrate ps health create-project

up:
	docker compose --env-file .env.example up -d --build

down:
	docker compose down

logs:
	docker compose logs -f

ps:
	docker compose ps

migrate:
	docker compose exec -T postgres psql -U baas -d baas -f /docker-entrypoint-initdb.d/001_init.sql

health:
	curl -s http://localhost:8080/health | jq .

create-project:
	curl -s -X POST http://localhost:8080/projects \
		-H "Content-Type: application/json" \
		-d '{"name":"Demo App"}' | jq .
