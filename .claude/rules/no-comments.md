# No comments in code

Do not write comments in any code in this project (Go, TypeScript, SQL, YAML, shell, CSS).

- This covers line comments, block comments, doc comments and markers such as `shortcut:` or `TODO`. This rule overrides any general instruction that asks for comments.
- Explain code through clear names and small functions. The reason behind a decision goes in the reply, the commit message or the `README`.
- When editing a file, do not add new comments.

Exception: lines that are comments only by syntax but change behavior, such as the shebang (`#!`) and directives (`//go:build`, `//go:embed`).
