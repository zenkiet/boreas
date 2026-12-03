# Boreas documentation

Boreas gives every task its own test environment with a stable URL, so your
team can test several changes at the same time instead of sharing one staging
server.

For example, a checkout fix tracked as `wo-718` in the `shop` project runs at
`https://boreas.example.com/shop/wo-718/`. Your pipeline deploys each new build
to that App URL, and testers open it when the task is marked ready.

## Key concepts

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

> [!IMPORTANT]
> The directory and every App URL are public to anyone who can reach the
> server. Accounts and roles protect management, not the apps themselves. See
> [Who sees what](projects-and-people.md#who-sees-what).

## Choose a guide

| Goal                                              | Guide                                          |
| ------------------------------------------------- | ---------------------------------------------- |
| Install Boreas and run your first task            | [Get started](getting-started.md)              |
| Get the team app and sign in                      | [Team app](help.md)                            |
| Run, change or lock a task                        | [Work with tasks](tasks.md)                    |
| Add people and choose what they can do            | [Projects and people](projects-and-people.md)  |
| Receive alerts in the app, in chat or as push     | [Notifications](notifications.md)              |
| Ask about logs, builds or code, and plan tickets  | [Bora](bora.md)                                |
| Deploy builds from CI                             | [Deploy from your pipeline](deploy-from-ci.md) |
| Automate Boreas or build your own client          | [API](api.md)                                  |
| Install, upgrade, back up or configure the server | [Configuration](configuration.md)              |
| Contribute to Boreas                              | [Development](development.md)                  |
