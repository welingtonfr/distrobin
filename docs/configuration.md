# Configuration

The API is configured with environment variables. With Compose they come from `backend/.env`.

## API

| Variable | Required | Default | Description |
|---|---|---|---|
| `DATABASE_URL` | yes | | PostgreSQL connection string |
| `JWT_SECRET` | yes | | Signs the sessions. At least 32 characters, such as the output of `openssl rand -base64 48` |
| `PORT` | no | `8080` | Port of the API. Compose expects `8081` |
| `S3_ENDPOINT` | yes | | Storage address, with `http://` or `https://` |
| `S3_REGION` | no | | Storage region |
| `S3_BUCKET` | yes | | Bucket name |
| `S3_ACCESS_KEY` | yes | | Access key |
| `S3_SECRET_KEY` | yes | | Secret key |
| `UPDATE_CACHE_TTL` | no | `5m` | How long [update checks](app-updates.md) are cached, such as `30s` or `10m`. `0` turns the cache off |
| `STATIC_DIR` | no | | Folder with the built web interface. When set, the API serves it and moves its own routes under `/api`. The [single image](deployment.md) sets it |
| `CLIENT_IP_HEADER` | no | | Header with the real client address, set by your reverse proxy. See [Abuse protection](abuse-protection.md) |

## Database container and first account

| Variable | Used by |
|---|---|
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | The PostgreSQL container of Compose |
| `ADMIN_NAME`, `ADMIN_EMAIL`, `ADMIN_PASSWORD` | The API on startup, which creates the first `superadmin` while the database has no users. Ignored after that, so changing them does not change the account |

## File storage

Files never pass through the API. It hands out temporary links, and the browser, the pipeline and your apps talk to the bucket directly. So `S3_ENDPOINT` must be reachable by all of them, not only by the API.

| Link | Valid for |
|---|---|
| Upload | 1 hour |
| Download | 5 minutes |

### AWS S3 or Cloudflare R2

1. Remove the `environment` block of the `backend` service in `docker-compose.yml`, which points the API to the local mock.
2. Set the `S3_*` variables.

   | Provider | `S3_ENDPOINT` | `S3_REGION` |
   |---|---|---|
   | AWS S3 | `https://s3.sa-east-1.amazonaws.com` | the bucket region, such as `sa-east-1` |
   | Cloudflare R2 | `https://<account-id>.r2.cloudflarestorage.com` | `auto` |

3. Keep the bucket private.
4. Allow uploads from your web interface with this CORS rule:

   ```json
   [{ "AllowedOrigins": ["https://your-domain.example"], "AllowedMethods": ["PUT"], "AllowedHeaders": ["*"] }]
   ```

5. Add a lifecycle rule that expires objects under `uploads/`, to clean up abandoned uploads.
