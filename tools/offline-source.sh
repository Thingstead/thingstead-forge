#!/bin/sh
# Package the committed revision using only the prepared Go module cache.
set -eu
export GOTOOLCHAIN=local GOWORK=off GOPROXY=off GONOPROXY=none
out=$(mktemp -d)
name=thingstead-forge-offline-source
src="$out/$name"
mkdir "$src"
git archive --format=tar -o "$out/source.tar" HEAD
tar -xf "$out/source.tar" -C "$src"
test ! -e "$src/vendor"
(
  cd "$src"
  go mod verify >&2
  go mod vendor
  test -s vendor/modules.txt
  # Require a license for each vendored module. Review any new layout explicitly.
  awk '$1 == "#" {print $2}' vendor/modules.txt > "$out/modules"
  while read -r mod; do
    test -s "vendor/$mod/LICENSE" || { echo "Missing license for $mod" >&2; exit 1; }
  done < "$out/modules"
)
for file in go.mod go.sum; do
  git show "HEAD:$file" > "$out/$file"
  cmp "$out/$file" "$src/$file" >&2
done
tar -czf "$out/$name.tar.gz" -C "$out" "$name"
printf '%s\n' "$out/$name.tar.gz"
