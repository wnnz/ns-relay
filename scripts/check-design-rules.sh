#!/usr/bin/env bash
set -euo pipefail

violations=0
checked=0

while IFS= read -r -d '' file; do
  rel="${file#./}"
  case "$rel" in
    web/src/components/ui/*) continue ;;
  esac
  checked=$((checked + 1))

  ln=0
  while IFS= read -r line || [ -n "$line" ]; do
    ln=$((ln + 1))

    if grep -qE '(^|[^a-zA-Z0-9_-])rounded-3xl([^a-zA-Z0-9_-]|$)' <<<"$line"; then
      echo "[NO_ROUNDED_3XL] ${rel}:${ln} -> 外层容器统一使用 rounded-2xl (16px)"
      violations=$((violations + 1))
    fi

    if grep -qE '<select([[:space:]>]|$)' <<<"$line"; then
      echo "[NO_NATIVE_SELECT] ${rel}:${ln} -> 禁止原生 <select>，请改用 GlassSelect.vue"
      violations=$((violations + 1))
    fi

    if [[ "$rel" != web/src/components/layout/* ]] && grep -qE '(^|[^a-zA-Z0-9_-])glass-bar([^a-zA-Z0-9_-]|$)' <<<"$line"; then
      echo "[USE_PAGE_HEADER] ${rel}:${ln} -> 页面/业务组件禁止手写 glass-bar，请复用 PageHeader.vue"
      violations=$((violations + 1))
    fi

    if grep -qE '(^|[^a-zA-Z0-9_-])rounded-full([^a-zA-Z0-9_-]|$)' <<<"$line"; then
      if [[ "$rel" != "web/src/components/layout/AmbientBackdrop.vue" ]] \
        && ! grep -qE 'h-(1\.5|2|2\.5)[[:space:]]+w-(1\.5|2|2\.5)' <<<"$line" \
        && ! grep -qE 'data-\[state=checked\]:(bg-primary|translate-x-)|h-6[[:space:]]+w-11' <<<"$line"; then
        echo "[NO_ROUNDED_FULL] ${rel}:${ln} -> 非白名单元素禁止 rounded-full，请按 docs/design.md 使用 rounded-2xl/xl/lg/md"
        violations=$((violations + 1))
      fi
    fi

    if grep -qE 'rgba\(|(^|[^a-zA-Z0-9_-])backdrop-blur-' <<<"$line"; then
      echo "[NO_RAW_GLASS_STYLE] ${rel}:${ln} -> 禁止硬编码 rgba() 或 backdrop-blur-*，请使用 glass.css 语义类"
      violations=$((violations + 1))
    fi

    if grep -qE '(^|[^a-zA-Z0-9_-])transition-all([^a-zA-Z0-9_-]|$)' <<<"$line"; then
      echo "[NO_TRANSITION_ALL] ${rel}:${ln} -> 禁止使用 transition-all，请精确声明过渡属性（如 transition-colors）"
      violations=$((violations + 1))
    fi

    if [[ "$rel" == web/src/views/* ]] && grep -qE '<(button|input)([[:space:]>]|$)' <<<"$line"; then
      echo "[NO_RAW_CONTROL_IN_VIEWS] ${rel}:${ln} -> 视图层禁止裸写 <button>/<input>，请复用 UI 原语或拆入 components/<domain>/"
      violations=$((violations + 1))
    fi
  done <"$file"
done < <(find web/src/views web/src/components -type f \( -name '*.vue' -o -name '*.ts' \) -print0 2>/dev/null)

echo "Checked ${checked} frontend files against docs/design.md rules."
if [ "$violations" -gt 0 ]; then
  echo "Found ${violations} UI design rule violation(s)." >&2
  exit 1
fi
echo "All frontend files passed UI design-system checks."
