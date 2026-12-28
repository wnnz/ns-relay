<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Loader2, Save } from 'lucide-vue-next'
import GlassDialog from '@/components/ui/GlassDialog.vue'
import Button from '@/components/ui/Button.vue'
import Textarea from '@/components/ui/Textarea.vue'
import MarkdownToolbar from './MarkdownToolbar.vue'
import MarkdownBody from '@/components/post/MarkdownBody.vue'
import { useImageUpload } from '@/composables/useImageUpload'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { feedApi } from '@/api/feed'
import { insertSnippetAtCursor } from '@/lib/editorInsert'
import { postCache } from '@/lib/viewCache'
import type { CommentItem } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

const props = defineProps<{
  open: boolean
  postId: number
  page: number
  comment: CommentItem | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  saved: []
}>()

const ns = useNsAccountStore()
const toast = useToastStore()

const content = ref('')
const previewMode = ref(false)
const loadingSource = ref(false)
const submitting = ref(false)
const areaComp = ref<{ elRef: HTMLTextAreaElement | null } | null>(null)
const rawTextarea = computed(() => areaComp.value?.elRef ?? null)

const {
  uploadingCount,
  isDragging,
  uploadFiles,
  handlePaste,
  handleDrop,
  handleDragOver,
  handleDragLeave,
} = useImageUpload(content, rawTextarea)

function appendSnippet(snippet: string) {
  insertSnippetAtCursor(content, rawTextarea.value, snippet, previewMode.value)
}

function htmlToPlainText(html: string): string {
  const div = document.createElement('div')
  div.innerHTML = html
  return (div.textContent || '').trim()
}

watch(
  () => props.open,
  async (isOpen) => {
    if (!isOpen || !props.comment) return
    previewMode.value = false
    if (props.comment.markdown) {
      content.value = props.comment.markdown
      return
    }
    loadingSource.value = true
    content.value = ''
    try {
      const fresh = await feedApi.postDetail(props.postId, props.page)
      const matched = fresh.comments.find(
        (c) => (props.comment?.commentId && c.commentId === props.comment.commentId) || c.floor === props.comment?.floor,
      )
      content.value = matched?.markdown || htmlToPlainText(props.comment.contentHtml)
    } catch {
      content.value = htmlToPlainText(props.comment.contentHtml)
    } finally {
      loadingSource.value = false
    }
  },
)

async function submit() {
  if (!props.comment?.commentId || !content.value.trim() || submitting.value) return
  submitting.value = true
  try {
    await feedApi.editComment(props.postId, props.comment.commentId, content.value.trim())
    postCache.invalidatePrefix(`${props.postId}:`)
    emit('update:open', false)
    emit('saved')
    toast.push('回复修改已保存', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '保存回复失败'
    toast.push('编辑回复失败', { description: msg, variant: 'error' })
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <GlassDialog
    :open="open"
    :title="comment ? `编辑 #${comment.floor} 回复` : '编辑回复'"
    description="修改后将直接同步至 NodeSeek 原站，支持粘贴或拖拽图片上传 NodeImage"
    class="max-w-2xl max-h-[88dvh]"
    @update:open="emit('update:open', $event)"
  >
    <div class="space-y-3">
      <MarkdownToolbar
        :uploading="uploadingCount > 0"
        :preview-mode="previewMode"
        :node-image-configured="ns.nodeImage.configured"
        @upload-files="uploadFiles"
        @insert-snippet="appendSnippet"
        @toggle-preview="previewMode = !previewMode"
      />

      <div
        v-if="loadingSource"
        class="min-h-[180px] flex items-center justify-center gap-2 rounded-xl border border-border/70 bg-background/40 text-xs text-muted-foreground"
      >
        <Loader2 class="h-4 w-4 animate-spin" />
        正在读取回复原文...
      </div>
      <div
        v-else-if="!previewMode"
        class="rounded-xl transition-shadow"
        :class="isDragging ? 'ring-2 ring-sky-500 bg-sky-500/5' : ''"
      >
        <Textarea
          ref="areaComp"
          v-model="content"
          :rows="8"
          class="min-h-[180px] text-sm leading-relaxed"
          placeholder="编辑回复 Markdown 内容（Ctrl + Enter 保存）..."
          @paste="handlePaste"
          @drop="handleDrop"
          @dragover="handleDragOver"
          @dragleave="handleDragLeave"
          @keydown.ctrl.enter.prevent="submit"
          @keydown.meta.enter.prevent="submit"
        />
      </div>
      <div
        v-else
        class="min-h-[180px] max-h-[48dvh] overflow-y-auto rounded-xl border border-border/70 bg-background/40 p-3.5"
      >
        <MarkdownBody v-if="content.trim()" :markdown="content" />
        <p v-else class="text-xs text-muted-foreground">暂无预览内容</p>
      </div>

      <div class="flex items-center justify-between gap-2 pt-2 border-t border-border/60">
        <span class="text-xs text-muted-foreground">{{ content.length }} 字符</span>
        <div class="flex items-center gap-2">
          <Button variant="ghost" @click="emit('update:open', false)">取消</Button>
          <Button
            :disabled="submitting || loadingSource || uploadingCount > 0 || !content.trim()"
            @click="submit"
          >
            <Save class="h-4 w-4" />
            {{ submitting ? '保存中...' : '保存修改' }}
          </Button>
        </div>
      </div>
    </div>
  </GlassDialog>
</template>
