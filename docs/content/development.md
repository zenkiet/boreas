# Development

This guide is for contributors who change Boreas itself: running it locally,
where code belongs and the checks to run before a push.

## Run locally

You need Go at the version in [`go.mod`](../../go.mod), Node.js 26, pnpm 12,
Docker Engine with Compose, and [lefthook](https://github.com/evilmartians/lefthook).

Install the Git hooks, start PostgreSQL and build the directory page the server
embeds.

```bash
make hooks
make db
make frontend
```

Run the server with a local administrator account.

```bash
BOREAS_ADMIN_USERNAME=admin \
  BOREAS_ADMIN_EMAIL=admin@localhost \
  BOREAS_ADMIN_PASSWORD=change-me make dev
```

`make dev` runs `go run ./cmd/boreas` and does not read `.env`: if your `.env` sets
`POSTGRES_PASSWORD`, pass the same value as `BOREAS_DB_PASSWORD`. Migrations run
at startup. Creating
a project creates a folder under `/opt/appdata`, so make that directory
writable once:

```bash
sudo mkdir -p /opt/appdata && sudo chown "$USER" /opt/appdata
```

Docker Desktop does not expose container addresses to macOS or Windows, so
there you test tasks end to end with `docker compose up --build -d` instead.

## Where code goes

The layout is clean architecture: dependencies point **transport → service →
core**, and `internal/infra` implements core interfaces. `frontend` is the
public directory, and `docs` holds these guides and the documentation site.
[AGENTS.md](../../AGENTS.md) lists every package and the testing conventions.

## Check your change

```bash
make fmt
make lint
make test
make openapi-check
```

The pre-push hook runs lint, the unit tests and the OpenAPI check when a push
touches Go code, so run them first to avoid a rejected push.

| Command                 | Needs                                                                                                   |
| ----------------------- | ------------------------------------------------------------------------------------------------------- |
| `make test`             | No external services; integration tests skip themselves                                                 |
| `make test-race`        | cgo                                                                                                     |
| `make test-integration` | A scratch PostgreSQL database in `BOREAS_TEST_DATABASE_URL`; unset, the tests write to the dev database |
| `make test-docker`      | A running Docker daemon                                                                                 |

Bora's evaluation, `TestClarifyEval`, calls a real model. Run it before you
change Bora's model or screening prompt; [AGENTS.md](../../AGENTS.md) lists the
variables it needs.

## Contracts, migrations and commits

- After changing routes, DTOs or their field tags, run `make openapi` and
  commit `api/openapi.yaml` with the change. Never edit it by hand: clients
  generate their types from it.
- Persistent changes get a new numbered SQL file in
  `internal/pkg/database/migrations/`. Never rewrite one that has shipped.
- Commits follow Conventional Commits with a type-specific icon; the format is
  in [AGENTS.md](../../AGENTS.md#commit-messages). Cocogitto bumps versions,
  writes `CHANGELOG.md` and tags releases, so never do those by hand.
