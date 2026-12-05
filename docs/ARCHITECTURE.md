# Architecture

```
locales/meta.json ─┐
locales/<l>/<ns>.json ─► internal/catalog ─► internal/tsgen ──────► gen/ts/...
locales/en/<ns>.notes.json ┘   │  uses         internal/androidgen ─► gen/android/...
                               └─ internal/icu
cmd/strings: check | gen | fmt | keys
consumers: scripts/translations.sh (copy of scripts/vendor.sh) ─► vendored gen/<target> + TRANSLATIONS_VERSION
```

## Packages

- `internal/icu` parses one message into an AST (text, arguments, `#`, tags), rejects what formatjs and Android cannot both express, and derives its signature: argument names with classes (text, number, date, select with its keys) and tags. Pure, bounded (4 KiB, depth 8).
- `internal/catalog` reads `locales/` through an `fs.FS`: `meta.json`, every locale directory, every namespace file. It decodes JSON token by token to catch duplicate keys, requires the canonical form, lints text, parses every message, checks plural categories per locale and compares every locale to the source (keys, signatures, plural shape). It returns sorted problems, never stops at the first.
- `internal/tsgen` renders the TypeScript module: locale list and info, `MessageKey`, `MessageArgs`, `MessageTags`, helper types, and one object of raw ICU strings per locale.
- `internal/androidgen` renders Android resources: positional format arguments in the order of the source message, `<plurals>` for whole-message plurals, escaping for aapt. Messages it cannot express (select, dates, percent, exact plural cases, tags other than b/i/u) are errors, so only namespaces listed in `targets.android` must avoid them.
- `cmd/strings` wires them to the file system and compares or writes `gen/`.

## Guarantees

- Output is deterministic: sorted namespaces, keys, locales, arguments; no clock, no map order.
- `strings check` fails when any locale has a problem, when an Android target cannot be rendered, or when a file under `gen/ts` or `gen/android` differs from what `gen` would write (including extra files).
- A consumer that vendored `gen/<target>` at a commit gets exactly the files of that commit; `scripts/translations.sh check` fails on any hand edit or extra file.
