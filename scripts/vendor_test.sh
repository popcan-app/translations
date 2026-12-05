#!/usr/bin/env bash
set -euo pipefail

here="$(cd "$(dirname "$0")/.." && pwd)"
tmp="$(mktemp -d)"
trap 'rm -rf "$tmp"' EXIT

git_q() { git -c user.name=test -c user.email=test@example.com -c commit.gpgsign=false "$@" >/dev/null; }

mkdir -p "$tmp/translations" "$tmp/consumer/scripts"
cp -R "$here/gen" "$tmp/translations/gen"
git_q -C "$tmp/translations" init -q -b main
git_q -C "$tmp/translations" add -A
git_q -C "$tmp/translations" commit -q -m first
cp "$here/scripts/vendor.sh" "$tmp/consumer/scripts/translations.sh"
git_q -C "$tmp/consumer" init -q -b main

fail() { echo "vendor_test: $*" >&2; exit 1; }

cd "$tmp/consumer"
for target in ts android; do
  export TRANSLATIONS_TARGET="$target" TRANSLATIONS_DEST="vendor/translations-$target"
  bash scripts/translations.sh vendor ../translations >/dev/null
  git_q add -A
  bash scripts/translations.sh check || fail "$target: fresh vendor fails check"
  bash scripts/translations.sh drift ../translations >/dev/null || fail "$target: fresh vendor drifts"
  first="$(find "$TRANSLATIONS_DEST" -type f ! -name TRANSLATIONS_VERSION | LC_ALL=C sort | head -n1)"
  echo x >> "$first"
  if bash scripts/translations.sh check 2>/dev/null; then fail "$target: edited file passes check"; fi
  git_q checkout -- "$TRANSLATIONS_DEST"
  touch "$TRANSLATIONS_DEST/extra"
  if bash scripts/translations.sh check 2>/dev/null; then fail "$target: extra file passes check"; fi
  rm "$TRANSLATIONS_DEST/extra"
done

export TRANSLATIONS_TARGET=ts TRANSLATIONS_DEST=vendor/translations-ts
echo "// changed" >> ../translations/gen/ts/messages.ts
git_q -C ../translations commit -q -am second
if bash scripts/translations.sh drift ../translations 2>/dev/null; then fail "drift not reported"; fi
TRANSLATIONS_TARGET=android TRANSLATIONS_DEST=vendor/translations-android bash scripts/translations.sh drift ../translations >/dev/null || fail "android drifts on a ts-only change"
bash scripts/translations.sh vendor ../translations >/dev/null
bash scripts/translations.sh drift ../translations >/dev/null || fail "re-vendor still drifts"
echo "vendor_test: ok"
