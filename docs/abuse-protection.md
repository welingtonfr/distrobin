# Abuse protection

## Rate limits

| Route | Per client address |
|---|---|
| Sign in | 20 per minute |
| [Update check](app-updates.md) | 120 per minute |

Beyond that the API answers `429` with the code `too_many_requests` and a `Retry-After` header. The limits are fixed, and each API instance counts on its own. IPv6 clients are counted by `/64` network.

## Cache

Update checks are cached for 5 minutes, so repeated questions do not reach the database. The price: an approved, expired or deleted version takes up to that long to reach your apps. A download link already handed out stays valid for another 5 minutes.

Change it with `UPDATE_CACHE_TTL`, such as `30s` or `10m`; `0` turns the cache off. Restarting the API empties it.

## Behind a reverse proxy

By default the address comes from the connection. Behind a proxy that is the proxy itself, so all users would share one limit.

Set `CLIENT_IP_HEADER` to the header your proxy fills with the real address, such as `X-Real-IP`, `X-Forwarded-For` (the last entry is used) or `CF-Connecting-IP`.

Set it only if the proxy always overwrites or appends that header and the API cannot be reached without going through it. Otherwise anyone can forge it.

## What this does not cover

An address is not an identity: a whole company can share one, and a botnet has thousands. For a public instance:

- Put a CDN or WAF in front. That is what handles a real DDoS.
- Downloads go straight to the bucket and a link can be reused while it is valid, so these limits do not cap traffic. Prefer a provider without egress fees, such as Cloudflare R2, or set a billing alert.
