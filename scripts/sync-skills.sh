#!/usr/bin/env bash
set -euo pipefail

repo="$(cd "$(dirname "$0")/.." && pwd)"
target="$repo/.claude/skills"

for skill in "$repo"/templates/go/claude/skills/core/*.md "$repo"/templates/go/claude/skills/blocks/*/*.md "$repo"/templates/go/claude/skills/options/server/fiber/*.md "$repo"/templates/go/claude/skills/options/email-provider/smtp/*.md; do
  cp "$skill" "$target/$(basename "$skill")"
done

(cd "$repo/templates/shared/claude/skills" && find . -type f ! -name '*.tmpl' | while read -r file; do
  mkdir -p "$target/$(dirname "$file")"
  cp "$file" "$target/$file"
done)

echo "Skills synced from templates/ into .claude/skills/"
