<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { Send } from 'lucide-vue-next'
import GlassDialog from '@/components/ui/GlassDialog.vue'
import GlassSelect from '@/components/ui/GlassSelect.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import MarkdownToolbar from './MarkdownToolbar.vue'
import MarkdownBody from '@/components/post/MarkdownBody.vue'
import { useImageUpload } from '@/composables/useImageUpload'
import { useDraft } from '@/composables/useDraft'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { feedApi } from '@/api/feed'
import { insertSnippetAtCursor } from '@/lib/editorInsert'
import { feedCache } from '@/lib/viewCache'
import { ApiRequestError } from '@/types/api'

const router = useRouter()
const ns = useNsAccountStore()
const toast = useToastStore()

const title = ref('')
const category = ref('daily')
const rank = ref(0)
const content = ref('')
const titleDraft = useDraft(() => 'nsrelay_draft_newpost_title', title)
const bodyDraft = useDraft(() => 'nsrelay_draft_newpost_body', content)
const previewMode = ref(false)
const submitting = ref(false)
const areaComp = ref<{ elRef: HTMLTextAreaElement | null } | null>(null)
const rawTextarea = computed(() => areaComp.value?.elRef ?? null)

const categoryOptions = computed(() =>
  ns.categories.filter((c) => c.slug !== 'all').map((c) => ({ value: c.slug, label: c.name })),
)
const rankOptions = [
  { value: 0, label: '公开可见 (Lv.0+)' },
  { value: 1, label: '仅 Lv.1 及以上' },
  { value: 2, label: '仅 Lv.2 及以上' },
  { value: 3, label: '仅 Lv.3 及以上' },
  { value: 4, label: '仅 Lv.4 及以上' },
  { value: 5, label: '仅 Lv.5 及以上' },
  { value: 6, label: '仅 Lv.6 及以上' },
  { value: 255, label: '仅自己可见 (私有)' },
]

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

async function submit() {
  if (!title.value.trim() || !content.value.trim()) return
  submitting.value = true
  try {
    const res = await feedApi.createPost({
      title: title.value.trim(),
      content: content.value.trim(),
      category: category.value,
      rank: rank.value,
    })
    const postedCat = category.value
    feedCache.invalidatePrefix('all:')
    feedCache.invalidatePrefix(`${postedCat}:`)
    title.value = ''
    content.value = ''
    rank.value = 0
    titleDraft.clear()
    bodyDraft.clear()
    previewMode.value = false
    ns.newPostOpen = false
    toast.push('新主题发布成功', { variant: 'success' })
    const postId = Number(res?.postId || res?.id || 0)
    if (postId > 0) {
      void router.push(`/post/${postId}`)
    }
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '发布失败'
    toast.push('发帖失败', { description: msg, variant: 'error' })
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <GlassDialog
    :open="ns.newPostOpen"
    title="发布新主题"
    description="支持 Markdown 语法，拖入或粘贴图片会自动通过 NodeImage 图床转换"
    class="sm:w-[92vw] max-w-4xl max-h-[92dvh]"
    @update:open="ns.newPostOpen = $event"
  >
    <div class="space-y-3.5">
      <div class="space-y-2">
        <Input
          v-model="title"
          name="ns-post-title"
          no-autofill
          class="h-9"
          placeholder="输入清晰简洁的主题标题..."
        />
        <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
          <GlassSelect
            v-model="category"
            :options="categoryOptions"
            prefix="板块："
            aria-label="选择发帖板块"
          />
          <GlassSelect
            v-model="rank"
            :options="rankOptions"
            prefix="权限："
            aria-label="设置阅读权限等级"
          />
        </div>
      </div>

      <div>
        <MarkdownToolbar
          :uploading="uploadingCount > 0"
          :preview-mode="previewMode"
          :node-image-configured="ns.nodeImage.configured"
          @upload-files="uploadFiles"
          @insert-snippet="appendSnippet"
          @toggle-preview="previewMode = !previewMode"
        />

        <div
          v-if="!previewMode"
          class="rounded-xl transition-shadow"
          :class="isDragging ? 'ring-2 ring-sky-500 bg-sky-500/5' : ''"
        >
          <Textarea
            ref="areaComp"
            v-model="content"
            :rows="14"
            class="min-h-[280px] sm:min-h-[380px] text-sm leading-relaxed"
            placeholder="编写正文内容... 可直接拖拽图片或 Ctrl+V 粘贴截图自动转 NodeImage 链接"
            @paste="handlePaste"
            @drop="handleDrop"
            @dragover="handleDragOver"
            @dragleave="handleDragLeave"
          />
        </div>
        <div
          v-else
          class="min-h-[280px] sm:min-h-[380px] max-h-[55dvh] overflow-y-auto rounded-xl border border-border/70 bg-background/40 p-4"
        >
          <MarkdownBody v-if="content.trim()" :markdown="content" />
          <p v-else class="text-xs text-muted-foreground">暂无预览内容</p>
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-border/60">
        <button
          v-if="!ns.account.bound"
          type="button"
          class="text-xs text-primary hover:underline cursor-pointer"
          @click="ns.cookieModalOpen = true"
        >
          尚未绑定 NodeSeek Cookie，点此导入 →
        </button>
        <span v-else class="text-xs text-muted-foreground">
          图片自动经由后端中继至 NodeImage
        </span>

        <div class="flex items-center gap-2">
          <Button variant="ghost" @click="ns.newPostOpen = false">取消</Button>
          <Button
            :disabled="submitting || uploadingCount > 0 || !title.trim() || !content.trim()"
            @click="submit"
          >
            <Send class="h-4 w-4" />
            {{ submitting ? '发布中...' : '立即发布' }}
          </Button>
        </div>
      </div>
    </div>
  </GlassDialog>
</template>
