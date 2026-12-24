import { computed, nextTick, onBeforeUnmount, ref, watch, type Ref } from 'vue'
import { accountApi } from '@/api/account'
import { useImageUpload } from '@/composables/useImageUpload'
import { insertSnippetAtCursor } from '@/lib/editorInsert'
import { useToastStore } from '@/stores/toast'
import type { DirectMessageItem, DirectMessageThread } from '@/types/account'
import { ApiRequestError } from '@/types/api'

export function useDirectMessage(
  open: Ref<boolean>,
  peerUid: Ref<number>,
  peerName: Ref<string | undefined>,
  peerAvatar: Ref<string | undefined>,
  rawTextarea: Ref<HTMLTextAreaElement | null>,
  scrollEl: Ref<HTMLElement | null>,
  callbacks: {
    onViewed: (uid: number) => void
    onSent: (uid: number) => void
  },
) {
  const toast = useToastStore()
  const loading = ref(false)
  const sending = ref(false)
  const error = ref('')
  const draft = ref('')
  const useMarkdown = ref(false)
  const thread = ref<DirectMessageThread | null>(null)

  const upload = useImageUpload(draft, rawTextarea)
  watch(upload.uploadingCount, (cnt) => {
    if (cnt > 0) useMarkdown.value = true
  })

  const displayName = computed(
    () => thread.value?.peerName || peerName.value || (peerUid.value ? `UID ${peerUid.value}` : '站内私信'),
  )
  const displayAvatar = computed(() => thread.value?.peerAvatar || peerAvatar.value || '')
  const messages = computed<DirectMessageItem[]>(() => thread.value?.messages ?? [])

  let pollTimer: number | null = null

  function stopPolling() {
    if (pollTimer !== null) {
      window.clearInterval(pollTimer)
      pollTimer = null
    }
  }

  function startPolling() {
    stopPolling()
    pollTimer = window.setInterval(() => {
      if (!document.hidden && open.value && peerUid.value > 0 && !loading.value && !sending.value) {
        void loadThread(true)
      }
    }, 15_000)
  }

  async function scrollToBottom() {
    await nextTick()
    if (scrollEl.value) {
      scrollEl.value.scrollTop = scrollEl.value.scrollHeight
    }
  }

  async function loadThread(silent = false) {
    if (!peerUid.value) return
    const prevLen = messages.value.length
    if (!silent) {
      loading.value = true
      error.value = ''
    }
    try {
      const res = await accountApi.messageThread(peerUid.value)
      thread.value = res
      callbacks.onViewed(peerUid.value)
      if (!silent || res.messages.length > prevLen) {
        await scrollToBottom()
      }
    } catch (err) {
      if (!silent) {
        error.value = err instanceof ApiRequestError ? err.message : '加载私信对话失败'
      }
    } finally {
      if (!silent) loading.value = false
    }
  }

  function insertSticker(shortcode: string) {
    useMarkdown.value = true
    insertSnippetAtCursor(draft, rawTextarea.value, shortcode)
  }

  function onPickImage(event: Event) {
    const input = event.target as HTMLInputElement
    if (input.files && input.files.length > 0) {
      useMarkdown.value = true
      void upload.uploadFiles(input.files)
      input.value = ''
    }
  }

  async function send() {
    const content = draft.value.trim()
    if (!content || !peerUid.value || sending.value || upload.uploadingCount.value > 0) return
    sending.value = true
    try {
      const res = await accountApi.sendMessage(peerUid.value, content, useMarkdown.value)
      draft.value = ''
      if (res && Array.isArray(res.messages)) {
        thread.value = res
      } else {
        await loadThread(true)
      }
      callbacks.onSent(peerUid.value)
      await scrollToBottom()
    } catch (err) {
      const msg = err instanceof ApiRequestError ? err.message : '发送私信失败'
      toast.push('发送失败', { description: msg, variant: 'error' })
    } finally {
      sending.value = false
    }
  }

  watch([open, peerUid], ([isOpen, uid]) => {
    if (!isOpen || !uid) {
      stopPolling()
      return
    }
    if (thread.value && thread.value.peerUid !== uid) {
      thread.value = null
    }
    void loadThread(false)
    startPolling()
  })

  onBeforeUnmount(stopPolling)

  return {
    loading,
    sending,
    error,
    draft,
    useMarkdown,
    displayName,
    displayAvatar,
    messages,
    ...upload,
    loadThread,
    insertSticker,
    onPickImage,
    send,
  }
}
