# Help

## Connecting to a server

Boreas connects to `https://boreas.zenkiet.dev` unless you point it at your own
server — for example `https://boreas.example.com`, or `http://localhost:8080`
while developing. Tap **Use a different server** on the welcome screen or
**Change** on the sign-in screen.

The address is checked against the server's health endpoint before it is saved,
so a typo is caught immediately rather than at sign-in.

Later, open **Settings › Server**. Switching servers signs you out of the
current one.

## Signing in

Accounts live on the server, not with us. Ask whoever runs your server for a
username and password. There is no self-registration. If you forget your
password, an administrator resets it in **Settings › Users**; change your own
in **Settings › Password**.

You stay signed in while you use the app; after a few weeks without it, you
sign in again. To sign in on another phone or tablet without typing, open
**Settings › Sign in on another device** where you are signed in, then tap
**Scan a sign-in code** on the other one. **Settings › Devices** lists where
you are signed in, and signs out a device you lost.

## Tasks

A task is one container. From a task you can:

- **Start / Stop / Restart** it, from the row's swipe actions on a phone, the
  row's buttons on iPad and desktop, or the task page.
- **Open** it, which loads the task's proxy URL in your browser.
- **Edit** its description, image, and port. Environment variables have their
  own tab.
- Set a **dev status** — Ready, In progress, or Blocked — by tapping the status
  row. Project and home screens sort by it, most urgent first.
- Write a **note** in Markdown: headings, lists, quotes, links, and inline code.

Some changes need the container rebuilt. When that happens the task shows
_"Changes are waiting for a container recreate"_ — they apply on the next start
or restart.

## Environment variables

The Environment tab is one `.env` editor. Values whose names look secret
(`TOKEN`, `PASSWORD`, `KEY`, and similar) are masked until you tap into the editor. **Paste**
merges variables into the draft and **Import .env** replaces it with a file you
pick.

Edits are only sent when you tap **Apply and restart**, which recreates the
container. Until then the tab carries a dot to remind you there is an unsaved
draft.

## Logs

The Logs tab streams the container's output live. You can filter lines, toggle
wrapping, and download the buffer as a file. If the stream shows
_"disconnected"_, the container is not running or the server dropped the
connection — the app reconnects on its own when it comes back.

## Notifications

Turn them on with **Settings › Push notifications**. The device registers with
the server, which then pushes failed deploys and builds, and tasks assigned to
you. Pick **Everything** under **Notify me about** to get every deploy, new
task and status change as well.

If notifications do not arrive:

1. Check that the switch in Settings is still on.
2. Check your device's system notification settings for Boreas.
3. Confirm the server has a push key and can reach the Boreas push service.
4. Sign out and back in — this re-registers the device.

Everything also appears in the **Activity** tab whether or not push is enabled.

## API tokens

**Settings › API tokens** creates tokens for scripts and CI. A token can do
everything you can, in every project. It is shown once, at creation. Copy it
then; it cannot be retrieved afterwards, only revoked and replaced.

Each token says when it was last used, and turns orange a week before it
expires: tap it to renew it under the same name. Changing someone's password
or admin access, or disabling them, stops their tokens too.

## Where your data lives

Everything the app stores is on your device: the server address, your session
token, and a few preferences. Nothing is sent anywhere except the server you
chose. The full list is in the **Privacy Policy**.

## Reporting a problem

Open **Settings › About Boreas › Report a problem**
and describe what you did and what happened instead. The diagnostics carry the
app version, build, server address, and platform — no credentials.

## Contact

**Zen Le** — **zenkiet0906@gmail.com**
