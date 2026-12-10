# Users and roles

There is no public sign-up. The first `superadmin` is created by the API on startup from the [`ADMIN_*` variables](configuration.md), only while there are no users, and everyone else is registered by an admin.

## Roles

| Role | Can |
|---|---|
| `guest` | See all packages, see and download approved versions |
| `tester` | Also see versions in any status, upload, edit, approve, refuse and expire them |
| `admin` | Also manage categories, packages, publish tokens and update settings, delete versions, register users and change roles |
| `superadmin` | Also change the [branding](branding.md) |

Access is not separated by package: a role applies to the whole installation.

## Managing users

Admins find them under **Users**:

- Register an account with name, email and password (8 to 128 characters). New accounts are `guest`.
- Change a role. It takes effect on the next request of that user.
- The list is paginated, 20 per page.

![List of users and their roles](images/users.png)

Two rules protect the installation:

- Nobody can change their own role.
- Only a `superadmin` can grant `superadmin` or change a `superadmin`.

## Sessions

Signing in sets an HTTP-only, same-site cookie that lasts 8 hours. Passwords are stored as Argon2id hashes.

Sign-in attempts are [rate limited](abuse-protection.md).
