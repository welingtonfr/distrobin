# <img src="web/public/favicon.svg" alt="" width="32" height="32" align="top"> distrobin

Self-hosted, white-label distribution of app binaries. Publish versions of your packages for Linux, Windows, macOS, Android and iOS, review them, and let your users download them.

- Packages grouped into ordered categories, each with an optional logo
- Direct uploads and downloads through S3 presigned URLs (AWS S3, Cloudflare R2 or compatible)
- Review flow: `uploading` → `waiting` → `approved` / `refused`, and `approved` → `expired`
- Role-based access, cookie sessions, soft deletes
- Name, accent color and logo editable in the admin panel

> **iOS:** distrobin stores and serves `.ipa` files, but downloading one on an iPhone does not install it. There is no over-the-air installation yet, so install it from a computer (Xcode or Apple Configurator) or with a sideloading tool, using a build signed for your devices. To distribute to external testers, use TestFlight.

The interface is available in English (default) and Portuguese. It follows the browser language and can be changed on screen. To add a language, create a file in `web/src/i18n/locales` and register it in `web/src/i18n/index.ts`.

API errors are JSON with a stable `code` and an English `message`, such as `{"code":"tag_taken","message":"this tag already exists for the package on this platform"}`. The interface translates them by `code`.

## Stack

Go 1.27 and PostgreSQL on the backend; React, TypeScript, Vite and Tailwind on the frontend.

## Quick start

You need Docker or Podman with Compose.

1. Copy `backend/.env.example` to `backend/.env` and set:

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

2. Start everything and create the first superadmin:

   ```bash
   docker compose up -d --build
   docker compose run --rm seed
   ```

3. Open http://localhost:5173 and sign in.

The Compose file includes a local S3 mock, so no cloud account is needed to try it out.

## Using it

1. Create a package, optionally inside a category.
2. Open the package and upload a version.
3. Approve it so that guests can see and download it.
4. Create more accounts under **Users**. They start as `guest`, and you can change their role on the same screen.

Nobody can change their own role, and only a `superadmin` can grant or remove `superadmin`.

| Role | Can |
|---|---|
| `guest` | See and download approved versions |
| `tester` | Also see pending versions, upload, edit and approve them |
| `admin` | Also manage categories and packages, delete, and create users |
| `superadmin` | Also change the branding (**Settings**) |

## Using AWS S3 or Cloudflare R2

Remove the `environment` block of the `backend` service in `docker-compose.yml` and set `S3_ENDPOINT`, `S3_REGION`, `S3_BUCKET`, `S3_ACCESS_KEY` and `S3_SECRET_KEY` in `backend/.env`.

Keep the bucket private and allow uploads from your frontend with CORS:

```json
[{ "AllowedOrigins": ["https://your-domain.example"], "AllowedMethods": ["PUT"], "AllowedHeaders": ["*"] }]
```

Add a lifecycle rule that expires objects under `uploads/` to clean up abandoned uploads.

## Development

```bash
cd backend && go test ./...
cd web && pnpm build && pnpm lint
```

## Not production ready yet

- `docker-compose.yml` is for development only. The S3 mock accepts any credentials and the frontend runs the Vite dev server.
- There is no login rate limiting.
- Signing out clears the cookie but does not revoke the token, which stays valid for up to 8 hours.

For a deployment you need HTTPS and a reverse proxy that serves the built frontend (`web/dist`), forwards `/api/*` to the backend without the `/api` prefix, and falls back to `index.html` for other paths.

## Publishing from GitHub Actions

1. As an admin, open the package and create a token under **Publish tokens**. It is shown only once.
2. Save it in your repository as the secret `DISTROBIN_TOKEN`.
3. Add the step:

```yaml
- uses: welingtonfr/distrobin/actions/publish@master
  with:
    url: https://releases.example.com/api
    token: ${{ secrets.DISTROBIN_TOKEN }}
    tag: ${{ github.ref_name }}
    platform: linux
    file: dist/app
```

A token works for a single package and can only upload. Versions wait for approval unless the token was created with **Approve automatically**; treat such a token as production access. Re-running a failed job resumes the interrupted upload.

Both your instance and its S3 bucket must be reachable from the runner. Other CI systems can run `scripts/publish.sh` directly.

## License

[MIT](LICENSE)
