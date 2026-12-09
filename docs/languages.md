# Languages

The interface is available in English (default) and Portuguese. It follows the browser language, and each user can change it on screen.

API errors are JSON with a stable `code` and an English `message`:

```json
{ "code": "tag_taken", "message": "this tag already exists for the package on this platform and architecture" }
```

The interface translates them by `code`.

## Add a language

1. Copy `web/src/i18n/locales/en.ts` to a new file, such as `es.ts`.
2. Translate the values, including `languageName`. Type it as `typeof en`, like `pt-BR.ts`, so that a missing key fails the build.
3. Register it in `locales` in `web/src/i18n/index.ts`.
4. Run `pnpm build`.
