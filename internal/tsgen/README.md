# tsgen

Renders the TypeScript target from a valid catalog: `messages.ts` and `locales/<locale>.ts`. Pure and deterministic.

- Only namespaces in `targets.ts` (`*` for all); keys are `<namespace>.<key>`.
- `messages.ts`: `sourceLocale`, `locales`, `Locale`, `LocaleInfo`, `localeInfo`, `MessageKey` (union of every key), `MessageArgs` (keys with arguments: text `string | number`, number `number`, date `Date | number`, select its keys `| (string & {})`), `MessageTags` (keys with tags), `ArgsOf`, `TagsOf`, `Messages`, `PartialMessages`.
- `locales/<locale>.ts`: a default-exported object of raw ICU strings; the source is `Messages`, other locales `PartialMessages` with only the keys they have.
- Strings are JSON-encoded without HTML escaping, so no message can break out of its literal.
