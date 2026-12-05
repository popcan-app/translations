# strings

The repository's CLI and only composition root. `strings [-root dir] <command>`:

- `check`: load `locales/`, report every problem (`locales/<file>: <key>: <problem>`, sorted), render every target and fail when a file under `gen/ts` or `gen/android` differs from it or is not generated. Exit 1 on any problem.
- `gen`: write `gen/ts` and `gen/android`, removing files there that are no longer generated. Refuses to write when `locales/` has problems.
- `fmt`: rewrite every locale and notes file in canonical form; fails on files that are not flat JSON objects of strings or have duplicate keys.
- `keys`: print every key of the source locale, one per line, sorted.

Reads at most 1 MiB per file. Writes only under `-root`.
