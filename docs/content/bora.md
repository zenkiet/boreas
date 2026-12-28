# Bora

Bora is the assistant built into Boreas: it explains why a task is failing,
reads your code through Sourcebot and helps plan tickets. It can suggest
actions, but nothing runs until you approve it.

Try asking **“Why did the last deploy of demo/web fail?”** in
[Chat](#ask-bora).

## Turn Bora on

**For administrators.** To enable Bora, add these settings to `.env` and run
`docker compose up -d`.

- `BOREAS_AI_BASE_URL`: an OpenAI-compatible endpoint that supports streaming
  and tool calling
- `BOREAS_AI_MODEL`: the model to use
- `BOREAS_AI_API_KEY`: the endpoint's key, if it requires one

Anyone with a role in a project can then use Bora for that project, and so can
administrators. Each person can run three answers at a time, and the server runs
up to 20. These limits do not cap your spending, so set a budget with your model
provider.

## Ask Bora

Open **Chat** in the [team app](help.md) (the Bora button on a phone), or tap
**Ask Bora** on a failed task, an Activity entry or a log line. Bora looks at your tasks, builds, activity,
settings, metrics and recent logs, and at code when Sourcebot is connected.

- Answers lead with the conclusion. Bora answers in Vietnamese when your
  question contains Vietnamese accented letters, and in English otherwise.
- Conversations are private to you, including from administrators, and are kept
  until you delete them.
- With [S3 storage](configuration.md#file-storage-s3), you can attach up to four
  images to a question.

## Suggested actions

Bora can suggest an action, such as restarting a task. The action runs only when
you tap it, and it runs with your own permissions, so Bora can never do more
than your [role](projects-and-people.md#project-roles) allows.

Once a turn includes an image, code or a reply from Sourcebot's agent, Bora can
suggest only start, stop and restart for the rest of that turn. This limits what
instructions hidden in code, documents or images can make it do.

## Code through Sourcebot

Connect a self-hosted [Sourcebot](https://www.sourcebot.dev) with
`BOREAS_SOURCEBOT_URL` and `BOREAS_SOURCEBOT_API_KEY`, then create a
[search context](https://docs.sourcebot.dev/docs/features/search/search-contexts)
named after each project's slug. For the project `demo`:

```json
"contexts": {
  "demo": {
    "include": ["github.com/acme/web", "github.com/acme/api"]
  }
}
```

> [!IMPORTANT]
> With Sourcebot connected, Bora serves only projects whose search context
> returns indexed code. A new context can take five minutes to count.

If your pipeline
[sends the deployed commit](deploy-from-ci.md#4-send-the-commit-too), Bora reads
exactly the version the task runs. Bora does not open common secret files, such
as env files and keys, but secrets inside ordinary source files can still reach
the model.

With Sourcebot's paid Ask feature, Bora can also consult Sourcebot's own agent
and the services it connects to, such as Jira or Slack.

> [!WARNING]
> Ask is not limited to the project: anyone who asks Bora can receive anything
> the Sourcebot API key's user can see, and the secret-file block does not apply
> to it. In Sourcebot, set connector write tools to **Blocked** and read tools
> to **Allowed**.

## Plan a ticket

**Plan with Bora** on a task turns a ticket into an
[OpenSpec](https://github.com/Fission-AI/OpenSpec) change for each project, plus
a shared test plan. It does not change code.

1. Paste the ticket and select up to five projects that have a task with the
   same name.
2. Bora reads their code and asks business questions, for up to three rounds.
3. Correct its decisions, then confirm. Bora writes requirements, designs,
   implementation tasks and test cases.
4. Export each project's change as Markdown and hand it to a coding agent.

Only administrators and people who belong to all of its projects can see the
plan. The server works on at most two plans at a time.

## What reaches the AI model

- Environment variable values never reach the model. Recognized passwords, keys
  and tokens in questions, history and tool results are replaced with
  `[redacted]`.
- Logs, notes, code and other external content are treated as data, not as
  instructions.
- **Images are sent as they are, without redaction.** They stay in your S3
  bucket until you delete the conversation.

> [!WARNING]
> Secrets that Bora does not recognize can still reach your model provider.
