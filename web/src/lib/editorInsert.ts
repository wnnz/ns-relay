import type { Ref } from 'vue'

export function insertSnippetAtCursor(
  content: Ref<string>,
  textarea: HTMLTextAreaElement | null,
  snippet: string,
  previewMode = false,
  onAfter?: () => void,
) {
  if (!previewMode && textarea) {
    const start = textarea.selectionStart ?? content.value.length
    const end = textarea.selectionEnd ?? content.value.length
    content.value = `${content.value.slice(0, start)}${snippet}${content.value.slice(end)}`
    const caret = start + snippet.length
    requestAnimationFrame(() => {
      textarea.focus()
      textarea.setSelectionRange(caret, caret)
      onAfter?.()
    })
    return
  }
  content.value = `${content.value}${snippet}`
}
