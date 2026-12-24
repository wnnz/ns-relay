import type { Ref } from 'vue'

const SEL_TOKEN_RE = /\{\{sel:([^}]*)\}\}/

export function insertSnippetAtCursor(
  content: Ref<string>,
  textarea: HTMLTextAreaElement | null,
  snippet: string,
  previewMode = false,
  onAfter?: () => void,
) {
  const tokenMatch = SEL_TOKEN_RE.exec(snippet)

  if (!previewMode && textarea) {
    const start = textarea.selectionStart ?? content.value.length
    const end = textarea.selectionEnd ?? content.value.length

    if (tokenMatch) {
      const fallback = tokenMatch[1] ?? ''
      const selected = start < end ? content.value.slice(start, end) : fallback
      const beforeToken = snippet.slice(0, tokenMatch.index)
      const afterToken = snippet.slice(tokenMatch.index + tokenMatch[0].length)
      const expanded = `${beforeToken}${selected}${afterToken}`
      content.value = `${content.value.slice(0, start)}${expanded}${content.value.slice(end)}`
      const selStart = start + beforeToken.length
      const selEnd = selStart + selected.length
      requestAnimationFrame(() => {
        textarea.focus()
        textarea.setSelectionRange(selStart, selEnd)
        onAfter?.()
      })
      return
    }

    content.value = `${content.value.slice(0, start)}${snippet}${content.value.slice(end)}`
    const caret = start + snippet.length
    requestAnimationFrame(() => {
      textarea.focus()
      textarea.setSelectionRange(caret, caret)
      onAfter?.()
    })
    return
  }

  const plainSnippet = tokenMatch
    ? snippet.replace(SEL_TOKEN_RE, tokenMatch[1] ?? '')
    : snippet
  content.value = `${content.value}${plainSnippet}`
}
