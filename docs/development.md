# Development

Go 1.27 and PostgreSQL on the backend; React, TypeScript, Vite and Tailwind on the web interface.

Start the stack as in [Getting started](getting-started.md).

## Checks

```bash
cd backend && go test ./...
cd backend && go vet ./...
cd web && pnpm build
cd web && pnpm lint
```

The backend tests use in-memory stores and need no database. There are no front-end tests.

## Layout

| Path | Content |
|---|---|
| `backend/cmd` | The API and the `seed` command |
| `backend/internal` | One module per domain: controller, service, store |
| `backend/internal/core` | Shared code |
| `backend/migrations` | Numbered SQL files |
| `web/src/features` | One folder per feature, with `api`, `pages` and `components` |
| `web/src/shared` | Code shared between features |
| `scripts`, `actions` | Publishing from CI |

## Releases

Pushing a tag `v*` runs `.github/workflows/docker.yml`:

```bash
git tag v0.1.0
git push origin v0.1.0
```

1. It builds the root `Dockerfile` and pushes it to Docker Hub as `welingtonfr/distrobin`, with the tags listed in [Deployment](deployment.md#1-image).
2. If the push succeeds, it creates the GitHub release with notes generated from the commits. A tag with a hyphen, such as `v0.2.0-rc.1`, becomes a pre-release and does not move `latest`.

The workflow needs the repository variable `DOCKERHUB_USERNAME` and the secret `DOCKERHUB_TOKEN`, a Docker Hub access token with read and write access. It can also be run by hand from the Actions tab, which pushes only the `sha-<commit>` tag and creates no release.

Versions follow [SemVer](https://semver.org). On `0.x`, new features and breaking changes raise the minor version, and fixes raise the patch.

## Conventions

- No comments in code.
- English is the default for user-facing text and API messages.
- A new API error code needs a translation in every file of `web/src/i18n/locales`. A backend test checks the English one.
