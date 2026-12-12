# Waypoint

Waypoint is an open source workspace-based messaging platform.

## Development

- [Frontend](frontend/README.md)
- [Backend](backend/README.md) · [Local setup](backend/docs/development/local-setup.md)

Install Go, Bun, Docker Compose, and `just`. Run `just install`, then copy `backend/.env.example` to `backend/.env` and `frontend/.env.example` to `frontend/.env.local` and fill in their values. Follow the local setup guide for Keycloak credentials; set the frontend `BACKEND_URL` to `http://localhost:8080`.

Run commands from this directory:

| Command      | Purpose                                                                     |
| ------------ | --------------------------------------------------------------------------- |
| `just run`   | Start database/auth dependencies, then run both apps; Ctrl-C stops the apps |
| `just build` | Build both apps                                                             |
| `just test`  | Run backend unit/integration tests and frontend Storybook browser tests     |
| `just lint`  | Lint both apps                                                              |

Use `just --list` for individual app commands.
