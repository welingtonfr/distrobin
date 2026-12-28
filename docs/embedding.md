# Embedding in another system

distrobin can show its packages inside an `<iframe>` of another application. Visitors do not sign in to distrobin: the other application's backend gives them a short-lived token.

![Embedded package](images/embed.png)

## What visitors get

- The list of packages that have an approved version, grouped by category.
- For each package, the stable version (or the latest approved one) for each platform, with **Download**.

A valid token gives access to every package. There is no restriction per package or per person.

## Set it up

Set these [variables](configuration.md) and restart the API:

| Variable | Value |
|---|---|
| `EMBED_SECRET` | Random text with at least 32 characters, such as `openssl rand -base64 48`. Different from `JWT_SECRET`. Empty turns embedding off |
| `EMBED_ORIGINS` | Origins allowed to show the iframe, such as `https://portal.example.com`. Separate several with commas |

Keep `EMBED_SECRET` in the backend of both systems. Anyone who has it can create tokens, so it must never reach the browser.

## Create the token

The token is a JWT signed with HS256:

| Claim | Value |
|---|---|
| `aud` | `distrobin-embed` |
| `exp` | Expiry, at most 12 hours ahead |

In Node.js, with [`jsonwebtoken`](https://www.npmjs.com/package/jsonwebtoken):

```js
import jwt from 'jsonwebtoken'

const token = jwt.sign({}, process.env.EMBED_SECRET, { audience: 'distrobin-embed', expiresIn: '1h' })
```

Create it only after your application has authenticated the user, and render the iframe with it:

```html
<iframe src="https://releases.example.com/embed?token=TOKEN" width="100%" height="600"></iframe>
```

| Parameter | Values |
|---|---|
| `token` | Required |
| `lang` | `en` or `pt-BR`. Default: the browser language |
| `theme` | `light` or `dark`. Default: the system theme |

To open one package directly, use `/embed/packages/{id}?token=TOKEN`.

If your iframe has a `sandbox` attribute, it needs `allow-scripts allow-same-origin allow-downloads`.

## Limits

- Whoever has the address with a token can use it until it expires, inside or outside your application. Keep the lifetime short.
- A token cannot be revoked on its own. Changing `EMBED_SECRET` invalidates all of them.
- The token is part of the address, so it can show up in the access log of your reverse proxy.
- When the token expires, the visitor has to reload the page of your application to get a new one.
- A download link given by the storage is valid for 5 minutes and does not need the token.

## Requirements

`EMBED_ORIGINS` is enforced by the API when it serves the web interface, as in the [Docker image](deployment.md). If another server serves the frontend, it has to send the `Content-Security-Policy: frame-ancestors` header itself. No other page of distrobin can be shown in a frame of another origin.
