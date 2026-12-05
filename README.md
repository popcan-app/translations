# translations

Every user-visible string of Popcan, in ICU MessageFormat, one JSON file per namespace per locale. English is the source and the only locale for now. `make check` validates every locale against English; `make gen` writes the typed outputs consumers vendor:

- `gen/ts/messages.ts` and `gen/ts/locales/<locale>.ts` for the web panel and the kit's pages
- `gen/android/values*/translations.xml` for the device system app

Read [docs/FORMAT.md](docs/FORMAT.md) for the file format, [docs/CONSUMING.md](docs/CONSUMING.md) for vendoring, and [docs/PLAN.md](docs/PLAN.md) for adding a language and reviewing translations.

```
make check   # the gate
make gen     # after editing locales/
make fmt     # sort and format locale files
```

## License

[Apache License 2.0](LICENSE).
