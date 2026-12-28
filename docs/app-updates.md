# App updates

Your apps can ask distrobin whether there is a newer version, then install it or tell the user.

- Only approved versions are offered.
- A download link is only given for a version signed with your key.
- The private key stays with you. distrobin never receives it.

## Set it up

### 1. Create a signing key

```bash
openssl genpkey -algorithm ed25519 -out key.pem
openssl pkey -in key.pem -pubout -out public.pem
```

Keep `key.pem` secret and backed up, and never commit it. The `openssl` that ships with macOS is LibreSSL and cannot sign this way; use OpenSSL 3.

### 2. Enable updates on the package

As an admin, open the package and go to **Updates**:

- **Identifier:** the name your apps will ask for, such as `com.company.app`. Use your bundle ID or `applicationId`.
- **Public key:** the content of `public.pem`. Without it, apps are only notified.
- **Let apps check for updates:** turn it on.

![Update settings of a package](images/updates.png)

While updates are enabled:

- Version tags must follow SemVer (`1.2.0` or `v1.2.0`).
- Publish keys do not approve on their own.
- Anyone who knows or guesses the identifier can see the version offered to apps and, if it is signed, download it. Do not enable updates for private software.

### 3. Sign in your pipeline

Save the content of `key.pem` as a secret and pass it to the [publish step](publishing.md):

```yaml
- uses: welingtonfr/distrobin/actions/publish@main
  with:
    url: https://releases.example.com/api
    token: ${{ secrets.DISTROBIN_TOKEN }}
    tag: ${{ github.ref_name }}
    platform: windows
    arch: x64
    file: dist/app.exe
    signing-key: ${{ secrets.DISTROBIN_SIGNING_KEY }}
```

The server computes the SHA-256 of the stored file and refuses the upload if the signature does not match.

### 4. Approve the version

## The identifier

Apps ask by the identifier, not by the internal package ID. If you delete a package, you can create it again with the same identifier: set the public key, create a new publish key and publish the versions. Installed apps need no change.

Two active packages cannot share an identifier. Changing it cuts off installed apps, and versions signed under the old one only notify.

## Check for an update

```
GET /api/updates/{identifier}?platform=windows&arch=x64&current=1.0.0
```

No sign-in is needed. All three parameters are required.

| Parameter | Values |
|---|---|
| `platform` | `linux`, `windows`, `macos`, `android` or `ios` |
| `arch` | `x64`, `arm64` or `universal` |
| `format` | Optional. Only files with this extension are offered, such as `deb` or `appimage` |
| `current` | The version the app is running, in SemVer |

When there is nothing newer:

```json
{ "update": false }
```

When there is:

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

A version without a valid signature, such as one uploaded in the browser, only returns `update`, `version` and `changelog`. Tell the user, but do not install anything. The same happens to older signatures after you change the public key.

How the version is chosen:

- When a file that fits the request is marked as [stable](versions.md#overview-and-stable-versions), only stable files are offered, even if a higher version is approved. An app already past the stable version gets no update; it is never told to downgrade.
- Otherwise, the highest version above `current`, compared as SemVer, so `1.10.0` is newer than `1.9.0`.
- Files for the requested architecture and `universal` files count. For the same version, the exact architecture wins.
- Without `format`, files of every extension count. Apps that ship more than one format for a platform should always send it.
- Pre-releases are only offered to apps already running a pre-release.

| Status | Code | Meaning |
|---|---|---|
| 400 | `invalid_update_query` | A parameter is missing or invalid |
| 404 | `updates_unavailable` | Unknown identifier, or updates disabled |
| 429 | `too_many_requests` | [Rate limited](abuse-protection.md). Wait for `Retry-After` seconds |

Answers are [cached](abuse-protection.md), for 5 minutes by default, so a newly approved or expired version takes that long to reach apps. Check on startup and then every few hours, not continuously.

The download link is valid for 5 minutes. Ask again if it expired.

Call this from native code, such as the main process of an Electron app. The API sends no CORS headers, so a web page on another origin cannot read the answer.

## Verify before installing

distrobin checks the signature on upload, but an app that trusts the answer blindly is not protected if the server is compromised. Ship the public key inside the app and:

1. Check that `version` is newer than the running one, so that an old signed build cannot be pushed back.
2. Compute the SHA-256 of the downloaded file.
3. Build this message, each line ending in `\n`, with your own identifier and platform:

   ```
   distrobin-update-v1
   {identifier}
   {version}
   {platform}
   {arch}
   {sha256}
   ```

4. Verify `signature` (base64, Ed25519) over that message with the embedded public key.

Use `version` and `arch` exactly as returned. The changelog is not signed.

### Example in Node.js

```js
import { createHash, createPublicKey, verify } from 'node:crypto'
import { createReadStream } from 'node:fs'
import { gt } from 'semver'

const identifier = 'com.company.app'
const publicKey = createPublicKey(`-----BEGIN PUBLIC KEY-----
paste your public key here
-----END PUBLIC KEY-----`)

async function sha256Of(path) {
  const hash = createHash('sha256')
  for await (const chunk of createReadStream(path)) hash.update(chunk)
  return hash.digest('hex')
}

export async function isTrusted(update, downloadedFile, { platform, current }) {
  if (!update.signature || !gt(update.version, current)) return false
  const sha256 = await sha256Of(downloadedFile)
  const message = ['distrobin-update-v1', identifier, update.version, platform, update.arch, sha256, ''].join('\n')
  return verify(null, Buffer.from(message), publicKey, Buffer.from(update.signature, 'base64'))
}
```

## Platform limits

| Platform | What an app can do |
|---|---|
| Windows, macOS, Linux | Download and install |
| Android | Download the APK and ask the user to install it |
| iOS | Only notify |

distrobin does not ship a client library, and does not yet speak the formats of Tauri, electron-updater or Sparkle.
