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

## Conventions

- No comments in code.
- English is the default for user-facing text and API messages.
- A new API error code needs a translation in every file of `web/src/i18n/locales`. A backend test checks the English one.
