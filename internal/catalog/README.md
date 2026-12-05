# catalog

Loads and validates `locales/` from an `fs.FS`. Pure apart from reading that file system.

`Load` returns the catalog and every problem found, sorted by path, key and message; a catalog with problems must not be rendered. It checks:

- `meta.json`: known fields only, source locale present and complete, locale codes `language[-Script][-REGION]`, names, `dir`, CLDR categories with `other`, `status` `complete` or `partial`, target namespaces that exist;
- the tree: only locale directories of `meta.json`, only `<namespace>.json` files (and `<namespace>.notes.json` in the source locale), regular files only;
- each file: UTF-8, at most 1 MiB and 10,000 keys, a flat object of strings, no duplicate key, canonical form (`Encode`);
- keys: dotted `[a-z][a-zA-Z0-9]*` segments, no key that is also a group;
- messages: non-empty, no leading, trailing or double spaces, no control characters but `\n`, no bidi controls, separators or BOM, valid ICU (`internal/icu`), exactly the locale's plural and ordinal categories;
- other locales against the source: no namespace or key the source lacks, every key when `complete`, equal signatures, equal whole-message plural shape;
- notes: only for existing keys, non-empty, at most 1000 bytes.

`Decode` and `Encode` are the file format: `Decode` keeps file order and rejects duplicates; `Encode` sorts and writes the canonical form, so `Decode(Encode(x))` round-trips (`FuzzDecode`). `Load` never panics on any file content (`FuzzLoad`).
