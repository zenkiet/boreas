# Get started

Start Boreas with Docker Compose and run nginx at `/demo/web/`. Use the team
app or a terminal to create the task.

## What you need

- A machine with Git, Docker Engine and the Docker Compose plugin
- Free ports 8080 and 5432
- Bash, `curl` and `jq`, if you follow the terminal steps

Use a machine reserved for trusted staging apps: Boreas controls Docker through
its socket, so it is not a sandbox for untrusted code.

## 1. Start the server

Clone the repository and create a private `.env` file.

```bash
git clone https://github.com/zenkiet/boreas.git
cd boreas
touch .env
chmod 600 .env
```

Open `.env` and replace both placeholders with your own passwords. The first
administrator's password must be 8 to 72 bytes.

```text
BOREAS_ADMIN_PASSWORD=<admin-password>
POSTGRES_PASSWORD=<database-password>
```

Start the server from the same directory.

```bash
docker compose up --build -d
```

Compose reads `.env` every time it runs, so keep the file and keep it private.
The database password takes effect only on the first start; to change it later,
see [Compose settings](configuration.md#compose-settings).

Check that the server is healthy:

```bash
curl -fsS http://localhost:8080/api/v1/health
```

The reply contains `"status":"healthy"`. If it does not, run
`docker compose logs boreas` to see why. Then open <http://localhost:8080>: the
public directory, empty until you create a task.

## 2. Connect the team app

Using a terminal? [Skip to the terminal steps](#terminal).

[Get the team app](help.md). On the last welcome screen, tap **Use a different
server** and enter your server's address. Sign in as `admin` with the
administrator password from `.env`.

A phone needs an address it can reach over HTTPS; see
[Behind a reverse proxy with HTTPS](configuration.md#behind-a-reverse-proxy-with-https).
To try Boreas on one computer first, run the web version of the app next to the
server:

```bash
docker run -d -p 8081:80 ghcr.io/zenkiet/boreas-client
```

Open <http://localhost:8081> and enter `http://localhost:8080` as the server
address.

## 3. Create a project and a task

Choose one of the two methods below. Only administrators can create projects.

### Team app

1. On **Home**, choose **New project** and give it the slug `demo`. The
   slug appears in every App URL in the project and cannot change later.
2. Open the project and choose **New task**. Name it `web` and set **Docker
   image** to `nginx:alpine`. The name becomes part of the App URL and cannot
   change either.

### Terminal

In Bash, enter the administrator password you set in step 1 when prompted.
Keep this shell open to reuse `AUTH` and `JSON` in the CI guide.

```bash
TOKEN=$(
  IFS= read -rs -p 'Admin password: ' password
  printf '%s' "$password" | jq -Rs '{username:"admin", password:.}' | \
    curl -fsS http://localhost:8080/api/v1/auth/login \
      -H 'Content-Type: application/json' --data-binary @- | jq -er .token
)
AUTH="Authorization: Bearer $TOKEN"
JSON='Content-Type: application/json'

curl -fsS -X POST http://localhost:8080/api/v1/projects -H "$AUTH" -H "$JSON" \
  -d '{"slug":"demo","name":"Demo"}'
curl -sS -X POST http://localhost:8080/api/v1/projects/demo/tasks -H "$AUTH" -H "$JSON" \
  -d '{"name":"web","image":"nginx:alpine","port":80}'
```

## 4. Open the App URL

Boreas pulls the image, starts the container and waits up to 20 seconds for its
port to answer. The task then shows as running. If it shows an error instead,
the task tells you why, for example `nothing answered on port 80 within 20s`.

Open <http://localhost:8080/demo/web/>. The nginx welcome page confirms that
your first task is live.

This address is the task's **App URL**, `/{project}/{task}/`, and it stays the
same across deploys. Before you deploy your own app, read
[Make your app work under its App URL](tasks.md#make-your-app-work-under-its-app-url).

> [!WARNING]
> Anyone who can reach the server can open this App URL and the directory. To
> keep a task private,
> [lock it with a password](tasks.md#lock-a-task-with-a-password) or restrict
> network access to the server.

## Next steps

- [Add people](projects-and-people.md) and choose what they can do.
- [Deploy from your pipeline](deploy-from-ci.md), so every build reaches its
  task.
- Set up [HTTPS](configuration.md#behind-a-reverse-proxy-with-https) before you
  share the server. [Configuration](configuration.md) also covers upgrades and
  backups.
