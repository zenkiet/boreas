# Configuration

This guide is for the person who runs the Boreas server: installing and
upgrading it, backups, settings, private registries and HTTPS.

Boreas requires Docker, PostgreSQL and a first administrator. Everything else
here is optional.

## Install and upgrade

[Get started](getting-started.md) installs Boreas from source with Compose. Keep
your own changes out of `docker-compose.yaml` so that `git pull` applies
cleanly: put them in `docker-compose.override.yaml` next to it, which Compose
reads automatically. To skip the build, use the published image there:

```yaml
services:
  boreas:
    image: ghcr.io/zenkiet/boreas:latest
```

`latest` moves with each release. To upgrade only when you choose, pin a version
from the [releases page](https://github.com/zenkiet/boreas/releases).

### Upgrade

Back up first. From source, run `git pull`, then `docker compose up --build -d`.
With the published image, run `docker compose pull boreas`, then
`docker compose up -d`.

Database migrations run automatically at startup. Task containers keep running
while Boreas restarts, and their App URLs respond again once it is back.

### Back up

Three things on the server hold state: the database, the `boreas-appdata` volume
with the shared folders, and your `.env` and `apprise/` files.

```bash
docker compose exec -T boreas-db pg_dump -U postgres boreas > boreas.sql
docker run --rm -v boreas-appdata:/data:ro -v "$PWD":/backup alpine \
  tar czf /backup/appdata.tgz -C /data .
```

To restore onto a fresh installation, start only the database
(`docker compose up -d boreas-db`), load the dump with `psql`, unpack the
archive into the volume, then start everything. If you use
[S3 file storage](#file-storage-s3), back up the bucket with your provider's
tools.

## Settings

Boreas reads environment variables at startup. With Compose, put them in `.env`
next to `docker-compose.yaml`, keep that file private, and run
`docker compose up -d` after a change.

Compose passes only the variables listed under the service's `environment:`. To
set others, such as `BOREAS_AI_PLAN_MODEL` or `BOREAS_LOG_LEVEL`, add them under
`environment:` in your override file. If a setting is missing its partner,
Boreas refuses to start and reports what is missing.

### Server and database

| Variable              | Default     | Description                                                                                                                                              |
| --------------------- | ----------- | -------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `BOREAS_PORT`         | `8080`      | The port Boreas listens on                                                                                                                               |
| `BOREAS_LOG_LEVEL`    | `info`      | `debug`, `info`, `warn` or `error`                                                                                                                       |
| `BOREAS_DATABASE_URL` | none        | A full PostgreSQL connection string; overrides the `BOREAS_DB_*` settings                                                                                |
| `BOREAS_DB_*`         | In brackets | `HOST` (`localhost`), `PORT` (`5432`), `USER` (`postgres`), `PASSWORD` (`postgres`), `NAME` (`boreas`), `SSLMODE` (`disable`); Compose sets them for you |

Boreas requires PostgreSQL 16 or later and creates its own tables. Its database
user must be allowed to create the `unaccent` extension.

`BOREAS_ADMIN_USERNAME`, `BOREAS_ADMIN_EMAIL` and `BOREAS_ADMIN_PASSWORD` create
the first administrator while the database has no accounts. Compose fills in
`admin`, `admin@example.com` and a password that is published in this
repository, so always set your own password before the first start.

### Notifications

`BOREAS_NOTIFY_URL` is the Apprise address. Push needs `BOREAS_FCM_PROJECT`, the
Firebase project ID, together with `BOREAS_FCM_KEYFILE`, the path to the
service account key; Compose sets the key path for you. See
[Notifications](notifications.md) for the setup steps.

### Bora

`BOREAS_AI_BASE_URL` and `BOREAS_AI_MODEL` turn [Bora](bora.md) on together;
`BOREAS_AI_API_KEY` is the endpoint's key, which local servers such as Ollama do
not need.

| Variable                   | Default           | Description                                 |
| -------------------------- | ----------------- | ------------------------------------------- |
| `BOREAS_AI_PLAN_MODEL`     | `BOREAS_AI_MODEL` | The model that plans tickets                |
| `BOREAS_SOURCEBOT_URL`     | none              | The Sourcebot server that indexes your code |
| `BOREAS_SOURCEBOT_API_KEY` | none              | Its API key; required with the URL          |

### File storage (S3)

Set `BOREAS_S3_ENDPOINT`, `BOREAS_S3_BUCKET`, `BOREAS_S3_ACCESS_KEY_ID` and
`BOREAS_S3_SECRET_ACCESS_KEY` together to turn on avatars and images in Bora.
`BOREAS_S3_REGION` defaults to `auto`, which Cloudflare R2 takes. Bora's images
go under `bora/` and avatars under `avatars/`: if a lifecycle rule expires old
images, scope it to `bora/`.

### Support chat (Libredesk)

Set `BOREAS_LIBREDESK_URL` to your Libredesk server and `BOREAS_LIBREDESK_INBOX`
to the UUID of a **Live chat** inbox, and add your Boreas address to the inbox's
trusted domains. The directory then shows a live chat.

### Compose settings

The Compose file reads a few variables of its own from the same `.env`: `TZ`,
`RESTART_POLICY`, `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB`,
`POSTGRES_PORT`, `DATA_PATH`, `APPRISE_PATH` and `FCM_KEYFILE_PATH`. Their
defaults are in `docker-compose.yaml`.

Set the PostgreSQL values before the first start, because the database keeps the
password it was created with. To change the password later, change it inside the
database, put the same value in `.env`, and recreate Boreas:

```bash
docker compose exec boreas-db psql -U postgres -c "ALTER USER postgres PASSWORD 'new-password'"
docker compose up -d
```

## Registry credentials

Public images need no credentials. For private images, an administrator stores a
credential under **Settings › Registry credentials** in the team app and selects
it in the project's settings. Boreas supports GitHub Container Registry and
Docker Hub. It never shows a stored token again.

## Behind a reverse proxy with HTTPS

Boreas serves plain HTTP, so put nginx, Caddy or Traefik in front of it for
HTTPS. Give Boreas its own host name, such as `boreas.example.com`, because App
URLs live at the root: `/{project}/{task}/`. With Caddy, this is the whole
configuration:

```text
boreas.example.com {
	reverse_proxy localhost:8080
}
```

Any other proxy must pass event streams through without buffering and forward
`X-Forwarded-For` and `X-Forwarded-Proto`.

Do not let visitors reach port 8080 directly, or they skip HTTPS. If the proxy
runs on the same machine, publish the port on localhost only, in your override
file:

```yaml
services:
  boreas:
    ports: !override
      - '127.0.0.1:8080:8080'
```

## Before exposing the server

- The directory and unlocked App URLs are public.
- Run only trusted images. Tasks share a network and one web origin, and the
  Docker socket gives Boreas control of the host.
- The database is published on port 5432, protected only by `POSTGRES_PASSWORD`.
  To stop publishing it, add `ports: !reset []` under `boreas-db` in your
  override file.
- [Back up](#back-up) regularly.
