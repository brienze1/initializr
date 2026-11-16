#!/usr/bin/env bash
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
modules="$repo/templates/go/modules"
work="$(mktemp -d)"
integrations=(postgres redis sqs http-client)

if [ -d "$modules" ]; then
  mv "$modules" "$work/previous-modules"
fi

(cd "$repo" && go build -o "$work/initializr" ./cmd/initializr)

combos=("")
for integration in "${integrations[@]}"; do
  for combo in "${combos[@]}"; do
    combos+=("${combo:+$combo,}$integration")
  done
done

for combo in "${combos[@]}"; do
  sorted="$(printf '%s' "$combo" | tr ',' '\n' | sort | paste -sd+ -)"
  key="api${sorted:++$sorted}"
  target="$work/$key"
  args=(new go --name lockfile --module example.com/lockfile --dir "$target" -o json)
  if [ -n "$combo" ]; then
    args+=(--with "$combo")
  fi
  "$work/initializr" "${args[@]}" > /dev/null
  (cd "$target" && go mod tidy)
  mkdir -p "$modules/$key"
  sed 's#^module example.com/lockfile$#module [[.Module]]#' "$target/go.mod" > "$modules/$key/go.mod.tmpl"
  cp "$target/go.sum" "$modules/$key/go.sum"
  echo "locked $key"
done

echo "Previous lockfiles (if any) were moved to $work/previous-modules"
