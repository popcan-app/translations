# Format

## Files

- `locales/meta.json`: the source locale, every locale with its names, text direction, CLDR plural categories (cardinal and ordinal) and status, and which namespaces each generated target receives.
- `locales/<locale>/<namespace>.json`: one flat JSON object per namespace per locale. `en` is the source; every other locale has the same files and keys.
- `locales/en/<namespace>.notes.json` (optional): a note for translators per key, for keys whose meaning is not obvious from the English alone.

A namespace is a lowercase word (`inbox`, `common`, `device`). The full key of a message is `<namespace>.<key>`, for example `inbox.empty.title`.

## Keys

- Dotted segments, each `[a-z][a-zA-Z0-9]*`: `filter.all`, `empty.title`, `approval.allowOnce`.
- Grouped by where the string appears, not by its English wording: `toolbar.search`, `empty.title`, `row.menu.rename`. A key keeps its name when the English changes.
- No key is a prefix of another (`empty` and `empty.title` cannot both exist).
- Keys are sorted (byte order) and unique within a file; `strings fmt` rewrites files canonically (two-space indent, sorted, trailing newline).

## Messages

Values are ICU MessageFormat strings, the subset formatjs and Android can both express:

- plain text; `'` is literal unless it starts a quote before `{`, `}`, `#`, `<` or another `'` (`''` is one apostrophe), as in ICU;
- arguments: `{name}`, `{n, number}`, `{d, date, short}`, `{t, time, short}`;
- `{count, plural, one {# app} other {# apps}}`, `{place, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}` with `=N` exact cases allowed;
- `{kind, select, phone {Phone} tablet {Tablet} other {Device}}`; `other` is required in every plural, selectordinal and select;
- tags for rich text: `<b>bold</b>`, `<link>open settings</link>`; tag names are `[a-z][a-zA-Z0-9]*`, no attributes, always closed.

Every locale's message must use exactly the same argument names with the same types, and the same tags, as `en`. Plural and selectordinal messages list every category of the locale (from `meta.json`), and no other category.

No leading or trailing whitespace (except in keys whose last segment is `separator` or ends in `Separator`, such as `" · "`), no control characters other than `\n`, no bidi control characters, no empty messages.

## What is a string

User-visible interface text: titles, headings, labels, buttons, menu items, tabs, placeholders, tooltips, `aria-label`s, empty states, errors, confirmations, status words, units, relative times. Not: demo or sample content shown in stories (app names, people, message bodies, numbers), brand names on their own (`Popcan`), code, ids, log messages.
