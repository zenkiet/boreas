# Team app

The team app is where your team works with Boreas every day: create tasks,
change their settings, read logs, follow builds and talk to Bora. It runs on
Android, iPhone and the web.

## Get the app

| Platform | How to get it                                                                                                              |
| -------- | -------------------------------------------------------------------------------------------------------------------------- |
| Android  | [Get it on Google Play](https://play.google.com/store/apps/details?id=dev.zenkiet.boreas). Requires Android 8.0 or later   |
| iPhone   | [Download on the App Store](https://apps.apple.com/vn/app/boreas-ai-devops-agent/id6840870733). Requires iOS 18.6 or later |

### Web app

Run the web app on a computer with Docker.

```bash
docker run -d -p 8081:80 ghcr.io/zenkiet/boreas-client
```

Open <http://localhost:8081>. For a local installation, enter
`http://localhost:8080` as the Boreas server. For a team server, use the address
your administrator gave you.

## Connect and sign in

1. On the last welcome screen, tap **Use a different server** (or **Change** on
   the sign-in screen) and enter your Boreas server's address, such as
   `https://boreas.example.com`. The app checks the address before it saves it.
2. Sign in with the username and password your administrator gave you. There is
   no self-registration.

To change servers later, open **Settings › Server**; switching signs you out. To
sign in on a second device without typing, open **Settings › Sign in on another
device** on the first one, then tap **Scan a code from a signed-in device** on
the other.

## Find your way around

- **Home** shows what needs you, a live chart of CPU, memory and network use,
  and your projects. Administrators create projects here with **New project**.
- **A project** has the tabs **Tasks** and **About**; owners also see
  **Members**. **New task** creates a task.
- **A task** has three tabs: **Overview** for its status, people and App URL,
  **Environment** for its variables and **Logs** for its live output.
  [Work with tasks](tasks.md) explains each setting.
- **Search** finds tasks across projects, with filters such as `is:blocked`.
- **Activity** is the notification feed; see [Notifications](notifications.md).
- **Chat**, the Bora button beside the tab bar on a phone, opens [Bora](bora.md)
  when your server has it turned on.
- **Settings** holds your password, your devices and your API tokens.
  Administrators also find **Users** and **Registry credentials** there.

The app hides the actions your [role](projects-and-people.md#project-roles) does
not allow.

## Phones and the web

- Push notifications work in the phone apps and, over HTTPS, in browsers that
  support them.
- Voice needs the Android or iPhone app: dictate a question to Bora and hear the
  answer. The voice runs on your device after a one-time download.
- The phone apps update themselves in the background and can be locked with Face
  ID or a fingerprint.

## Report a problem

Open **Settings › About Boreas › Report a problem** and describe what you did
and what happened instead. The report carries the app version, the server
address and the platform, and no credentials.

The app's [Privacy Policy](privacy.md) and [Terms of Service](terms.md) are part
of these guides. Contact: **Zen Le**, zenkiet0906@gmail.com.
