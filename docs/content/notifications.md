# Notifications

Boreas notifies your team when a deploy fails, a task is ready to test or Bora
needs an answer. Notifications appear in the team app, in team chat through
Apprise and as push notifications on phones and in browsers.

## What sends a notification

| Event (`type`)                                                | When                                                                     |
| ------------------------------------------------------------- | ------------------------------------------------------------------------ |
| `deployed`, `deploy_failed`                                   | A deploy succeeded or failed                                             |
| `build_failed`                                                | Your pipeline reported a failed build                                    |
| `container_down`                                              | A container stopped unexpectedly                                         |
| `task_created`                                                | A task was created                                                       |
| `status_changed`                                              | A task's dev status changed                                              |
| `task_assigned`                                               | You were assigned to a task or given access to one                       |
| `spec_asking`, `spec_confirming`, `spec_ready`, `spec_failed` | A ticket plan needs answers, needs confirmation, is ready or has stopped |

Deploying the image a task already runs sends nothing, a failed build notifies
once per run, and a container you stop on purpose does not count as a crash.

## Who receives what

- **Task events** go to administrators, project members and team chat. People
  with access to a single task receive events for that task only.
- **Assignments** go only to the person assigned.
- **Ticket plan updates** go only to the person who started the plan and the
  `member` assignees of its tasks, never to team chat.
- Your own actions in the app appear in your feed already marked as seen and
  never send you a push notification.

## Activity in the team app

**Activity** lists every notification you can see, with filters for failures,
deploys, progress and new tasks. Scripts read the same feed from
`GET /api/v1/notifications`.

## Team chat with Apprise

[Apprise](https://github.com/caronc/apprise-api) forwards notifications to
Slack, ntfy and many other services. Compose already runs it as `boreas-noti`;
you only configure where it sends.

1. Create `apprise/boreas.yml` next to `docker-compose.yaml`:

   ```yaml
   urls:
     - slack://TokenA/TokenB/TokenC/#staging
     - ntfy://ntfy.example.com/boreas
   ```

2. Run `docker compose restart boreas-noti`, and run it again after every
   change to the file.

On Linux, Docker creates `apprise/` as root on the first start, so you may need
`sudo` to write the file. The file contains credentials, so keep it private. A
chat outage never fails a deploy.

## Push to phones and browsers

Push notifications reach the team app through the Boreas push service, so your
server needs no Firebase setup. An administrator enables them once:

1. Ask for a push key; the contact is under
   [Report a problem](help.md#report-a-problem). Each server gets its own key.
2. Add `BOREAS_PUSH_KEY=<your key>` to `.env` and run
   `docker compose up -d boreas`.

A key sends up to 500 notifications at once and 5 a second after that. Without
a key, the team app still registers devices, but your server sends no push.

Each person then turns push on under **Settings › Notifications** in the team
app and chooses what to receive: **Failures and tasks assigned to you** (the
default) or **Everything**.
