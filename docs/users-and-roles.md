# Users and roles

There is no public sign-up. The first `superadmin` is created by the API on startup from the [`ADMIN_*` variables](configuration.md), only while there are no users, and everyone else is registered by an admin.

## Roles

| Role | Can |
|---|---|
| `guest` | See all packages, see and download approved versions |
| `tester` | Also see versions in any status, upload, edit, approve, refuse, expire and [mark them as stable](versions.md#overview-and-stable-versions) |
| `admin` | Also manage categories, packages, publish keys and update settings, delete versions, register users and change roles |
| `superadmin` | Also change the [branding](branding.md) |

Access is not separated by package: a role applies to the whole installation.

## Managing users

Admins find them under **Users**:

- Register an account with name, email and password (8 to 128 characters). New accounts are `guest`.
- Change a role. It takes effect on the next request of that user.
- Delete an account (superadmins only). The person is signed out on their next request, and the email can be registered again.
- The list is paginated, 20 per page.

![List of users and their roles](images/users.png)

Two rules protect the installation:

- Nobody can change or delete their own account from the list.
- Only a `superadmin` can grant `superadmin`, change a `superadmin` or delete any account.

## Changing your password

Everyone, whatever the role, uses **Change password** in the header. It asks for the current password and a new one (8 to 128 characters). Sessions that are already open stay valid until they expire, so there is no way yet to sign out other devices. Nobody can reset the password of another user. If someone forgets theirs, a superadmin has to delete the account and register it again.

## Sessions

Signing in sets an HTTP-only, same-site cookie that lasts 8 hours. Passwords are stored as Argon2id hashes.

Sign-in attempts are [rate limited](abuse-protection.md).
