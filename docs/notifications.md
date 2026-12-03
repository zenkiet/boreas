# Notifications

Boreas tells the team when a build fails, a task is ready for testing or a plan
needs input. Updates appear in the app feed, team chat through Apprise, or as
push notifications on phones and in browsers.

The feed works without external services; chat and push need administrator
setup. API examples use [AUTH and JSON](getting-started.md#3-sign-in).

## What sends a notification

| Event (`type`) | Severity (`status`) | Meaning |
| -------------- | ------------------- | ------- |
| `deployed` | `success` | Deployment succeeded |
| `deploy_failed` | `failure` | Deployment failed |
| `task_created` | `info` | Task created |
| `task_assigned` | `info` | Task assigned to you |
| `status_changed` | `info` | Development status changed |
| `build_failed` | `failure` | Build failed; includes the reported stage |
| `container_down` | `failure` | Container exited unexpectedly |
| `spec_asking` | `info` | Bora needs answers from the team |
| `spec_confirming` | `info` | Bora has decisions to confirm |
| `spec_ready` | `success` | Ticket plan and tests are ready |
| `spec_failed` | `failure` | Planning stopped: manual stop, model failure or server restart |

Messages name the project and task or ticket. Deploy times use server `TZ`.
Feed integrations should use `type` and `project` (slug), not display text.

Deploying the same image again sends nothing unless the container still needs replacement.
Build failures notify once per run. Unexpected container exits mark the task
`error` and notify once; deliberate Docker stops or kills do not.

## Who receives what

- Task updates reach administrators, project members and team channels.
  [Task grants](projects-and-people.md#access-to-a-single-task) cover only that task.
- Assignments reach only the assignee, not administrators or team channels.
  Self-assignment sends nothing.
- Plan updates (`spec_*`) are private to the starter and ticket-task assignees
  with the `member` role who can view the whole plan. They never go to team
  channels. Stop messages identify the step and, for manual stops, the person.

## The feed

Read the feed newest first, globally or by project:

```bash
curl -H "$AUTH" 'http://localhost:8080/api/v1/notifications?limit=20'
curl -H "$AUTH" 'http://localhost:8080/api/v1/projects/demo/notifications'
```

Pages default to 50 entries (maximum `limit`: 200). Pass the last ID as `before`
to continue. Entries include `actor` when known and `spec_id` for plan updates.

Seen state is personal. Your signed-in actions are marked seen for you without
pushing to your devices. Mark seen or unseen:

```bash
curl -X POST -H "$AUTH" -H "$JSON" -d '{"ids":["<id>"]}' \
  http://localhost:8080/api/v1/notifications/seen
curl -X DELETE -H "$AUTH" http://localhost:8080/api/v1/projects/demo/notifications/<id>/seen
```

Marking an entry seen twice has no extra effect; inaccessible IDs are skipped.

## Team channels with Apprise

[Apprise](https://github.com/caronc/apprise-api) forwards to Slack, ntfy and other
services. Compose runs `boreas-noti` without a published port.

1. Create `apprise/boreas.yml` beside `docker-compose.yaml`:

   ```yaml
   urls:
     - slack://TokenA/TokenB/TokenC/#staging
     - ntfy://ntfy.example.com/boreas
   ```

2. Run `docker compose restart boreas-noti` after each change.

Without this file, nothing is forwarded. Keep its credentials private;
`apprise/` is Git-ignored.

`BOREAS_NOTIFY_URL` defaults in Compose to `http://boreas-noti:8000/notify`;
Boreas appends `/boreas`. Delivery failures are logged without failing deploys
or preventing feed recording.

## Push to browsers and phones

Push reaches the app through the Boreas push service, so your server needs no
Firebase setup. Administrators enable it once; users then subscribe through the
app:

1. Ask for a push key; the contact is on the help page your server publishes at
   `/legal/help`. Each server gets its own key.
2. Set `BOREAS_PUSH_KEY` to that key and recreate the Boreas service
   (`docker compose up -d boreas`).

A key sends up to 500 notifications at once and 5 a second after that. Without
a key, the app still registers devices, but your server sends no push. Each
subscription chooses `events`:

- `important` (default): failures and all updates addressed directly to its
  owner, including assignments and plan updates.
- `all`: every notification its owner can see.

Neither setting pushes the actor's own actions. Disabling an account stops
pushes; deleting it removes subscriptions. Re-registering a token transfers it
to the signed-in user and updates its preference. Users remove only their own
tokens. Invalidated tokens are pruned; other delivery failures are logged.
Push bodies are truncated to 1,000 characters; the feed keeps the full text.

Custom clients register Firebase SDK tokens, or remove them:

```bash
curl -X POST -H "$AUTH" -H "$JSON" \
  -d '{"token":"<FCM registration token>","events":"important"}' \
  http://localhost:8080/api/v1/push/subscriptions
curl -X DELETE -H "$AUTH" "http://localhost:8080/api/v1/push/subscriptions/<FCM registration token>"
```
