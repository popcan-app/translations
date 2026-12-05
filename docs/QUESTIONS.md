# Questions

What only the maintainer can decide, each with a recommended answer. An answered question moves to docs/DECISIONS.md.

## 1. Do strings rendered inside `@popcan/ui` components come from here too?

Kit components render some text themselves (bulk-bar buttons, inspector modes, calendar weekdays, empty-state defaults). Recommended: yes, as a `ui` namespace; the kit takes every such string as a prop with an English default from the vendored module, so label stays dumb (UI-2) and still renders without an app. Until then those strings are English-only.

## 2. Which translation platform, if any?

Recommended: none until the second language; pull requests against `locales/<locale>/` reviewed by a native speaker are enough. When volunteers arrive, a self-hosted Weblate (it reads this layout as "JSON nested/flat with ICU") pushing pull requests, so `make check` stays the gate.

## 3. Which languages come first?

Recommended: Russian (the maintainer reviews it), then German, Spanish, Portuguese (Brazil) and one right-to-left language (Arabic or Hebrew) early, to keep RTL working in the kit.

## 4. Should the consumer script move to formula's `shared/`?

`scripts/translations.sh` is copied into each consumer, like cannery's `label.sh`. Recommended: once two consumers use it, move a generic vendoring script into formula's `shared/` (installed byte-identical by `formula sync`) for label and translations alike, so improvements land once.
