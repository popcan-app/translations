# Agent guide

Read [docs/RULES.md](docs/RULES.md) first: the rules of every popcan-app repository, synced from formula. Then [docs/PLAN.md](docs/PLAN.md) and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md). [docs/DECISIONS.md](docs/DECISIONS.md) records what was decided and why; [docs/QUESTIONS.md](docs/QUESTIONS.md) lists what the maintainer still has to decide, each with a recommended answer.

translations holds every user-visible string of Popcan: the web panel (`popcan`, whose screens are designed in label's Storybook pages) and the device image's system app (`device`). label never depends on it (docs/DECISIONS.md 10). The portal (`portal`, private) keeps its own strings in its own repository, English only for now; translations has no portal namespace. It validates every locale against English and generates typed outputs consumers vendor at a pinned commit: a TypeScript module for the web and Android `strings.xml` resources for the device. It never formats messages at runtime, never reads a consumer's code and never publishes anything.

Status: English only (`en`, 41 namespaces, about 4,850 messages: label's pages and kit `<component>Labels` at 8e4de9a, the device app, and the popcan panel strings that went beyond the design). The `strings` tool (`check`, `gen`, `fmt`, `keys`), the generated `gen/ts` and `gen/android`, the vendoring script and its test exist. No second locale, no translation review tooling beyond pull requests, popcan (`ts`) and device (`android`) vendor it. Run `make check` before considering a change done.

## Layout

- `locales/meta.json`: locales (names, direction, plural categories, status) and which namespaces each target gets
- `locales/<locale>/<namespace>.json`: messages; `locales/en/<namespace>.notes.json`: notes for translators
- `gen/ts`: `messages.ts` (keys, argument and tag types, locale info) and `locales/<locale>.ts`; generated, committed
- `gen/android`: `values[-<qualifier>]/translations.xml`; generated, committed
- `cmd/strings`: the CLI, the only composition root
- `internal/icu`: ICU MessageFormat parser and signatures; `internal/catalog`: loading and validation; `internal/tsgen`, `internal/androidgen`: renderers
- `scripts/vendor.sh`: reference copy of the consumer script; `scripts/vendor_test.sh` tests it
- `docs/FORMAT.md`: the file format; `docs/CONSUMING.md`: how consumers vendor and use the outputs

Go module `github.com/popcan-app/translations`.

## Commands

- `make check`: lint, vet, `go test -race`, linux vet, build, `strings check` (every locale valid, `gen/` fresh), the vendoring test, `formula check`
- `make gen`: regenerate `gen/` after changing `locales/`
- `make fmt`: gofumpt/goimports and the canonical form of every locale file
- `make fuzz`, `make vuln`, `make check-fast`

## Rules for this repository

- Source available under the PolyForm Shield License 1.0.0, never "open source" (LIC-2, docs/DECISIONS.md 14). Text or data from elsewhere keeps its licence and is listed in `NOTICE` (LIC-5).
- `locales/` is the only source; `gen/` changes only through `make gen` (GEN-1, GEN-2).
- A change to `en` that renames or removes a key updates every consumer's vendored copy and its uses in the same piece of work (MOD-9). Reword freely; rename keys only when the meaning changed.
- Translations are reviewed like code: a message must keep the arguments, tags and plural shape of `en`; `strings check` enforces it, the reviewer checks the meaning (docs/PLAN.md, "Review flow").
- Untrusted input here is the content of `locales/` (pull requests from translators): `internal/icu` and `internal/catalog` are the boundary (SEC-2); they cap sizes and depth, never panic, and have fuzz targets.
- Generated outputs never contain executable code built from messages: TypeScript gets string literals encoded by `encoding/json`, Android gets XML-escaped text with only `<b>`, `<i>`, `<u>`.
