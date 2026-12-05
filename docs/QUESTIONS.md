# Questions

What only the maintainer can decide, each with a recommended answer. An answered question moves to docs/DECISIONS.md.

## 1. Do the kit's built-in default strings get keys here?

Kit components take their strings as props, most through a `labels` object with English defaults (about 130 files in `packages/ui` at label 4ab2bc4: event detail, alias and code cards, storage cleanup, copy/move dialog, VPN, routing and DNS cards). Since 4ab2bc4 several strings the pages used to pass moved into those defaults, so they are no longer in the page namespaces. Recommended: yes, a `ui` namespace keyed `<component>.<label>` exactly as the kit names its label props (`ui.eventDetail.openOnDevice`), extracted from label's default label objects once label exports them under stable names, so the panel passes `labels` built from `ui.<component>.*` and no English default reaches a translated panel. Asked label for that export on 2026-12-05.

## 2. Which translation platform, if any?

Recommended: none until the second language; pull requests against `locales/<locale>/` reviewed by a native speaker are enough. When volunteers arrive, a self-hosted Weblate (it reads this layout as "JSON nested/flat with ICU") pushing pull requests, so `make check` stays the gate.

## 3. Which languages come first?

Recommended: Russian (the maintainer reviews it), then German, Spanish, Portuguese (Brazil) and one right-to-left language (Arabic or Hebrew) early, to keep RTL working in the kit.

## 4. Should the consumer script move to formula's `shared/`?

`scripts/translations.sh` is copied into each consumer, like cannery's `label.sh`. Recommended: once two consumers use it, move a generic vendoring script into formula's `shared/` (installed byte-identical by `formula sync`) for cannery's label copy and translations' consumers alike, so improvements land once.
