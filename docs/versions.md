# Versions

A version is one file of a package, for one platform and architecture.

| Field | Rules |
|---|---|
| Tag | Up to 50 characters. Must follow SemVer while [updates](app-updates.md) are enabled |
| Platform | `linux`, `windows`, `macos`, `android` or `ios` |
| Architecture | `x64`, `arm64` or `universal` (default) |
| Changelog | Optional, up to 10000 characters |
| File | Up to 500 MB |

The same tag can exist once for each combination of platform, architecture and file extension, so a `.deb` and an `.AppImage` can share a tag. The extension is the last one in the file name, in lowercase (`app.tar.gz` is `gz`).

## Upload

Testers and admins use **Upload version** on the package page, or a [pipeline](publishing.md).

![Upload version form](images/upload.png)

The file goes straight from the browser to the bucket. When it arrives, the server checks the size, computes the SHA-256 and moves the version to `waiting`. The hash is shown on the version.

If the upload was interrupted after the file reached the bucket, the version stays as **Incomplete upload** and can be finished with **Confirm upload**. Otherwise, delete it and upload again.

Versions uploaded in the browser are not signed, so apps are only [notified](app-updates.md) about them.

## Review

```
uploading → waiting → approved → expired
                    ↘ refused
```

| Status | Meaning |
|---|---|
| `uploading` | The upload has not been confirmed |
| `waiting` | Waiting for review |
| `approved` | Available to everyone |
| `refused` | Rejected in review. Final |
| `expired` | Withdrawn after approval. Final |

![Versions waiting for review and approved](images/versions.png)

To publish a refused or expired tag again, an admin has to delete the version first.

## Overview and stable versions

The package page opens on **Overview**, with one card for each platform that has an approved version and the card of your system in front. It shows the stable version or, when none is marked, the latest uploaded one that is approved. Each file has its own **Download** and **Share link**. The full history is under **Versions**.

![Overview of a package](images/overview.png)

If a version was uploaded after the stable one and is approved, the card also offers it as a newer version.

Testers and admins mark an approved version with **Mark as stable**. The mark applies to every file with the same tag: files still waiting for review, or uploaded later, become stable when approved. For each combination of platform, architecture and file extension there is one stable file, so a combination that the new tag does not have keeps the previous one. Unmarking a tag unmarks all of its files. Expiring a version, or changing its tag, removes its mark.

A [pipeline](publishing.md) can ask for the mark with `stable`. It takes effect when the version is approved, and until then the version shows **Stable on approval**.

The [update check](app-updates.md) offers the stable version instead of higher ones.

## Download

**Download** redirects to a link that is valid for 5 minutes. Guests can only download approved versions.

**Share link** copies a link that downloads the version without logging in, for 7 days. Anyone signed in can create one for the versions they can see. A link cannot be revoked: it stops working when it expires or when the version is deleted. Changing `JWT_SECRET` invalidates every link.

> **iOS:** distrobin stores and serves `.ipa` files, but downloading one on an iPhone does not install it. There is no over-the-air installation yet, so install it from a computer (Xcode or Apple Configurator) or with a sideloading tool, using a build signed for your devices. To distribute to external testers, use TestFlight.

## Edit and delete

Testers and admins can edit the tag and the changelog. The tag of a signed version cannot change. Only admins delete versions. Deleting a version also removes its file from the bucket, and this cannot be undone. Files of versions deleted before this behavior existed stay in the bucket until you remove them.
