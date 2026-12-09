# Deployment

`docker-compose.yml` is for development only: the S3 mock accepts any credentials and the web interface runs the Vite dev server.

A deployment needs:

- PostgreSQL
- An [S3-compatible bucket](configuration.md#file-storage)
- The API
- The built web interface
- A reverse proxy with HTTPS

HTTPS is mandatory: the session cookie is only sent over a secure connection.

## 1. Database

Apply the migrations, on the first install and after every upgrade:

```bash
docker run --rm -v "$PWD/backend/migrations:/migrations:ro" migrate/migrate:v4.18.1 \
  -path=/migrations -database "$DATABASE_URL" up
```

## 2. API

```bash
docker build -t distrobin-api backend
docker run -d --name distrobin-api --env-file api.env -p 127.0.0.1:8081:8081 distrobin-api
```

In `api.env`, set the [variables](configuration.md) with `PORT=8081` and write `DATABASE_URL` in full: `docker run` does not expand `${...}` inside the file.

Create the first `superadmin` once, with the `ADMIN_*` variables set:

```bash
docker run --rm --env-file api.env --entrypoint seed distrobin-api
```

## 3. Web interface

```bash
cd web && pnpm install && pnpm build
```

Serve the content of `web/dist`.

## 4. Reverse proxy

The proxy must serve the web interface, forward `/api/*` to the API without the `/api` prefix, and answer other paths with `index.html`. With nginx:

```nginx
server {
    listen 443 ssl;
    server_name releases.example.com;
    ssl_certificate /etc/ssl/releases.pem;
    ssl_certificate_key /etc/ssl/releases.key;

    root /srv/distrobin;

    location /api/ {
        proxy_pass http://127.0.0.1:8081/;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_read_timeout 300s;
    }

    location / {
        try_files $uri /index.html;
    }
}
```

With this configuration, set `CLIENT_IP_HEADER=X-Real-IP`, otherwise all users share one [rate limit](abuse-protection.md).

The longer read timeout is for confirming large uploads, when the API reads the file back from the bucket.

## Known limitations

- Signing out clears the cookie but does not revoke the session, which stays valid for up to 8 hours.
- There is no screen or route to change or reset a password, or to delete a user.
- The built-in [rate limit](abuse-protection.md) does not stop a distributed attack.
- Deleting records does not remove their files from the bucket.
