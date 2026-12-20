<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ArrowRight, ChevronDown, CircleDot, PencilLine, Send, Shield, Sparkles } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Textarea from '@/components/ui/Textarea.vue'
import MarkdownToolbar from '@/components/compose/MarkdownToolbar.vue'
import MarkdownBody from './MarkdownBody.vue'
import { useImageUpload } from '@/composables/useImageUpload'
import { useDraft } from '@/composables/useDraft'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { useToastStore } from '@/stores/toast'
import { feedApi } from '@/api/feed'
import { ApiRequestError } from '@/types/api'

const props = defineProps<{
  postId: number
}>()

const emit = defineEmits<{
  submitted: []
}>()

const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const toast = useToastStore()
const content = ref('')
const previewMode = ref(false)
const submitting = ref(false)
const sectionRef = ref<HTMLElement | null>(null)
const areaComp = ref<{ elRef: HTMLTextAreaElement | null } | null>(null)
const nativeAreaRef = ref<HTMLTextAreaElement | null>(null)
const rawTextarea = computed(() =>
  prefs.skin === 'antigravity' ? nativeAreaRef.value : (areaComp.value?.elRef ?? null),
)

const draft = useDraft(() => `nsrelay_draft_reply_${props.postId}`, content)

watch(
  () => props.postId,
  () => {
    content.value = ''
    draft.restore()
  },
)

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
  content.value = `${content.value}${snippet}`
}

function quoteFloor(author: string, floor: number) {
  previewMode.value = false
  const mention = `@${author} #${floor} `
  if (!content.value.includes(mention)) {
    content.value = content.value ? `${content.value}\n${mention}` : mention
  }
  sectionRef.value?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  requestAnimationFrame(() => rawTextarea.value?.focus())
}

defineExpose({ quoteFloor })

async function submit() {
  if (!content.value.trim() || submitting.value || uploadingCount.value > 0) return
  submitting.value = true
  try {
    await feedApi.createComment(props.postId, content.value.trim())
    content.value = ''
    draft.clear()
    previewMode.value = false
    toast.push('回复已发布', { variant: 'success' })
    emit('submitted')
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '发布回复失败'
    toast.push('无法发送回复', { description: msg, variant: 'error' })
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <!-- Antigravity 2.0: bottom-pinned floating prompt composer matching real Antigravity UI -->
  <div v-if="prefs.skin === 'antigravity'" class="mt-auto sticky bottom-0 z-20 bg-background/95 pt-3 pb-2">
    <section
      ref="sectionRef"
      class="ns-reply-box rounded-2xl border border-border bg-background px-4 pt-3 pb-2.5 space-y-2 transition-colors"
      :class="isDragging ? 'ring-2 ring-primary' : ''"
    >
      <textarea
        v-if="!previewMode"
        ref="nativeAreaRef"
        v-model="content"
        rows="3"
        placeholder="输入消息，@ 引用，Ctrl+V 粘贴图片，Ctrl+Enter 发送..."
        class="w-full resize-none bg-transparent text-[13.5px] leading-relaxed text-foreground placeholder:text-muted-foreground/75 focus:outline-none"
        @paste="handlePaste"
        @drop="handleDrop"
        @dragover="handleDragOver"
        @dragleave="handleDragLeave"
        @keydown.ctrl.enter.prevent="submit"
        @keydown.meta.enter.prevent="submit"
      />
      <div v-else class="min-h-[82px] py-1">
        <MarkdownBody v-if="content.trim()" :markdown="content" />
        <p v-else class="text-xs text-muted-foreground">暂无预览内容</p>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
        <div class="flex flex-wrap items-center gap-1.5 text-[11.5px] text-muted-foreground">
          <MarkdownToolbar
            compact
            :uploading="uploadingCount > 0"
            :preview-mode="previewMode"
            :node-image-configured="ns.nodeImage.configured"
            @upload-files="uploadFiles"
            @insert-snippet="appendSnippet"
            @toggle-preview="previewMode = !previewMode"
          />
          <span class="hidden sm:inline-flex items-center gap-1 pl-1 text-foreground/85 font-medium">
            <Sparkles class="h-3 w-3 text-muted-foreground" />
            <span>Antigravity</span>
            <ChevronDown class="h-3 w-3 opacity-60" />
          </span>
          <span class="inline-flex items-center gap-1 pl-1 font-mono text-[11px] text-muted-foreground/85">
            <CircleDot class="h-3 w-3 opacity-70" />
            <span>{{ content.length }} chars</span>
          </span>
        </div>

        <div class="flex items-center gap-1.5 shrink-0">
          <button
            v-if="!ns.account.bound"
            type="button"
            class="text-xs text-primary hover:underline cursor-pointer pr-1"
            @click="ns.cookieModalOpen = true"
          >
            绑定 Cookie →
          </button>
          <button
            type="button"
            class="inline-flex h-7 items-center gap-1 rounded-lg px-2 text-xs text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            :title="previewMode ? '返回编辑' : '预览 Markdown'"
            @click="previewMode = !previewMode"
          >
            <PencilLine v-if="previewMode" class="h-3.5 w-3.5" />
            <template v-else>
              <Shield class="h-3.5 w-3.5 opacity-75" />
              <span class="hidden sm:inline">预览</span>
            </template>
          </button>
          <Button
            size="icon"
            class="h-8 w-8 rounded-xl shadow-xs"
            :disabled="submitting || uploadingCount > 0 || !content.trim()"
            title="发送回复 (Ctrl+Enter)"
            aria-label="发送回复"
            @click="submit"
          >
            <ArrowRight class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </section>
  </div>

  <!-- Default NSRelay glassmorphism reply box -->
  <section v-else ref="sectionRef" class="glass-card rounded-2xl p-3.5 space-y-2">
    <div class="flex flex-wrap items-center justify-between gap-1">
      <h3 class="text-sm font-semibold">发表回复</h3>
      <span class="text-[11px] text-muted-foreground">
        草稿自动暂存 · 支持粘贴/拖拽图片经 NodeImage 转换
      </span>
    </div>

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
      class="rounded-xl transition-all"
      :class="isDragging ? 'ring-2 ring-sky-500 bg-sky-500/5' : ''"
    >
      <Textarea
        ref="areaComp"
        v-model="content"
        :rows="4"
        placeholder="写下你的想法（支持 Markdown，可直接 Ctrl+V 粘贴截图）..."
        @paste="handlePaste"
        @drop="handleDrop"
        @dragover="handleDragOver"
        @dragleave="handleDragLeave"
      />
    </div>
    <div v-else class="min-h-[112px] rounded-xl border border-border/70 bg-background/40 p-3.5">
      <MarkdownBody v-if="content.trim()" :markdown="content" />
      <p v-else class="text-xs text-muted-foreground">暂无预览内容</p>
    </div>

    <div class="flex items-center justify-between pt-1">
      <button
        v-if="!ns.account.bound"
        type="button"
        class="text-xs text-primary hover:underline cursor-pointer"
        @click="ns.cookieModalOpen = true"
      >
        需先绑定 NodeSeek Cookie 才能发送回复 →
      </button>
      <span v-else class="text-[11px] text-muted-foreground">
        {{ content.length }} 字符
      </span>

      <Button
        size="sm"
        :disabled="submitting || uploadingCount > 0 || !content.trim()"
        @click="submit"
      >
        <Send class="h-3.5 w-3.5" />
        {{ submitting ? '发送中...' : '发送回复' }}
      </Button>
    </div>
  </section>
</template>
