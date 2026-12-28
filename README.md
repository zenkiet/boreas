<div align="center">

<img src="docs/assets/logo.svg" alt="Boreas logo" width="112" height="112">

# Boreas

**A separate test environment for every task.**

Boreas runs your app in a Docker container for each task, with a stable link that developers and testers can share.

[![Release](https://img.shields.io/github/v/release/zenkiet/boreas?style=flat-square&labelColor=0B1B3A&color=0088FF)](https://github.com/zenkiet/boreas/releases)
[![Container image](https://img.shields.io/badge/ghcr.io%2Fzenkiet%2Fboreas-0088FF?style=flat-square&labelColor=0B1B3A&logo=docker&logoColor=white)](https://github.com/zenkiet/boreas/pkgs/container/boreas)
[![Google Play](https://img.shields.io/badge/Google_Play-Android_app-0088FF?style=flat-square&labelColor=0B1B3A&logo=googleplay&logoColor=white)](https://play.google.com/store/apps/details?id=dev.zenkiet.boreas)
[![App Store](https://img.shields.io/badge/App_Store-iOS_app-0088FF?style=flat-square&labelColor=0B1B3A&logo=apple&logoColor=white)](https://apps.apple.com/vn/app/boreas-ai-devops-agent/id6840870733)
[![License](https://img.shields.io/github/license/zenkiet/boreas?style=flat-square&labelColor=0B1B3A&color=0088FF)](LICENSE)

[Website](https://boreas.zenkiet.dev) · [Documentation](docs/content/README.md) · [Team app](#get-the-team-app) · [Releases](https://github.com/zenkiet/boreas/releases)

</div>

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/assets/screenshots/hero-dark.png">
  <source media="(prefers-color-scheme: light)" srcset="docs/assets/screenshots/hero-light.png">
  <img src="docs/assets/screenshots/hero-light.png" alt="The team app's Home screen: a live chart of CPU, memory and network use above the list of projects with their health and progress">
</picture>

## Quick start

You need Docker Engine with the Compose plugin. Replace both passwords with your own:

```bash
git clone https://github.com/zenkiet/boreas.git && cd boreas
cat > .env <<'EOF'
BOREAS_ADMIN_PASSWORD=change-me
POSTGRES_PASSWORD=change-me-too
EOF
docker compose up --build -d
```

Open <http://localhost:8080> to see the public task directory. To sign in as `admin` and create your first task, follow [Get started](docs/content/getting-started.md).

## Get the team app

Your team creates tasks, reads logs, chats with Bora and receives push notifications in the team app, which connects to your Boreas server.

- **Android:** [Get it on Google Play](https://play.google.com/store/apps/details?id=dev.zenkiet.boreas)
- **iPhone:** [Download on the App Store](https://apps.apple.com/vn/app/boreas-ai-devops-agent/id6840870733)

The [Team app guide](docs/content/help.md) covers signing in and the web version.

## Documentation

The user guides are in [`docs/content`](docs/content/README.md), and the same files build the documentation site in [`docs/`](docs/README.md). Contributors start with [AGENTS.md](AGENTS.md).

## License

[MIT](LICENSE)
