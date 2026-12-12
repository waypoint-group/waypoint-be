# Developer guide

## Prerequisites

- Go 1.27.1, as declared in `go.mod`.
- Docker with Compose for the local database and Keycloak, and for integration tests (which use Testcontainers).
- `just` for the repository shortcuts.
- `sqlc` to regenerate database access code after editing query or schema source. `golangci-lint` v2 is required for `just fmt`, `just lint`, and `just check`.

For a running local stack and manual token workflow, see [local setup](local-setup.md). For frontend client configuration and social-login callbacks, see [frontend authentication](../frontend/auth.md).

## Common commands

Run these from `backend/` (`cd backend` from the repository root):

| Command                        | Purpose                                                              |
| ------------------------------ | -------------------------------------------------------------------- |
| `just run serve --migrate ...` | Run the API through the CLI; pass server and JWT flags after `serve` |
| `just run migrate`             | Apply pending migrations                                             |
| `just build`                   | Build `./build/waypoint`                                             |
| `just test-unit`               | Run all packages without the integration build tag                   |
| `just test`                    | Run with `-tags integration`; requires Docker                        |
| `just vet`                     | Run `go vet ./...`                                                   |
| `just fmt`                     | Run `golangci-lint fmt ./...` using gofmt and golines                |
| `just lint`                    | Run golangci-lint                                                    |
| `just check`                   | Run format, vet, and integration tests                               |

## Tests

Unit tests live beside the packages they exercise. Integration tests are under `tests/integration` and have the `integration` build tag. Their `TestMain` starts one PostgreSQL and one Keycloak container; each Waypoint fixture gets its own database in the shared PostgreSQL container. Docker must be running and able to pull the images.

Run one integration test with, for example, `go test -tags integration ./tests/integration -run TestHealth` (replace the test name with one present in the package). Tests use a separate test realm in `tests/testlib/testdata/waypoint-test-realm.json`; local Compose realm settings are imported from [waypoint-dev-realm.json](../../tests/testlib/testdata/waypoint-dev-realm.json).

## Change workflow

1. Read the relevant package and its tests before changing behavior.
2. If the database contract changes, update SQL migrations and `db/queries`, then regenerate `internal/db/sqlc` with `sqlc generate`.
3. Register Gin routes explicitly in `internal/waypoint/router.go`. Keep HTTP parsing/serialization in `internal/httpx`, public error statuses/messages alongside each domain's error declarations via `domainerr.DomainError`, application orchestration in typed handlers, and business rules in services. Edit schemas in `api/openapi.yaml`, run `just generate-api`, and commit `internal/api/types.gen.go`; run `just check-api` to detect generation drift and validate routes. Path bindings remain handwritten in `internal/api/params.go`. Persistence operations remain in generated queries wrapped by `internal/db`.
4. Add or update tests at the layer where the behavior is observable. Integration tests cover PostgreSQL and real token validation.
5. Run the narrowest useful check, then `just check` when the full Docker-backed suite is available.

Generated files in `internal/db/sqlc` come from `db/queries`, `db/migrations`, and `sqlc.yaml`. Edit those inputs rather than hand-editing generated query code.
