# Getting started

This runs distrobin on your machine for evaluation or development. For a real installation, see [Deployment](deployment.md).

You need Docker or Podman with Compose. With Podman, use `podman compose` in the commands below.

## 1. Configure

Copy `backend/.env.example` to `backend/.env` and set:

```env
PORT=8081
POSTGRES_USER=distrobin
POSTGRES_PASSWORD=change-me
POSTGRES_DB=distrobin
DATABASE_URL=postgres://distrobin:change-me@postgres:5432/distrobin?sslmode=disable
JWT_SECRET=a-random-string-with-at-least-32-characters

ADMIN_NAME=Admin
ADMIN_EMAIL=admin@example.com
ADMIN_PASSWORD=at-least-8-characters
```

You do not need to set the `S3_*` variables: Compose includes a local S3 mock and points the API to it.

## 2. Start

```bash
docker compose up -d --build
docker compose run --rm seed
```

The first command starts the database, applies the migrations and starts the storage mock, the API and the web interface. The second creates the first `superadmin` from the `ADMIN_*` variables.

| Service | Address |
|---|---|
| Web interface | http://localhost:5173 |
| API | http://localhost:8081 |
| S3 mock | http://localhost:9090 |

![Sign-in screen](images/sign-in.png)

## 3. Publish your first version

1. Sign in at http://localhost:5173.
2. Create a [package](packages-and-categories.md).
3. Open it and [upload a version](versions.md).
4. Approve the version so that guests can see and download it.

## After changing the code

The web interface reloads by itself. The API does not:

```bash
docker compose up -d --build backend
```
