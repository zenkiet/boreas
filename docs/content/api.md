# API guide

Authenticate a script, handle HTTP errors and follow live streams from Boreas.

For automated deploys, start with
[Deploy from your pipeline](deploy-from-ci.md). All API paths start with
`/api/v1`; the paths below omit it.

## API reference

Every server documents itself: open `/api/v1/docs` to browse each route and send
test requests, or fetch the OpenAPI document from `/api/v1/openapi.json`. The
same contract is committed as [`api/openapi.yaml`](../../api/openapi.yaml), and
the [API reference](https://boreas.zenkiet.dev/docs/api-reference) on the
documentation site is generated from it.

## Authentication

Protected routes require an `Authorization: Bearer <token>` header. Boreas
issues two kinds of token:

| Kind          | Used by                                  | Lifetime                              |
| ------------- | ---------------------------------------- | ------------------------------------- |
| Sign-in token | People, from `POST /auth/login`          | 30 days, renewed while in use         |
| API token     | Scripts and CI, from `POST /auth/tokens` | Up to 90 days, set when you create it |

Both act with their account's current permissions. Routes that act for a person
require a sign-in token: tokens and sessions, your password and avatar, device
pairing, `GET /events/stream`, Bora chats and ticket plans.

## Requests and errors

`PATCH` changes only the fields you send, but collections such as `env`,
`volumes` and `routes` are replaced as a whole. Errors are JSON objects, such as
`{"error":"not found"}`:

| Status | Meaning                                                                                                                         |
| ------ | ------------------------------------------------------------------------------------------------------------------------------- |
| `400`  | The request is invalid; the message explains why                                                                                |
| `401`  | The token is missing, expired or revoked                                                                                        |
| `403`  | Your role is too low, or the route requires a sign-in token                                                                     |
| `404`  | The resource does not exist or you cannot see it; Boreas does not say which                                                     |
| `409`  | The request conflicts with the current state, such as a container that did not start, or needs a feature that is not configured |
| `429`  | Too many Bora answers or ticket plans are running                                                                               |

## Live streams

Some routes stream Server-Sent Events: the response stays open and updates
arrive as they happen. In a browser, read protected streams with `fetch`,
because `EventSource` cannot send the bearer header.

| Stream                                             | Sends                                                          |
| -------------------------------------------------- | -------------------------------------------------------------- |
| `GET /events/stream`                               | `{}` whenever something changes: a signal to fetch data again  |
| `GET /public/events/stream`                        | The same signal, without a token                               |
| `GET /projects/{project}/tasks/{name}/logs/stream` | Log lines; resume with `since=<timestamp>`                     |
| `GET /metrics/stream`                              | CPU, memory and network samples for running tasks              |
| `POST /bora/conversations`                         | Bora's answer as it is written (`GET .../stream` to reconnect) |
| `GET /bora/specs/{id}/stream`                      | Live progress while Bora plans a ticket                        |

## Generate a client

From a clone of the repository:

```bash
npx @openapitools/openapi-generator-cli generate \
  -i api/openapi.yaml -g typescript-fetch -o ./client
```

Choose another language with `-g`, such as `go` or `python`.
