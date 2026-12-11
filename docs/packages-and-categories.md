# Packages and categories

A **package** is one app or binary you distribute. It holds the [versions](versions.md). Only admins create, edit and delete packages and categories.

## Packages

- The name has 1 to 100 characters and is unique.
- The **About** text is optional: plain text up to 2000 characters, shown under the package name.
- The category is optional. Packages without one are listed under **Uncategorized**.
- Use the search field on **Packages** to filter by name.
- A package can only be deleted after its versions are deleted. Its publish keys stop working.

![Packages grouped by category](images/packages.png)

The package page has these tabs:

| Tab | Visible to | Content |
|---|---|---|
| Versions | everyone | The [versions](versions.md) |
| Publish keys | admins | [Publishing from CI](publishing.md) |
| Updates | admins | [App updates](app-updates.md) |

## Categories

Categories group packages on the home page. Manage them under **Categories**.

- The name has 1 to 100 characters and is unique.
- The order is a number from 0 to 9999. The lowest comes first.
- A category that still has packages cannot be deleted.

![List of categories with their order](images/categories.png)

## Package logo

Open the package and choose **Logo**. PNG, JPEG or WebP, up to 1 MB. SVG is not accepted, because it can carry scripts.
