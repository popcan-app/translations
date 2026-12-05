# androidgen

Renders Android string resources from a valid catalog: `values/translations.xml` for the source and `values-<qualifier>/translations.xml` per other locale (`pt-BR` is `values-pt-rBR`, `zh-Hant-TW` is `values-b+zh+Hant+TW`). Pure and deterministic.

- Only namespaces in `targets.android`. Resource names are `<namespace>_<key>` with dots as `_` and camelCase as snake_case; a collision is a problem.
- Arguments become positional `%N$s` (numbers `%N$d`), numbered by first appearance in the source message, so translations may reorder them; `%` is doubled in messages with arguments.
- A message that is one `plural` becomes `<plurals>` with an `<item>` per category and `#` as `%N$d`.
- Text is escaped for aapt: `& < >` as entities, `' " \` and newlines backslash-escaped, a leading `@` or `?` escaped. Only `<b>`, `<i>`, `<u>` tags pass through.
- Not expressible, reported as `ErrUnsupported` per key: `select`, `selectordinal`, `date`, `time`, `percent`, exact plural cases, plurals inside a larger message, other tags.
- Partial locales get only the keys they have; Android falls back to `values/`.
