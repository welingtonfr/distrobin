# HTTP API

Behind the web interface or the reverse proxy, the routes start with `/api`. The API itself serves them without the prefix.

## Authentication

| Kind | How | Used by |
|---|---|---|
| Session | Cookie set by `POST /auth/login` | People, through the web interface |
| Publish key | `Authorization: Bearer dbp_…` | `/publish/*` only |
| None | | Branding, update checks |

The column **Who** below is the minimum [role](users-and-roles.md).

## Session and users

| Route | Who | Body |
|---|---|---|
| `POST /auth/login` | anyone | `email`, `password` |
| `POST /auth/logout` | anyone | |
| `GET /auth/me` | guest | |
| `POST /auth/register` | admin | `name`, `email`, `password` |
| `GET /users?page=1` | admin | |
| `PATCH /users/{id}/role` | admin | `role` |
| `DELETE /users/{id}` | superadmin | |
| `PUT /auth/password` | guest | `current`, `new` (8 to 128 characters). Rate limited like the login |

## Categories

| Route | Who | Body |
|---|---|---|
| `GET /categories`, `GET /categories/{id}` | guest | |
| `POST /categories` | admin | `name`, `order` |
| `PUT /categories/{id}` | admin | `name`, `order` |
| `DELETE /categories/{id}` | admin | |

## Packages

| Route | Who | Body |
|---|---|---|
| `GET /packages`, `GET /packages/{id}` | guest | |
| `POST /packages` | admin | `name`, `description` (optional, up to 2000 characters), `categoryId` (or `null`) |
| `PUT /packages/{id}` | admin | `name`, `description`, `categoryId` (or `null`) |
| `DELETE /packages/{id}` | admin | |
| `GET /packages/{id}/logo` | guest | |
| `POST /packages/{id}/logo/upload` | admin | |
| `POST /packages/{id}/logo/complete` | admin | |
| `PUT /packages/{id}/updates` | admin | `enabled`, `identifier`, `publicKey` |

## Embedding

Query `token` is required. See [Embedding](embedding.md).

| Route | Returns |
|---|---|
| `GET /embed/packages` | Packages with an approved version |
| `GET /embed/packages/{id}` | One of them |
| `GET /embed/packages/{id}/logo` | Redirects to the logo |
| `GET /embed/packages/{id}/versions` | The stable and latest approved files |
| `GET /embed/versions/{id}/download` | Redirects to an approved file |

Errors: `catalog_unavailable` (404, embedding is off) and `embed_token_invalid` (401).

## Versions

| Route | Who | Body |
|---|---|---|
| `GET /packages/{id}/versions` | guest | query `limit` (tags per page, default 50, max 100) and `before` (cursor: the lowest version id of the last tag returned). Returns `{ "items": [...], "next": "..." }`; pass `next` as `before` to get the following page, and it is absent on the last one. A page holds every file of its tags |
| `GET /packages/{id}/versions/highlights` | guest | One approved file for each platform, architecture and extension: the stable one, or else the latest uploaded. When the latest uploaded is not the stable one, both are returned, stable first |
| `GET /versions/{id}` | guest | |
| `GET /versions/{id}/download` | guest | |
| `POST /versions/{id}/share` | guest | Returns `{code, expiresAt}`, valid for 7 days |
| `GET /share/{code}` | public | Redirects to the download. Rate limited |
| `POST /packages/{id}/versions` | tester | `tag`, `platform`, `arch`, `filename`, `changelog` |
| `POST /versions/{id}/complete` | tester | |
| `PUT /versions/{id}` | tester | `tag`, `changelog` |
| `PATCH /versions/{id}/status` | tester | `status` |
| `PUT /versions/{id}/stable` | tester | `stable` (boolean). Applies to every file with the same tag. Only approved versions can be marked |
| `DELETE /versions/{id}` | admin | |

Guests only get approved versions. A version's `next` lists the statuses `PATCH /versions/{id}/status` accepts from its current one, and is absent when there are none.

### Uploading a file

1. Create the version. The answer has `version` and `uploadUrl`.
2. `PUT` the file to `uploadUrl`.
3. Call `complete`.

Logos follow the same three steps.

## Publish keys

| Route | Who | Body |
|---|---|---|
| `GET /packages/{id}/keys` | admin | |
| `POST /packages/{id}/keys` | admin | `name`, `days` (1 to 365), `neverExpires` (replaces `days`), `autoApprove`. `expiresAt` is `null` when it never expires |
| `DELETE /keys/{id}` | admin | |
| `POST /publish/versions` | publish key | `tag`, `platform`, `arch`, `filename`, `changelog`, `stable` (optional) |
| `POST /publish/versions/{id}/complete` | publish key | `signature`, optional |

`POST /publish/versions` also returns the `identifier` of the package, which is part of the [signed message](app-updates.md#verify-before-installing).

## Branding

| Route | Who | Body |
|---|---|---|
| `GET /settings`, `GET /settings/logo` | anyone | |
| `PUT /settings` | superadmin | `name`, `color` |
| `POST /settings/logo/upload` | superadmin | |
| `POST /settings/logo/complete` | superadmin | |
| `DELETE /settings/logo` | superadmin | |

## Updates

| Route | Who |
|---|---|
| `GET /updates/{identifier}?platform=&arch=&current=&format=` | anyone |

See [App updates](app-updates.md).

## Errors

```json
{ "code": "package_in_use", "message": "the package still has versions" }
```

Browsers sending a write request from another origin get a `403` in plain text.

| Status | Code |
|---|---|
| 400 | `invalid_json`, `invalid_user`, `invalid_role`, `invalid_name`, `invalid_description`, `invalid_order`, `unknown_category`, `unknown_package`, `invalid_logo`, `invalid_settings`, `invalid_token_input`, `invalid_version`, `not_semver`, `invalid_signature`, `invalid_update_query`, `invalid_public_key`, `invalid_identifier` |
| 401 | `unauthenticated`, `invalid_credentials`, `invalid_publish_token` |
| 403 | `forbidden`, `own_role`, `role_denied` |
| 404 | `user_not_found`, `category_not_found`, `package_not_found`, `version_not_found`, `token_not_found`, `no_logo`, `updates_unavailable` |
| 409 | `email_taken`, `category_name_taken`, `category_in_use`, `package_name_taken`, `package_in_use`, `tag_taken`, `file_missing`, `logo_missing`, `invalid_transition`, `signed_tag`, `identifier_taken` |
| 413 | `file_too_large` |
| 429 | `too_many_requests` |
| 500 | `internal_error` |
