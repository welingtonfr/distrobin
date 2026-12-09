# <img src="web/public/favicon.svg" alt="" width="32" height="32" align="top"> distrobin

Self-hosted, white-label distribution of app binaries. Publish versions of your packages for Linux, Windows, macOS, Android and iOS, review them, and let your users and your apps download them.

![Versions of a package, with platform, status and SHA-256](docs/images/versions.png)

## Screenshots

| Packages | App updates |
|---|---|
| ![Packages grouped by category](docs/images/packages.png) | ![Update settings of a package](docs/images/updates.png) |
| **Dark theme** | **Publish tokens** |
| ![Versions in the dark theme](docs/images/versions-dark.png) | ![Publish tokens of a package](docs/images/publish-tokens.png) |

## Features

- [Packages and categories](docs/packages-and-categories.md), each package with an optional logo
- [Versions](docs/versions.md) with a review flow and SHA-256 of every file
- [Direct uploads and downloads](docs/configuration.md#file-storage) to AWS S3, Cloudflare R2 or compatible storage
- [Publishing from CI](docs/publishing.md) with per-package tokens and a GitHub Action
- [Update checks for your apps](docs/app-updates.md), with signed downloads
- [Users and roles](docs/users-and-roles.md)
- [Rate limits and caching](docs/abuse-protection.md)
- [Your name, color and logo](docs/branding.md)
- [English and Portuguese](docs/languages.md)

## Quick start

You need Docker or Podman with Compose. Copy `backend/.env.example` to `backend/.env`, fill it in as shown in [Getting started](docs/getting-started.md), then:

```bash
docker compose up -d --build
docker compose run --rm seed
```

Open http://localhost:5173 and sign in.

The Compose setup is for development. Before putting it on the internet, read [Deployment](docs/deployment.md).

## Documentation

Everything is in [`docs/`](docs/README.md), including the [HTTP API](docs/api.md) and [development](docs/development.md).

## License

[MIT](LICENSE)
