# Consuming translations

Nothing is published (LIC-3). A consumer vendors one generated target at a pinned commit, the same way cannery vendors label.

## Vendoring

1. Copy [scripts/vendor.sh](../scripts/vendor.sh) to the consumer's `scripts/translations.sh` and set the two defaults at its top, or export them from the Makefile:
   - `TRANSLATIONS_TARGET`: `ts` or `android`
   - `TRANSLATIONS_DEST`: where the files go, a directory holding nothing else
2. Add Makefile targets:

   ```make
   translations:
   	TRANSLATIONS_TARGET=ts TRANSLATIONS_DEST=web/src/translations bash scripts/translations.sh vendor ../translations

   check: ... translations-check
   translations-check:
   	TRANSLATIONS_TARGET=ts TRANSLATIONS_DEST=web/src/translations bash scripts/translations.sh check
   ```

3. `make translations` with a checkout of `popcan-app/translations` beside the repository vendors `gen/<target>` at its `HEAD` (or `TRANSLATIONS_REF`), and writes `TRANSLATIONS_VERSION` (commit, target, tree hash). Commit the result.
4. `scripts/translations.sh check` runs in `make check`: it fails when a vendored file was edited, added or removed by hand.
5. `scripts/translations.sh drift ../translations` fails when `gen/<target>` changed in translations since the pinned commit. Run it in the nightly CI job with translations checked out at `HEAD` (`SIBLINGS=head`, REL-4) through the `TRANSLATIONS_DEPLOY_KEY` deploy key, so drift shows before the next bump.
6. The registry entry of the consumer lists `translations` in `deps` (LIC-4); exclude the vendored directory from formatters and linters, as generated code (STYLE-7).

## Web (popcan panel): `ts`

- `messages.ts`: `locales`, `sourceLocale`, `localeInfo` (name, native name, `dir`, `complete`), `MessageKey`, `MessageArgs`, `MessageTags`, `ArgsOf<K>`, `TagsOf<K>`, `Messages`, `PartialMessages`.
- `locales/<locale>.ts`: the default export is that locale's messages, raw ICU strings; the source locale is a full `Messages`, others are `PartialMessages` (fall back to `en`). Import them lazily per locale.
- Format with an ICU MessageFormat implementation (`intl-messageformat` is the reference: its tags map to `MessageTags`). A typed helper:

  ```ts
  function t<K extends MessageKey>(key: K, ...args: K extends keyof MessageArgs ? [MessageArgs[K]] : []): string
  ```

- Set `dir` on the root from `localeInfo[locale].dir`.
- Kit components stay dumb (UI-2): the app formats, the component receives strings as props.
- Kit defaults: `ui.<component>.*` mirrors label's `<component>Labels` (docs/DECISIONS.md 11). Build each component's `labels` (or `text`, or `*Label` props) from those keys: a string label is `t(key)`, a function label is `(count) => t(key, { count })` with the same argument names. A select with a `none` key takes `"none"` where the kit function received a missing value.

## Device system app: `android`

- `values/translations.xml` (English, the default) and `values-<qualifier>/translations.xml` per other locale; vendor them into a resource directory of their own (for example `apps/device/res-translations/`) and pass it to aapt2 next to `res/`.
- Only the namespaces in `meta.json` `targets.android` are rendered (`common`, `device` today). Names are `<namespace>_<key in snake case>`: `device.recents.clearAll` becomes `R.string.device_recents_clear_all`.
- Arguments are positional in the order they first appear in the English message (`%1$s`, numbers `%1$d`); whole-message plurals become `<plurals>` used with `getQuantityString(id, count, count)`.
- Strings that must not be translated (the app name, certificates) stay in the app's own `res/values/strings.xml` with `translatable="false"`.

## Server-side strings (Go)

The Go server needs few strings (notification texts, emails). When it needs them, a `go` target is added here (docs/PLAN.md) rather than each consumer parsing `locales/` on its own (MOD-10).
