#!/usr/bin/env bash
set -euo pipefail

violations=0
checked=0

check_dir() {
  local dir="$1"
  [ -d "$dir" ] || return 0

  while IFS= read -r -d '' file; do
    case "$file" in
      web/src/components/ui/*|internal/webui/dist/*|*/testdata/*|*_test.go)
        continue
        ;;
    esac

    local limit=0
    case "$file" in
      *.go)  limit=300 ;;
      *.vue) limit=280 ;;
      *.ts)  limit=250 ;;
      *.css) limit=250 ;;
      *)     continue ;;
    esac

    checked=$((checked + 1))
    local lines
    lines=$(wc -l < "$file")
    if [ "$lines" -gt "$limit" ]; then
      printf 'VIOLATION: %s (%d lines > limit %d)\n' "$file" "$lines" "$limit" >&2
      violations=$((violations + 1))
    fi
  done < <(find "$dir" -type f -print0)
}

check_dir "cmd"
check_dir "internal"
check_dir "web/src"

echo "Checked ${checked} source files against modularity line limits."
if [ "$violations" -gt 0 ]; then
  echo "Found ${violations} file(s) exceeding line limits." >&2
  exit 1
fi
echo "All source files passed modularity line-count checks."
