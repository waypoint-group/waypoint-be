default:
    @just --list

install:
    cd backend && go mod download
    cd frontend && bun install --frozen-lockfile

build: build-backend build-frontend

build-backend:
    just --justfile backend/justfile build

build-frontend:
    cd frontend && bun run build

up:
    docker compose -f backend/docker-compose.yaml up -d --wait

down:
    docker compose -f backend/docker-compose.yaml down -v

run: up
    #!/usr/bin/env bash
    set -euo pipefail
    set -m
    cleanup() {
        trap - EXIT INT TERM
        kill -- -"$backend_pid" -"$frontend_pid" 2>/dev/null || true
        wait || true
    }
    just run-backend &
    backend_pid=$!
    just run-frontend &
    frontend_pid=$!
    trap cleanup EXIT
    trap 'exit 130' INT
    trap 'exit 143' TERM
    wait -n "$backend_pid" "$frontend_pid"

run-backend:
    #!/usr/bin/env bash
    set -euo pipefail
    cd backend
    set -a
    source .env
    set +a
    exec go run ./cmd/waypoint serve --migrate

run-frontend:
    cd frontend && bun run dev

test: test-backend test-frontend

test-backend:
    just --justfile backend/justfile test

test-frontend:
    cd frontend && bunx --no-install vitest run

lint: lint-backend lint-frontend

lint-backend:
    just --justfile backend/justfile lint

lint-frontend:
    cd frontend && bun run lint
