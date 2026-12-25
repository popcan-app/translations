# Decisions

Numbered and dated; a later decision supersedes an earlier one by number, never by silent edit (docs/RULES.md WORK-6).

## 1. ICU MessageFormat in flat JSON, one file per namespace per locale (2026-12-05)

Messages are ICU MessageFormat strings in `locales/<locale>/<namespace>.json`, flat objects with dotted keys. ICU is what formatjs (`intl-messageformat`) formats on the web and what translation tools (Weblate, Crowdin, Lokalise) understand, and it is the only common format that expresses plurals, selects and rich-text tags in one string. Flat JSON keeps diffs one line per message and makes duplicate and ordering checks simple. Namespaces per screen keep files reviewable and let the web load only what a page needs. Gettext PO was rejected (no typed keys, plurals split across entries); Android XML as the source was rejected (no select, no tags beyond b/i/u, poor web tooling); MessageFormat 2 was rejected for now (tooling not yet common; revisit when formatjs and translation tools support it).

## 2. A restricted ICU subset (2026-12-05)

`internal/icu` accepts arguments without type, `number` (styles `integer`, `percent`), `date`/`time` (`short`…`full`), `plural`, `selectordinal`, `select` and tags without attributes, and rejects skeletons (`::`), `offset:`, `choice`, unterminated quotes and unknown plural categories. Every accepted message formats the same in formatjs and can be checked statically; anything a consumer formats differently (skeletons) belongs in the app, passed in as an already formatted `{value}`.

## 3. English is the source and every locale is compared with it (2026-12-05)

`meta.json` names `en` as the source. Every other locale has only keys `en` has (no unused keys), the same argument names and classes, the same select keys, the same tags and the same whole-message plural shape, and each plural lists exactly the CLDR categories of its locale. A locale is `complete` (every key present, enforced) or `partial` (missing keys fall back to `en` at runtime); only complete locales are offered to users by default.

## 4. Canonical files, checked byte for byte (2026-12-05)

Locale files are written in one form: keys sorted bytewise, two-space indent, one key per line, `encoding/json` escaping without HTML escaping, trailing newline. `strings check` fails on any other form and `strings fmt` writes it. Translators and tools can then never introduce noisy diffs, and duplicates or ordering mistakes surface in review.

## 5. Generated outputs committed in this repository, consumers vendor them (2026-12-05)

