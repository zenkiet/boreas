# Deploy from your pipeline

Your CI pipeline builds and pushes the image; Boreas pulls it and runs it in a
task. Boreas never builds your code, and the team app has no deploy button:
every deploy comes from your pipeline.

## Before you start

- Create the [demo/web task](getting-started.md#3-create-a-project-and-a-task).
- Set `AUTH` and `JSON` in a [Bash session](getting-started.md#terminal) as an
  administrator for the setup commands below.
- Set your server address in `BOREAS_URL`. [Step 2](#2-create-an-api-token)
  covers `BOREAS_TOKEN` and [step 3](#3-deploy-the-image-you-built) covers `DIGEST`.

## 1. Give the pipeline its own account

A dedicated CI account gets only the access it needs. As an administrator,
create the account and grant it `operator` on the task:

```bash
CI_ID=$(curl -fsS -X POST http://localhost:8080/api/v1/users -H "$AUTH" -H "$JSON" \
  -d '{"username":"ci-bot","email":"ci@example.com","password":"a-long-random-passphrase"}' | jq -er .user.id)
curl -fsS -X POST http://localhost:8080/api/v1/projects/demo/tasks/web/grants -H "$AUTH" -H "$JSON" \
  -d '{"user_id":"'"$CI_ID"'","role":"operator"}'
```

With `operator` on one task, the pipeline can deploy to that task and report
its builds, but it cannot see the project's other tasks.

## 2. Create an API token

Sign in to the team app as the CI account, open **Settings › API tokens** and
choose **New token**. Save the token as the CI secret `BOREAS_TOKEN`: Boreas
shows it only once. An API token is valid for at most 90 days, so plan to
replace it. Scripts can create one with `POST /api/v1/auth/tokens` instead.

## 3. Deploy the image you built

Set these values in the pipeline before you call the
[deploy endpoint](https://boreas.zenkiet.dev/docs/api-reference/post-projects-project-tasks-name-deploy).

- `BOREAS_URL` is your server address, such as `https://boreas.example.com`.
- `BOREAS_TOKEN` is the CI secret from step 2.
- `DIGEST` is the `sha256:…` value your build tool prints after pushing the image.

Replace `ghcr.io/acme/web` with your own image name.

```bash
curl -fsS -X POST "$BOREAS_URL/api/v1/projects/demo/tasks/web/deploy" \
  -H "Authorization: Bearer $BOREAS_TOKEN" \
  -H 'Content-Type: application/json' \
  -d '{"image":"ghcr.io/acme/web@'"$DIGEST"'"}'
```

Boreas requires a digest because tags such as `:latest` can move.

- A running task restarts with the new image and waits for its port, so allow
  time for the pull. A stopped or failed task stays down until it is started,
  as the [pull request recipe](#a-task-for-every-pull-request) does.
- Sending the same image again does nothing, so retries are safe.
- Private images need a
  [registry credential](configuration.md#registry-credentials) on the project.
- Keep the `-f` in `-fsS`. Without it, a failed deploy looks like a passing
  build.

## 4. Send the commit too

Add `repository` and `revision` so the directory shows the deployed commit and
Bora can read exactly the code the task runs. `repository` is the name
Sourcebot uses, such as `github.com/acme/web`; `revision` is the full commit
hash the image was built from.

In GitHub Actions, after a `docker/build-push-action` step with `id: build`
and `push: true`:

```yaml
- name: Deploy to Boreas
  env:
    BOREAS_URL: ${{ vars.BOREAS_URL }}
    BOREAS_TOKEN: ${{ secrets.BOREAS_TOKEN }}
    DIGEST: ${{ steps.build.outputs.digest }}
    REPOSITORY: github.com/${{ github.repository }}
    REVISION: ${{ github.sha }}
  run: |
    curl -fsS -X POST "$BOREAS_URL/api/v1/projects/demo/tasks/web/deploy" \
      -H "Authorization: Bearer $BOREAS_TOKEN" -H 'Content-Type: application/json' \
      -d '{"image":"ghcr.io/acme/web@'"$DIGEST"'","repository":"'"$REPOSITORY"'","revision":"'"$REVISION"'"}'
```

## 5. Report build progress

Build reports are optional; they let your team follow the build in the
directory and the team app. Use the same API token:

```bash
curl -fsS -X PUT "$BOREAS_URL/api/v1/projects/demo/tasks/web/build" \
  -H "Authorization: Bearer $BOREAS_TOKEN" -H 'Content-Type: application/json' \
  -d '{"state":"running","stage":"Test","progress":40,"url":"https://github.com/acme/web/actions/runs/123"}'
```

`state` is `running`, `success`, `failure` or `canceled`; the other fields are
optional. Send the final state from a step that always runs, so failures are
reported too. A `failure` report notifies the team.

## A task for every pull request

For a fresh environment per pull request, name each task after the pull request
number, such as `pr-42`, and let the pipeline manage it:

1. On every push, check the task with `GET /api/v1/projects/demo/tasks/pr-42`.
   Deploy to it if it exists; otherwise create it with
   `POST /api/v1/projects/demo/tasks`, sending `name`, `image` and `port`.
2. If `task.status` in the reply is not `running`, start the task with
   `PUT .../tasks/pr-42/state` and `{"action":"start"}`. Creating a task
   returns success even if its container fails to start; starting it returns
   an error, so this step fails the pipeline on a broken build.
3. When the pull request is merged or closed, send `DELETE .../tasks/pr-42`.

Creating and deleting tasks requires the `member` role on the project, which
also allows editing every other task in it, so consider a separate project for
pull request environments.

## Troubleshooting

| Status | Usually means                                                                                                                                                   |
| ------ | --------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `401`  | The API token expired or was revoked, or an administrator changed the account                                                                                   |
| `404`  | The task does not exist or the account cannot see it, or Docker reported the image as not found, as it does for a private Docker Hub image without a credential |
| `409`  | The container did not start (the message says why), or a task with that name already exists                                                                     |
| `500`  | Docker could not pull the image for another reason, such as a private GitHub Container Registry image without a credential; the server log says more            |
