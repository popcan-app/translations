# Questions

What only the maintainer can decide, each with a recommended answer. An answered question moves to docs/DECISIONS.md.

## 1. Which translation platform, if any?

Recommended: none until the second language; pull requests against `locales/<locale>/` reviewed by a native speaker are enough. When volunteers arrive, a self-hosted Weblate (it reads this layout as "JSON nested/flat with ICU") pushing pull requests, so `make check` stays the gate.

## 2. Which languages come first?

Recommended: Russian (the maintainer reviews it), then German, Spanish, Portuguese (Brazil) and one right-to-left language (Arabic or Hebrew) early, to keep RTL working in the kit.

## 3. Should the consumer script move to formula's `shared/`?

`scripts/translations.sh` is copied into each consumer, like cannery's `label.sh`. Recommended: once two consumers use it, move a generic vendoring script into formula's `shared/` (installed byte-identical by `formula sync`) for cannery's label copy and translations' consumers alike, so improvements land once.
