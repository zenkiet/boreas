# Boreas documentation

Boreas gives each task its own Docker container and a test link that stays the
same across builds.

## Choose a guide

- [Run your first task](getting-started.md) Start Boreas with Docker Compose and open a test page.
- [Join your team](help.md) Get the app and sign in to an existing server.
- [Deploy from CI](deploy-from-ci.md) Send a build to a task from your pipeline.

[All guides](#all-guides)

## Key concepts

The `web` task in project `demo` lives at `https://boreas.example.com/demo/web/`.
The link stays the same when the pipeline deploys a new image.

> [!IMPORTANT]
> The directory and every App URL are public to anyone who can reach the
> server. Accounts and roles protect management, not the apps themselves. See
> [Who sees what](projects-and-people.md#who-sees-what).

| Term       | Meaning                                                      |
| ---------- | ------------------------------------------------------------ |
| Project    | A group of tasks, usually one product or repository          |
| Task       | One test environment: a Docker container that runs one image |
| App URL    | The task's address, `/{project}/{task}/` on your server      |
| Dev status | Where the work stands: in progress, blocked or ready to test |

Boreas runs images; it does not build them. Your pipeline builds an image and
tells Boreas to run it.

## Where you use Boreas

- **The directory** is your server's home page. It lists every task with its
  status and App URL, and needs no account.
- **The [team app](help.md)**, for Android, iPhone and the web, is where your
  team creates tasks, changes their settings, reads logs and talks to Bora.
- **The [API](api.md)** is how your pipeline
  [deploys](deploy-from-ci.md) and how scripts automate everything else.

## All guides

| Goal                                              | Guide                                          |
| ------------------------------------------------- | ---------------------------------------------- |
| Install Boreas and run your first task            | [Get started](getting-started.md)              |
| Get the team app and sign in                      | [Team app](help.md)                            |
| Run, change or lock a task                        | [Work with tasks](tasks.md)                    |
| Add people and choose what they can do            | [Projects and people](projects-and-people.md)  |
| Receive alerts in the app, in chat or as push     | [Notifications](notifications.md)              |
| Ask about logs, builds or code, and plan tickets  | [Bora](bora.md)                                |
| Deploy builds from CI                             | [Deploy from your pipeline](deploy-from-ci.md) |
| Automate Boreas or build your own client          | [API guide](api.md)                            |
| Install, upgrade, back up or configure the server | [Configuration](configuration.md)              |
| Contribute to Boreas                              | [Development](development.md)                  |
