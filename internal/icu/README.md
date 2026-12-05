# icu

Parses one ICU MessageFormat message into an AST and derives its signature. Pure: no I/O, no state.

Accepts: text with ICU apostrophe quoting (`''` is `'`; `'` before `{ } # < > |` starts a quoted literal), `{name}`, `{n, number[, integer|percent]}`, `{d, date|time[, short|medium|long|full]}`, `plural` and `selectordinal` with CLDR categories and `=N` cases, `select` with `[A-Za-z0-9_-]` keys, `#` inside plural cases (also through nested selects), and tags `<name>…</name>` without attributes. `other` is required in every plural, selectordinal and select.

Rejects: skeletons, `offset:`, `choice`, duplicate cases, unknown categories, unterminated quotes, unclosed or mismatched tags, messages over 4096 bytes (`ErrTooLong`) or nested deeper than 8 (`ErrTooDeep`). Every error wraps `ErrSyntax`, `ErrTooLong`, `ErrTooDeep` or `ErrConflict`; messages name byte offsets, never content beyond the offending token.

`Signature` gives argument names with a class (`text`, `number` for number/plural/selectordinal, `date` for date/time, `select` with its non-`other` keys) and the sorted tag list; an argument used as both `number` and `select` is `ErrConflict`, a plain `{n}` merges into any class. `TopPlural` returns the plural node when the whole message is one `plural`.

Never panics on any input (`FuzzParse`).