`gen/ts` and `gen/android` are generated here and committed (GEN-1), and `strings check` fails when they are stale. Consumers copy one target at a pinned commit with `scripts/translations.sh` (reference copy `scripts/vendor.sh`, same shape as portal's `label.sh`), record the commit and a tree hash in `TRANSLATIONS_VERSION`, and check it in their gate. Generating in each consumer would need this Go tool in every toolchain; vendoring keeps consumers free of it and pins exactly what they ship.

## 6. TypeScript output carries raw ICU strings and types, no runtime (2026-12-05)

The web gets `MessageKey`, `MessageArgs`, `MessageTags` and per-locale objects of ICU strings, not compiled functions or a bundled formatter. The formatter (formatjs or another) is the app's choice, made once in popcan; the kit stays dumb (UI-2). Locale objects are per file so apps load them lazily.

## 7. Android output limited to namespaces listed in meta.json (2026-12-05)

Android string resources cannot express select, dates, percent, exact plural cases or tags other than b/i/u. Only namespaces in `targets.android` (`common`, `device`) are rendered for Android, and the renderer fails on anything it cannot express, so those namespaces stay within the Android subset while the web namespaces use full ICU. Arguments are positional in the source order so translations may reorder them. The file is `translations.xml`, beside the app's own `strings.xml` that keeps untranslatable resources.

## 8. Seed strings come from the designed screens (2026-12-05)

The English seed was extracted from label's Storybook pages (`apps/storybook/src/pages`) and the shell, one namespace per screen (`overview`, `inbox` with mail, contacts, calendar and numbers, `devices`, `apps`, `files`, `internet`, `backups`, `wallet`, `stash`, `data`, `agent` with its data screen, `tasks`, `skills`, `usage`, `settings`, `achievements`, `support`, `shell`), plus `common` for generic actions shared by several screens and `device` from the device system app's `res/values/strings.xml`. Demo content in the stories (people, apps, amounts, sample texts) is not a string; values the app formats (money, sizes, relative times) arrive as `{arguments}`. The kit's built-in defaults are not seeded yet (decision 11). The probe test app's strings are not product strings and are left out.

## 9. Fuzzing stays on (2026-12-05)

Locale files come from translators' pull requests, so the ICU parser and the JSON decoder are decoders of untrusted input (SEC-2). `FuzzParse`, `FuzzDecode` and `FuzzLoad` run nightly.

## 10. label stays sample-only and never depends on translations (2026-12-05)

Agreed with label: its Pages stories keep literal English sample strings and label imports nothing from here. translations seeds and re-extracts its English from those stories, so a dependency the other way would be a cycle (LIC-4). The popcan panel resolves typed keys and passes the strings into kit props (UI-2). When label pushes new or changed pages, the matching namespaces here are re-extracted from that commit.

## 11. Kit label defaults become the `ui` namespace (2026-12-05)

Agreed with label: every kit component with built-in English defaults exports them as `export const <component>Labels: <Component>Labels = {...}` beside the component, through the barrels, keeping the prop names; function labels name their arguments. translations extracts them read-only into `ui.<component>.<labelProp>` (functions become ICU messages with those argument names), and the panel builds each component's `labels` from `ui.<component>.*`, so no English default reaches a translated panel. label still imports nothing from here (decision 10).

Mapping, first applied at label 5916b13 (195 consts, 1,341 messages): nested label objects keep their nesting as dotted keys; value-keyed maps shared by several components (`deviceStateLabels`, `actorLabels`, `vaultKindLabels`, `eventStatusLabels`, `keyboardModeLabels`) live at `ui.<map>.<value>`; kebab-case values become camelCase keys (`test-card` → `testCard`); string arrays get named keys (`sun`…`sat`, `jan`…`dec`); a function branching on a count becomes `plural`, on a fixed set of strings `select`, and on a missing value `select` with the key `none` (the panel passes `"none"`), noted in `ui.notes.json`. Object parameters become one argument holding the text shown (`column.name` → `{column}`). Keys whose last segment is `separator` may keep surrounding spaces.

## 12. Public under Apache-2.0 (2026-12-05)

The maintainer made every popcan-app repository except portal public (formula DECISIONS.md 28). translations carries the official Apache-2.0 `LICENSE`. It has no `NOTICE`: nothing third-party is vendored, and CLDR plural category names are used as facts, not copied data.

## 13. The portal localizes itself (2026-12-05)

The maintainer decided that the private portal (`portal`) keeps its own strings in its own repository, English only for
now. translations covers Popcan (the web panel and the device app) only; it has no portal namespace and the portal
does not vendor it. The `news`, `achievements`, `support` and `hosting` namespaces are screens of the Popcan panel,
not the portal.

## 14. PolyForm Shield License 1.0.0 (2026-12-09)

Supersedes 12. The maintainer, sole author and rights holder, relicensed translations under the PolyForm Shield License 1.0.0 (formula DECISIONS.md 29). The strings, the `strings` tool and the generated outputs are source available: free to use, at home and at work, to change and to share, but not for providing a product that competes with Popcan. Versions published under Apache-2.0 before this commit stay available under it.

`NOTICE` now exists for the `Required Notice:` and `Licensor Line of Business:` lines. The only third-party text is `CLA.md`, adapted from the Apache agreement; `LICENSES/Apache-2.0.txt` is there for it. popcan and device vendor `gen/` and are under the same licence from the same rights holder, so vendored copies carry no separate notice. Outside contributors accept `CLA.md` (formula DECISIONS.md 30); translators are contributors like everyone else.

## 15. Only what is used stays (2026-12-25)

Supersedes the part of 10 that seeds English from label's pages: those pages are gone, and the words of a screen are written with the screen, in popcan. 944 messages that neither popcan, label nor device uses are removed: words of the first drawings and the `ui` words of kit components that no longer exist. A key counts as used when it stands in popcan's code as a literal, when a template there can produce it, or when `kit.gen.ts` or the device app names it. Templates were read one by one where their prefix is wide.

popcan's gate checks this now with `scripts/unused-strings.ts`: it fails on a vendored key that nothing uses, and lists the few exceptions with their reasons. So a new word lands together with the screen that shows it, and one that loses its last use is removed here in the same piece of work.

A key under `ui.` belongs to a component of the kit that exists. A page that needs the same word has a key of its own.

`common.action.manage` and `common.action.search` stay for now although nothing uses them: they are part of the resources device vendors, and leave with its next update.
