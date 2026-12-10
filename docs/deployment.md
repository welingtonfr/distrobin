# Deployment

`docker-compose.yml` is for development only: the S3 mock accepts any credentials and the web interface runs the Vite dev server.

A deployment needs:

- PostgreSQL
- An [S3-compatible bucket](configuration.md#file-storage)
- The distrobin image, which holds the API and the web interface
- A reverse proxy with HTTPS

HTTPS is mandatory: the session cookie is only sent over a secure connection.

## 1. Image

The image is on Docker Hub as [`welingtonfr/distrobin`](https://hub.docker.com/r/welingtonfr/distrobin), for `linux/amd64`:

```bash
docker run -d --name distrobin --env-file distrobin.env -p 127.0.0.1:8080:8080 welingtonfr/distrobin:0.1
```

| Tag | Points to |
|---|---|
| `0.1.0` | That exact release |
| `0.1` | The latest patch of `0.1` |
| `latest` | The latest stable release |
| `sha-<commit>` | A build of that commit |

Pin `0.1` or an exact version in production: while distrobin is on `0.x`, a new minor version can bring breaking changes. Read the [release notes](https://github.com/welingtonfr/distrobin/releases) before moving to the next one.

To build the image yourself, run `docker build -t distrobin .` at the root of the repository.

In `distrobin.env`, set the [variables](configuration.md), including `ADMIN_*`, and write `DATABASE_URL` in full: `docker run` does not expand `${...}` inside the file.

On every start the container:

- applies the pending migrations, on the first install and after every upgrade;
- creates the first `superadmin` from `ADMIN_*` while the database has no users;
- serves the web interface on `/` and the API on `/api`.

The API address for [publishing](publishing.md) and [app updates](app-updates.md) is `https://your-domain/api`.

### Upgrading

Pull the new tag and recreate the container. It applies the new migrations on start, so back up the database first:

```bash
docker pull welingtonfr/distrobin:0.1
docker rm -f distrobin
docker run -d --name distrobin --env-file distrobin.env -p 127.0.0.1:8080:8080 welingtonfr/distrobin:0.1
```

## 2. Reverse proxy

The proxy only terminates HTTPS and forwards everything to the container. With nginx:

```nginx
server {
    listen 443 ssl;
    server_name releases.example.com;
    ssl_certificate /etc/ssl/releases.pem;
    ssl_certificate_key /etc/ssl/releases.key;

    location / {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_read_timeout 300s;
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
