import { ref, type Ref } from 'vue'
import { imagesApi } from '@/api/images'
import { ApiRequestError } from '@/types/api'
import { useToastStore } from '@/stores/toast'

export function useImageUpload(
  content: Ref<string>,
  textareaRef: Ref<HTMLTextAreaElement | null>,
) {
  const toast = useToastStore()
  const uploadingCount = ref(0)
  const isDragging = ref(false)
  let tokenSeq = 1

  function insertAtCursor(snippet: string) {
    const el = textareaRef.value
    if (!el) {
      content.value = content.value ? `${content.value}\n${snippet}` : snippet
      return
    }
    const start = el.selectionStart ?? content.value.length
    const end = el.selectionEnd ?? content.value.length
    const before = content.value.slice(0, start)
    const after = content.value.slice(end)
    const prefix = before && !before.endsWith('\n') ? '\n' : ''
    const suffix = after && !after.startsWith('\n') ? '\n' : ''
    content.value = `${before}${prefix}${snippet}${suffix}${after}`
    const nextPos = start + prefix.length + snippet.length
    requestAnimationFrame(() => {
      el.focus()
      el.setSelectionRange(nextPos, nextPos)
    })
  }

  async function uploadFiles(files: FileList | File[]) {
    const imageFiles = Array.from(files).filter((f) => f.type.startsWith('image/'))
    if (imageFiles.length === 0) return

    for (const file of imageFiles) {
      const placeholder = `![上传至 NodeImage 中...](uploading://ns-${tokenSeq++})`
      insertAtCursor(placeholder)
      uploadingCount.value++
      try {
        const res = await imagesApi.upload(file)
        content.value = content.value.replace(placeholder, res.markdown)
        toast.push('图片已通过 NodeImage 转换', {
          description: res.filename || file.name,
          variant: 'success',
        })
      } catch (err) {
        content.value = content.value.replace(placeholder, '')
        const msg =
          err instanceof ApiRequestError
            ? err.message
            : 'NodeImage 图片上传失败，请检查网络或 API Key'
        toast.push('图片上传失败', { description: msg, variant: 'error', duration: 5000 })
      } finally {
        uploadingCount.value = Math.max(0, uploadingCount.value - 1)
      }
    }
  }

  function handlePaste(event: ClipboardEvent) {
    const items = event.clipboardData?.items
    if (!items) return
    const files: File[] = []
    for (const item of Array.from(items)) {
      if (item.kind === 'file' && item.type.startsWith('image/')) {
        const file = item.getAsFile()
        if (file) files.push(file)
      }
    }
    if (files.length > 0) {
      event.preventDefault()
      void uploadFiles(files)
    }
  }

  function handleDrop(event: DragEvent) {
    isDragging.value = false
    const files = event.dataTransfer?.files
    if (!files || files.length === 0) return
    const hasImages = Array.from(files).some((f) => f.type.startsWith('image/'))
    if (!hasImages) return
    event.preventDefault()
    void uploadFiles(files)
  }

  function handleDragOver(event: DragEvent) {
    if (event.dataTransfer?.types.includes('Files')) {
      event.preventDefault()
      isDragging.value = true
    }
  }

  function handleDragLeave() {
    isDragging.value = false
  }

  return {
    uploadingCount,
    isDragging,
    uploadFiles,
    handlePaste,
    handleDrop,
    handleDragOver,
    handleDragLeave,
  }
}
