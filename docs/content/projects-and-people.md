# Projects and people

A project holds one product's tasks. Roles decide what each person can do in a
project, and assignees show who is working on each task.

## Accounts

Every account is an `admin` or a `user`. Administrators manage accounts and
[registry credentials](configuration.md#registry-credentials), create projects
and act as owner of every project. Users see only the projects they belong to
and the tasks they are assigned.

There is no self-registration. An administrator creates each account under
**Settings › Users**, with a username, an email and a password of 8 to 72 bytes.
When an administrator changes someone's password or role, or disables the
account, that person is signed out everywhere and their API tokens stop working.

## Project roles

Each role includes everything the role above it can do:

| Role       | Permissions                                                                       |
| ---------- | --------------------------------------------------------------------------------- |
| `viewer`   | See tasks, logs, live charts and project notifications                            |
| `operator` | Start, stop, restart and deploy tasks; report builds                              |
| `member`   | Create, edit and delete tasks; assign project members to them                     |
| `owner`    | Change or delete the project; manage members; give anyone access to a single task |

Owners add people on the project's **Members** tab. New members get the `member`
role unless the owner chooses another. A project's last owner cannot be removed
or demoted, and a project cannot be deleted while it still has tasks. Anyone
with a project role can use [Bora](bora.md).

## Assignees and single-task access

Assigning someone to a task, with **Assigned**, gives them `member` access to
that task, even if they do not belong to the project.

- Members can assign other project members. Only owners and administrators can
  assign people from outside the project.
- A new assignee is notified. The directory shows a task's assignees unless the
  task has a password.
- Through the API, an owner can also grant `viewer` or `operator` on a single
  task. This is how a
  [CI account](deploy-from-ci.md#1-give-the-pipeline-its-own-account) gets
  access.
- Assignees and other single-task access are one list, and saving a task's
  assignees replaces it. Anyone left off loses access to the task, including a
  CI account.

## Who sees what

- **App URLs and the directory are public** to anyone who can reach the server,
  with or without an account. A
  [task password](tasks.md#lock-a-task-with-a-password) locks the app, not the
  task's directory listing.
- Everything else requires an account and a sufficient role. The team app hides
  what your role does not allow. The API answers `404` for anything you cannot
  see, so names do not leak, and `403` when your role is too low.
- [API tokens](api.md#authentication) act with their account's current access.
