# Publishing from CI

A pipeline can upload versions with a publish key.

## Publish keys

As an admin, open the package, go to **Publish keys** and create one. It is shown only once.

![Publish keys of a package](images/publish-tokens.png)

- A key works for a single package and can only upload.
- It lasts from 1 to 365 days, or never expires if you choose **No expiration**. Either way it can be revoked at any time. Prefer an expiration date, and rotate the key if it never expires.
- It stops working if the package is deleted or if the admin who created it is no longer an admin.
- Versions wait for approval, unless the key was created with **Approve automatically**. Treat such a key as production access. Packages with [updates](app-updates.md) enabled are never approved automatically.

## GitHub Actions

Save the key in your repository as the secret `DISTROBIN_TOKEN` and add the step:

```yaml
- uses: welingtonfr/distrobin/actions/publish@main
  with:
    url: https://releases.example.com/api
    token: ${{ secrets.DISTROBIN_TOKEN }}
    tag: ${{ github.ref_name }}
    platform: linux
    file: dist/app
```

| Input | Required | Description |
|---|---|---|
| `url` | yes | Address of the API, ending in `/api` |
| `token` | yes | Publish key |
| `tag` | yes | Version tag |
| `platform` | yes | `linux`, `windows`, `macos`, `android` or `ios` |
| `file` | yes | File to upload |
| `changelog` | no | Release notes |
| `arch` | no | `x64`, `arm64` or `universal` (default) |
| `stable` | no | `true` marks the version as [stable](versions.md#overview-and-stable-versions) once it is approved |
| `signing-key` | no | Private key to sign the file for [app updates](app-updates.md) |

Both your instance and its bucket must be reachable from the runner.

Re-running a failed job resumes the interrupted upload.

## Other CI systems

Run `scripts/publish.sh`. It needs bash, `curl` and `jq`, and OpenSSL 3 to sign.

```bash
DISTROBIN_URL=https://releases.example.com/api \
DISTROBIN_TOKEN="$TOKEN" \
TAG=1.2.0 PLATFORM=linux ARCH=x64 \
FILE=dist/app \
./scripts/publish.sh
```

| Variable | Required | Action input |
|---|---|---|
| `DISTROBIN_URL` | yes | `url` |
| `DISTROBIN_TOKEN` | yes | `token` |
| `TAG` | yes | `tag` |
| `PLATFORM` | yes | `platform` |
| `FILE` | yes | `file` |
| `CHANGELOG` | no | `changelog` |
| `ARCH` | no | `arch` |
| `STABLE` | no | `stable` |
| `DISTROBIN_SIGNING_KEY` | no | `signing-key` |
