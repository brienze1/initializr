#!/usr/bin/env bash
# Prints the next release tag for a commit (default HEAD), or nothing when that commit is already tagged.
# A feat commit or a breaking change since the latest v* tag bumps the minor version; anything else bumps the patch.
set -euo pipefail

commit="$(git rev-parse "${1:-HEAD}")"

if git tag --points-at "$commit" | grep -q '^v'; then
  exit 0
fi

latest="$(git tag --list 'v*' --sort=-v:refname --merged "$commit" | grep -E '^v[0-9]+\.[0-9]+\.[0-9]+$' | head -1 || true)"
if [ -z "$latest" ]; then
  echo "v0.1.0"
  exit 0
fi

IFS=. read -r major minor patch <<<"${latest#v}"
messages="$(git log --format='%s%n%b' "$latest..$commit")"

if [ -z "$(git rev-list "$latest..$commit")" ]; then
  exit 0
fi

if grep -qE '^[a-z]+(\([^)]*\))?!:|^BREAKING CHANGE|^feat(\([^)]*\))?:' <<<"$messages"; then
  echo "v$major.$((minor + 1)).0"
else
  echo "v$major.$minor.$((patch + 1))"
fi
