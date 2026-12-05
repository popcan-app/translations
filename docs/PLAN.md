# Plan

Goals, non-goals, phases with their status, follow-ups. Keep it current: a finished phase is marked done in the same change.

## Goals

- One source for every user-visible string of Popcan: the panel, the kit's pages, the device system app.
- Every locale provably consistent with English before it ships: same keys, same arguments, valid plurals.
- Typed, vendored outputs: a wrong key or a missing argument is a compile error in the consumer.
- Adding a language is a pull request of JSON files; reviewing it needs no tool beyond `make check` and a native speaker.

## Non-goals

- A runtime formatter or a published package (LIC-3); consumers format with their own ICU library.
- Machine translation committed without a human review.
- Strings that are data: names, app labels, model output, portal news and achievements (the portal translates those).

## Phases

1. Format, validator, generators, vendoring script, English seed — done (2026-12-05)
2. Consumers vendor it: popcan's web panel (`ts`), the device system app (`android`, replacing its `strings.xml` texts) — done (2026-12-05: popcan aecea67, device ad357a8, both at 96f52b9); open: the deploy-key secrets for CI drift checks
3. `ui` namespace from label's exported `<component>Labels` (decision 11) — done at label 5916b13, refreshed at 8e4de9a (2026-12-05)
6. Re-extract from label's pages at 4ab2bc4 (file dialogs, vault views, calendar event dialog, VPN/routing/DNS cards, comms cards, News and Hosting) — done (2026-12-05); pages re-read at 5916b13 (skills editor and review, camera input card, permissions delta, line, account and level cards) and at 8e4de9a (wallet on the kit, server card, access matrix, route test, file dialogs)
4. Second language (docs/QUESTIONS.md 2) and the first right-to-left language — planned
5. A `go` target when the server needs strings (notifications, emails) — planned

## Adding a language

1. Add the locale to `locales/meta.json`: code (`language[-Script][-REGION]`, as BCP 47: `ru`, `pt-BR`, `zh-Hant`), English name, native name, `dir`, the CLDR cardinal (`plural`) and ordinal categories of the language (from the CLDR plural rules chart; for Russian `["one", "few", "many", "other"]` and `["other"]`), and `"status": "partial"`.
2. Create `locales/<code>/` and copy the namespaces to translate from `locales/en/`; translate the values only, keep keys, `{arguments}`, `<tags>` and `#`. Rewrite every plural with exactly the locale's categories. Read `locales/en/<namespace>.notes.json` for context.
3. `make fmt gen check`. Fix what `strings check` reports; it names the file, the key and the problem.
4. Open a pull request. When every namespace is translated and reviewed, set `"status": "complete"`; `strings check` then refuses missing keys.
5. Consumers pick it up on their next vendoring: the web gets `gen/ts/locales/<code>.ts`, Android gets `values-<qualifier>/translations.xml`.

## Review flow

- Translators work on a branch, one pull request per locale per batch, touching only `locales/<code>/` (and `meta.json` for a new locale). They never edit `en` or `gen/` by hand; `gen/` is regenerated with `make gen` in the same pull request.
- CI (`make check`) must be green: structure, syntax, arguments, tags, plurals, canonical form, fresh `gen/`.
- A reviewer who reads the language checks meaning, tone (short, plain, the panel's voice), consistency with earlier strings in that locale (the same English term translated the same way), length in tight places (buttons, tabs), and that nothing is machine-translated without a read.
- English changes: a pull request that changes an `en` value updates the notes if the context changed; translations of a changed value are marked by the reviewer for re-translation (a locale may go back to `partial` until done). A renamed or removed key updates every consumer in the same piece of work (MOD-9).
- New screens add their keys to `en` first, in the namespace of the screen, with notes where a word is ambiguous out of context.

## Follow-ups

- A `strings stale` command listing keys whose English changed after a translation (needs a recorded source hash per translated key).
- A consumer-side unused-key check: `strings keys` lists keys; consumers can compare with their uses.
- CI drift check in each consumer once it vendors (docs/CONSUMING.md, step 5).
