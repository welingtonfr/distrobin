# <img src="web/public/favicon.svg" alt="" width="32" height="32" align="top"> distrobin

Self-hosted, white-label distribution of app binaries. Publish versions of your packages for Linux, Windows, macOS, Android and iOS, review them, and let your users download them.

- Packages grouped into ordered categories, each with an optional logo
- Direct uploads and downloads through S3 presigned URLs (AWS S3, Cloudflare R2 or compatible)
- Review flow: `uploading` → `waiting` → `approved` / `refused`, and `approved` → `expired`
- [Update checks for your apps](#app-updates), with signed downloads
- Role-based access, cookie sessions, soft deletes
- Name, accent color and logo editable in the admin panel

> **iOS:** distrobin stores and serves `.ipa` files, but downloading one on an iPhone does not install it. There is no over-the-air installation yet, so install it from a computer (Xcode or Apple Configurator) or with a sideloading tool, using a build signed for your devices. To distribute to external testers, use TestFlight.

The interface is available in English (default) and Portuguese. It follows the browser language and can be changed on screen. To add a language, create a file in `web/src/i18n/locales` and register it in `web/src/i18n/index.ts`.

API errors are JSON with a stable `code` and an English `message`, such as `{"code":"tag_taken","message":"this tag already exists for the package on this platform and architecture"}`. The interface translates them by `code`.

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
- The built-in rate limit is only a brake against simple abuse (see below). It does not stop a distributed attack.
- Signing out clears the cookie but does not revoke the token, which stays valid for up to 8 hours.

For a deployment you need HTTPS and a reverse proxy that serves the built frontend (`web/dist`), forwards `/api/*` to the backend without the `/api` prefix, and falls back to `index.html` for other paths.

## Abuse protection

Each client address can try to sign in 20 times and check for updates 120 times per minute; beyond that the API answers `429` with `Retry-After`. Update checks are also cached for 5 minutes, so an approved or expired version takes up to that long to reach your apps. Set `UPDATE_CACHE_TTL` in `backend/.env` to change it, such as `30s` or `10m`; `0` turns the cache off.

Behind a reverse proxy every request comes from the proxy, so all users would share one limit. Set `CLIENT_IP_HEADER` in `backend/.env` to the header your proxy fills with the real address, such as `X-Real-IP`, `X-Forwarded-For` (the last entry is used) or `CF-Connecting-IP`. Set it only if the proxy always overwrites or appends that header and the API cannot be reached without it, otherwise anyone can forge it.

An address is not an identity: a company can share one, and a botnet has thousands. For a public instance:

- Put a CDN or WAF in front, which is what handles a real DDoS.
- Downloads go straight to the bucket and a link can be reused for 5 minutes, so this limit does not cap traffic. Prefer a provider without egress fees, such as Cloudflare R2, or set a billing alert.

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

Use `arch` (`x64`, `arm64` or `universal`, the default) when you build one file per processor. The same tag can exist once for each platform and architecture.

## App updates

Your apps can ask distrobin whether there is a newer version, then download it or tell the user.

### Set it up

1. Create a signing key pair. The private key stays with you; distrobin never receives it.

   ```bash
   openssl genpkey -algorithm ed25519 -out key.pem
   openssl pkey -in key.pem -pubout -out public.pem
   ```

2. As an admin, open the package, go to **Updates**, choose an identifier such as `com.company.app`, paste `public.pem` and enable it.
3. Save `key.pem` as a secret of your pipeline and pass it to the publish step:

   ```yaml
       arch: x64
       signing-key: ${{ secrets.DISTROBIN_SIGNING_KEY }}
   ```

   Without the GitHub Action, set `DISTROBIN_SIGNING_KEY` and `ARCH` for `scripts/publish.sh`. Signing needs OpenSSL 3; the `openssl` that ships with macOS is LibreSSL and cannot do it.

4. Approve the version.

While updates are enabled:

- Version tags must follow SemVer (`1.2.0` or `v1.2.0`).
- Publish tokens do not approve on their own, even with **Approve automatically**.
- Anyone who knows or guesses the identifier can see the newest approved version and, if it is signed, download it.

Use your app bundle ID or `applicationId` as the identifier. Apps ask by it, not by the internal package ID, so you can delete a package and create it again with the same identifier. Set the public key again, create a new publish token and publish the versions. Changing the identifier cuts off installed apps, and versions signed under the old one only notify.

### Check for an update

```
GET /api/updates/{identifier}?platform=windows&arch=x64&current=1.0.0
```

No sign-in is needed. `platform` is `linux`, `windows`, `macos`, `android` or `ios`. When there is nothing newer the answer is `{"update":false}`. Otherwise:

```json
{
  "update": true,
  "version": "1.2.0",
  "changelog": "Fixes",
  "arch": "x64",
  "filename": "app.exe",
  "size": 10485760,
  "sha256": "9f86d081…",
  "signature": "base64…",
  "url": "https://temporary-download-url"
}
```

A version without a valid signature, such as one uploaded in the browser, only returns `update`, `version` and `changelog`: tell the user, but do not install it. Pre-releases are offered only to apps that already run a pre-release. Changing the public key makes versions signed with the old one fall back to this form.

The SHA-256 is computed by the server from the stored file.

### What your app must do before installing

distrobin checks the signature on upload, but an app that trusts the answer blindly is not protected if the server is compromised. Ship the public key inside the app and:

1. Check that `version` is newer than the one running, so that an old signed build cannot be pushed back.
2. Compute the SHA-256 of the downloaded file.
3. Build this message, each line ending in `\n`, using your own identifier and platform:

   ```
   distrobin-update-v1
   {identifier}
   {version}
   {platform}
   {arch}
   {sha256}
   ```

4. Verify `signature` (base64, Ed25519) over that message with the embedded public key.

The changelog is not signed.

On Android the app can download the APK and ask the user to install it. On iOS it can only notify.

## License

[MIT](LICENSE)
