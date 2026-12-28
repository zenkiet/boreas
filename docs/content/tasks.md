# Work with tasks

Each task is one Docker container that runs one image at `/{project}/{task}/` on
your server: its App URL. This guide shows how to make your app work under that
address and what each task setting does.

You change tasks in the [team app](help.md). What you can change depends on your
[role](projects-and-people.md#project-roles).

## Make your app work under its App URL

Boreas serves each task under its own path and strips that path before the
request reaches your container. A request for `/demo/web/assets/app.js` arrives
as `/assets/app.js`.

As a result, an absolute link such as `/assets/app.js` in your HTML points at
the server root, outside the task, and fails. Use one of these approaches:

- **Use relative links**, such as `assets/app.js`.
- **Add `<base href="/">` to your HTML.** Boreas rewrites it to `/demo/web/` in
  the response. It never adds a `<base>` element itself.
- **Read the prefix** from the `BASE_HREF` environment variable or the
  `X-Forwarded-Prefix` request header, both `/demo/web/` in this example.

Boreas also rewrites redirects and cookie paths to match. Keep the trailing
slash: `/demo/web` redirects to `/demo/web/`.

## Container status and dev status

For example, `/demo/web/` can be **Running** and **Blocked** at the same time.
The container serves the page, but a bug is holding up testing.

Boreas sets the **container status**.

| Status     | Meaning                                               |
| ---------- | ----------------------------------------------------- |
| `creating` | Pulling the image and creating the container          |
| `starting` | Waiting up to 20 seconds for the app's port to answer |
| `running`  | Serving at its App URL                                |
| `stopped`  | Not running                                           |
| `error`    | An operation failed; the task shows the reason        |
| `unknown`  | Boreas could not determine the container's state      |

People set the **dev status**: **In progress** (the default), **Blocked** or
**Ready**. Members change it with **Status** on the task. Every change notifies
the team, and deploys never change it.

## Start, stop and change a task

- Starting and stopping a task, and **Pull and restart**, need the `operator`
  role. Restarting pulls the image again, so it picks up a tag that now points
  to a newer image.
- Editing a task, and changing variables on the **Environment** tab, need the
  `member` role. Changing the image, port, variables or shared folders replaces
  the container. A running task starts again with the new settings; a stopped or
  failed task uses them at its next start.
- Anyone who can see a task can read its variables, including viewers.
  [Bora](bora.md) sees only their names.
- A task's name cannot change. To rename a task, delete it and create a new one.
- Running tasks come back after the host reboots. Restarting Boreas itself does
  not affect them.

> [!WARNING]
> A task's description and note are public in the directory. Keep secrets out of
> them. A password hides the note, not the description.

## Lock a task with a password

Edit the task and, under **Access**, turn on **Require a password**. Everyone,
including project members, then needs the password to open the App URL and its
routes. Each browser stays unlocked for 24 hours. The lock protects only the
app: the team app and the API still follow roles.

- Passwords are 8 to 72 bytes. After 10 attempts on a task, Boreas accepts one
  attempt every 30 seconds.
- Setting the password again, even to the same value, signs out every browser.
- The directory still lists the task but hides its note and assignees.
- Webhooks and sign-in callbacks posted from other sites receive `401`, so do
  not lock a task that relies on them.
- All tasks share one browser origin, the server's address, so scripts in one
  task can read another task's pages and storage. A password keeps visitors out;
  it does not isolate tasks from each other.

## Shared folders

A task can mount folders that an administrator prepares, for certificates,
configuration or data that must survive a redeploy. This requires Docker Engine
26 or later.

1. An administrator creates the folder in the `boreas-appdata` volume:

   ```bash
   docker exec boreas mkdir -p /opt/appdata/demo/certs
   ```

2. Edit the task, choose **Mount a folder…**, pick the folder and enter the path
   where the container should see it.

Folders are writable and shared by every task that mounts them. Everything else
in a container is lost when it is replaced.

## Routes to other services

A route forwards a path under the App URL to another service that Boreas can
reach, such as an API on your network. On the task's page, choose **Add
route…**: with the path `/api` and the target `http://10.20.0.15:8080`, a
request for `/demo/web/api/orders` reaches `http://10.20.0.15:8080/orders`. A
task can have up to 20 routes, and they keep working while its container is
stopped.

> [!WARNING]
> A route makes its target public through the App URL, unless the task has a
> password.

## Mobile web apps

For a mobile web app, such as an Ionic or Capacitor build, set **App type** to
**Mobile**. Browsers with a mouse or trackpad then show the app in an iPhone
frame with touch input; phones and tablets open it directly. The frame is a
preview, not a real iPhone.

## Task settings in the API

Automation changes the same settings with
`PATCH /api/v1/projects/{project}/tasks/{name}`, sending only the fields to
change: `image`, `port`, `env`, `labels`, `volumes`, `routes`, `password`,
`form_factor`, `dev_status`, `description` and `note`. Maps and lists are
replaced as a whole, and `"password":""` removes the lock. To start, stop or
restart a task, send `PUT .../tasks/{name}/state` with `{"action":"start"}`,
`"stop"` or `"restart"`.
