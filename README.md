<div align="center">

<img src="web/public/favicon.svg" alt="" width="96" height="96">

# distrobin

Self-hosted, white-label distribution of app binaries. Publish versions of your packages for Linux, Windows, macOS, Android and iOS, review them, and let your users and your apps download them.

[![Release](https://img.shields.io/github/v/release/welingtonfr/distrobin?sort=semver)](https://github.com/welingtonfr/distrobin/releases)
[![Docker image](https://img.shields.io/github/actions/workflow/status/welingtonfr/distrobin/docker.yml?label=docker%20image)](https://github.com/welingtonfr/distrobin/actions/workflows/docker.yml)
[![Docker Hub](https://img.shields.io/docker/v/welingtonfr/distrobin?sort=semver&label=docker%20hub)](https://hub.docker.com/r/welingtonfr/distrobin)
[![Go](https://img.shields.io/github/go-mod/go-version/welingtonfr/distrobin?filename=backend%2Fgo.mod)](backend/go.mod)
[![License](https://img.shields.io/github/license/welingtonfr/distrobin)](LICENSE)
[![Last commit](https://img.shields.io/github/last-commit/welingtonfr/distrobin)](https://github.com/welingtonfr/distrobin/commits/main)
[![Stars](https://img.shields.io/github/stars/welingtonfr/distrobin)](https://github.com/welingtonfr/distrobin/stargazers)

</div>

![Overview of a package, with the stable version for each platform](docs/images/overview.png)

## Screenshots

| Versions and review | Sign in |
|---|---|
| ![Versions of a package, with platform, status and SHA-256](docs/images/versions.png) | ![Sign-in screen](docs/images/sign-in.png) |
| **Packages** | **App updates** |
| ![Packages grouped by category](docs/images/packages.png) | ![Update settings of a package](docs/images/updates.png) |
| **Dark theme** | **Publish keys** |
| ![Versions in the dark theme](docs/images/versions-dark.png) | ![Publish keys of a package](docs/images/publish-tokens.png) |

## Features

- [Packages and categories](docs/packages-and-categories.md), each package with an optional logo
- [Versions](docs/versions.md) with a review flow and SHA-256 of every file
- [A download overview](docs/versions.md#overview-and-stable-versions) per platform, with a stable version you choose
- [Direct uploads and downloads](docs/configuration.md#file-storage) to AWS S3, Cloudflare R2 or compatible storage
- [Publishing from CI](docs/publishing.md) with per-package keys and a GitHub Action
- [Embedding in another system](docs/embedding.md) with an iframe and signed access
- [Update checks for your apps](docs/app-updates.md), with signed downloads
- [Users and roles](docs/users-and-roles.md)
- [Rate limits and caching](docs/abuse-protection.md)
- [Your name, color and logo](docs/branding.md)
- [English and Portuguese](docs/languages.md)

## Quick start

You need Docker or Podman with Compose. Copy `backend/.env.example` to `backend/.env`, fill it in as shown in [Getting started](docs/getting-started.md), then:

```bash
docker compose up -d --build
```

Open http://localhost:5173 and sign in.

The Compose setup is for development. For production, use the [`welingtonfr/distrobin`](https://hub.docker.com/r/welingtonfr/distrobin) image and read [Deployment](docs/deployment.md).

## Documentation

Everything is in [`docs/`](docs/README.md), including the [HTTP API](docs/api.md) and [development](docs/development.md).

## License

[MIT](LICENSE)
