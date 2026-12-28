<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { Loader2, Save } from 'lucide-vue-next'
import GlassDialog from '@/components/ui/GlassDialog.vue'
import GlassSelect from '@/components/ui/GlassSelect.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import MarkdownToolbar from './MarkdownToolbar.vue'
import MarkdownBody from '@/components/post/MarkdownBody.vue'
import { useImageUpload } from '@/composables/useImageUpload'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { feedApi } from '@/api/feed'
import { insertSnippetAtCursor } from '@/lib/editorInsert'
import { feedCache, postCache } from '@/lib/viewCache'
import type { PostDetail } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

const props = defineProps<{
  open: boolean
  detail: PostDetail | null
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  saved: []
}>()

const ns = useNsAccountStore()
const toast = useToastStore()

const title = ref('')
const rank = ref(0)
const initialRank = ref(0)
const content = ref('')
const previewMode = ref(false)
const loadingSource = ref(false)
const submitting = ref(false)
const areaComp = ref<{ elRef: HTMLTextAreaElement | null } | null>(null)
const rawTextarea = computed(() => areaComp.value?.elRef ?? null)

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

const showPrivateFeeNotice = computed(() => rank.value === 255 && initialRank.value !== 255)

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

watch(
  () => props.open,
  async (isOpen) => {
    if (!isOpen || !props.detail) return
    previewMode.value = false
    title.value = props.detail.title
    rank.value = props.detail.rank ?? 0
    initialRank.value = props.detail.rank ?? 0

    if (props.detail.contentMarkdown) {
      content.value = props.detail.contentMarkdown
      return
    }
    loadingSource.value = true
    content.value = ''
    try {
      const p1 = await feedApi.postDetail(props.detail.id, 1)
      title.value = p1.title || title.value
      rank.value = p1.rank ?? rank.value
      initialRank.value = p1.rank ?? initialRank.value
      content.value = p1.contentMarkdown || ''
    } catch {
      toast.push('读取原文 Markdown 失败', {
        description: '你仍可直接编辑并提交新正文',
        variant: 'default',
      })
    } finally {
      loadingSource.value = false
    }
  },
)

async function submit() {
  if (!props.detail || !title.value.trim() || !content.value.trim()) return
  submitting.value = true
  try {
    await feedApi.editPost(props.detail.id, {
      title: title.value.trim(),
      content: content.value.trim(),
      rank: rank.value,
    })
    postCache.invalidatePrefix(`${props.detail.id}:`)
    feedCache.clear()
    emit('update:open', false)
    emit('saved')
    toast.push('主题修改已保存', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '保存修改失败'
    toast.push('编辑失败', { description: msg, variant: 'error' })
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <GlassDialog
    :open="open"
    title="编辑主题"
    description="修改主楼标题、阅读权限等级与 Markdown 正文，支持拖入或粘贴图片自动上传 NodeImage"
    class="sm:w-[92vw] max-w-4xl max-h-[92dvh]"
    @update:open="emit('update:open', $event)"
  >
    <div class="space-y-3.5">
      <div class="grid grid-cols-1 sm:grid-cols-[1fr_220px] gap-2">
        <Input
          v-model="title"
          name="ns-edit-post-title"
          no-autofill
          class="h-9"
          placeholder="输入主题标题..."
        />
        <GlassSelect
          v-model="rank"
          :options="rankOptions"
          prefix="权限："
          aria-label="修改阅读权限等级"
        />
      </div>

      <p
        v-if="showPrivateFeeNotice"
        class="rounded-xl border border-amber-500/35 bg-amber-500/10 px-3 py-2 text-xs text-amber-700 dark:text-amber-300"
      >
        提示：按 NodeSeek 官方规则，将公开主题改为「私有」将扣除 10 鸡腿手续费。
      </p>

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
          v-if="loadingSource"
          class="min-h-[280px] sm:min-h-[360px] flex items-center justify-center gap-2 rounded-xl border border-border/70 bg-background/40 text-xs text-muted-foreground"
        >
          <Loader2 class="h-4 w-4 animate-spin" />
          正在读取原始 Markdown 正文...
        </div>
        <div
          v-else-if="!previewMode"
          class="rounded-xl transition-shadow"
          :class="isDragging ? 'ring-2 ring-sky-500 bg-sky-500/5' : ''"
        >
          <Textarea
            ref="areaComp"
            v-model="content"
            :rows="14"
            class="min-h-[280px] sm:min-h-[360px] text-sm leading-relaxed"
            placeholder="编辑正文内容... 可拖拽图片或 Ctrl+V 粘贴截图自动转 NodeImage 链接"
            @paste="handlePaste"
            @drop="handleDrop"
            @dragover="handleDragOver"
            @dragleave="handleDragLeave"
          />
        </div>
        <div
          v-else
          class="min-h-[280px] sm:min-h-[360px] max-h-[55dvh] overflow-y-auto rounded-xl border border-border/70 bg-background/40 p-4"
        >
          <MarkdownBody v-if="content.trim()" :markdown="content" />
          <p v-else class="text-xs text-muted-foreground">暂无预览内容</p>
        </div>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2 pt-2 border-t border-border/60">
        <span class="text-xs text-muted-foreground">
          仅作者本人可提交编辑，保存后立即同步至 NodeSeek 原站
        </span>
        <div class="flex items-center gap-2">
          <Button variant="ghost" @click="emit('update:open', false)">取消</Button>
          <Button
            :disabled="submitting || loadingSource || uploadingCount > 0 || !title.trim() || !content.trim()"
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
