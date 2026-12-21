<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import {
  ArrowRight,
  ArrowUp,
  AudioLines,
  ChevronDown,
  Mic,
  PencilLine,
  Shield,
  Sparkles,
} from 'lucide-vue-next'
import MarkdownToolbar from '@/components/compose/MarkdownToolbar.vue'
import MarkdownBody from './MarkdownBody.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import type { SkinId } from '@/lib/skins'

const props = defineProps<{
  skin: SkinId
  modelValue: string
  previewMode: boolean
  submitting: boolean
  uploadingCount: number
  isDragging: boolean
}>()

const emit = defineEmits<{
  'update:modelValue': [value: string]
  'update:previewMode': [value: boolean]
  'upload-files': [files: File[]]
  'insert-snippet': [snippet: string]
  paste: [event: ClipboardEvent]
  drop: [event: DragEvent]
  dragover: [event: DragEvent]
  dragleave: [event: DragEvent]
  submit: []
}>()

const ns = useNsAccountStore()
const areaRef = ref<HTMLTextAreaElement | null>(null)

function autoResize() {
  const el = areaRef.value
  if (!el) return
  el.style.height = 'auto'
  el.style.height = `${Math.min(el.scrollHeight, 160)}px`
}

watch(() => props.modelValue, () => void nextTick(autoResize))

function onInput(event: Event) {
  emit('update:modelValue', (event.target as HTMLTextAreaElement).value)
  autoResize()
}

defineExpose({ areaRef, autoResize })
</script>

<template>
  <Teleport defer to="#ag-composer-slot">
    <!-- Codex 1:1 Docked Reply Composer ("和 Codex 一起工作") -->
    <section
      v-if="skin === 'codex'"
      class="codex-composer-surface px-4 pt-3 pb-2.5 space-y-2 transition-colors"
      :class="isDragging ? 'ring-2 ring-primary' : ''"
    >
      <textarea
        v-if="!previewMode"
        ref="areaRef"
        :value="modelValue"
        rows="1"
        placeholder="和 Codex 一起工作"
        class="block w-full min-h-[24px] max-h-[160px] resize-none overflow-y-auto bg-transparent text-[13.5px] leading-6 text-foreground placeholder:text-muted-foreground/75 focus:outline-none"
        @input="onInput"
        @paste="emit('paste', $event)"
        @drop="emit('drop', $event)"
        @dragover="emit('dragover', $event)"
        @dragleave="emit('dragleave', $event)"
        @keydown.ctrl.enter.prevent="emit('submit')"
        @keydown.meta.enter.prevent="emit('submit')"
      />
      <div v-else class="max-h-[160px] overflow-y-auto py-0.5">
        <MarkdownBody v-if="modelValue.trim()" :markdown="modelValue" />
        <p v-else class="text-xs text-muted-foreground">暂无预览内容</p>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 text-[12px]">
          <MarkdownToolbar
            compact
            :uploading="uploadingCount > 0"
            :preview-mode="previewMode"
            :node-image-configured="ns.nodeImage.configured"
            @upload-files="emit('upload-files', $event)"
            @insert-snippet="emit('insert-snippet', $event)"
            @toggle-preview="emit('update:previewMode', !previewMode)"
          />
          <button
            type="button"
            class="codex-access-text inline-flex items-center gap-1 rounded-md px-1 py-0.5 font-medium hover:opacity-85 transition-opacity cursor-pointer"
            :title="ns.account.bound ? '已连接会话（点击切换预览）' : '点击导入会话凭证'"
            @click="ns.account.bound ? emit('update:previewMode', !previewMode) : (ns.cookieModalOpen = true)"
          >
            <span>{{ ns.account.bound ? (previewMode ? '预览模式' : '完全访问') : '未绑定凭证' }}</span>
          </button>
        </div>

        <div class="flex items-center gap-2 shrink-0 text-[12px] text-muted-foreground">
          <span class="hidden sm:inline-flex items-center gap-1">
            <span>GPT-5.3 Astra 高</span>
            <ChevronDown class="h-3.5 w-3.5 opacity-70" />
          </span>

          <button
            type="button"
            class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            :title="previewMode ? '返回编辑' : '预览 Markdown'"
            @click="emit('update:previewMode', !previewMode)"
          >
            <PencilLine v-if="previewMode" class="h-3.5 w-3.5" />
            <Mic v-else class="h-3.5 w-3.5" />
          </button>

          <button
            type="button"
            class="codex-send-btn inline-flex h-7 w-7 items-center justify-center rounded-xl transition-opacity disabled:opacity-50 cursor-pointer disabled:cursor-not-allowed"
            :disabled="submitting || uploadingCount > 0 || !modelValue.trim()"
            title="发送回复 (Ctrl+Enter)"
            aria-label="发送回复"
            @click="emit('submit')"
          >
            <ArrowUp v-if="modelValue.trim()" class="h-3.5 w-3.5" />
            <AudioLines v-else class="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </section>

    <!-- Antigravity 2.0 Docked Reply Composer -->
    <section
      v-else
      class="ns-reply-box rounded-2xl border border-border bg-background px-3.5 pt-2.5 pb-2 space-y-1.5 transition-colors"
      :class="isDragging ? 'ring-2 ring-primary' : ''"
    >
      <textarea
        v-if="!previewMode"
        ref="areaRef"
        :value="modelValue"
        rows="1"
        placeholder="输入消息，@ 引用，Ctrl+V 粘贴图片，Ctrl+Enter 发送"
        class="block w-full min-h-[24px] max-h-[160px] resize-none overflow-y-auto bg-transparent text-[13.5px] leading-6 text-foreground placeholder:text-muted-foreground/75 focus:outline-none"
        @input="onInput"
        @paste="emit('paste', $event)"
        @drop="emit('drop', $event)"
        @dragover="emit('dragover', $event)"
        @dragleave="emit('dragleave', $event)"
        @keydown.ctrl.enter.prevent="emit('submit')"
        @keydown.meta.enter.prevent="emit('submit')"
      />
      <div v-else class="max-h-[160px] overflow-y-auto py-0.5">
        <MarkdownBody v-if="modelValue.trim()" :markdown="modelValue" />
        <p v-else class="text-xs text-muted-foreground">暂无预览内容</p>
      </div>

      <div class="flex flex-wrap items-center justify-between gap-2">
        <div class="flex flex-wrap items-center gap-1.5 text-[11.5px] text-muted-foreground">
          <MarkdownToolbar
            compact
            :uploading="uploadingCount > 0"
            :preview-mode="previewMode"
            :node-image-configured="ns.nodeImage.configured"
            @upload-files="emit('upload-files', $event)"
            @insert-snippet="emit('insert-snippet', $event)"
            @toggle-preview="emit('update:previewMode', !previewMode)"
          />
          <span class="hidden sm:inline-flex items-center gap-1 pl-0.5">
            <Sparkles class="h-3.5 w-3.5 text-primary" />
            <span class="font-medium text-foreground">Antigravity</span>
            <span class="text-muted-foreground">Markdown</span>
            <ChevronDown class="h-3 w-3 opacity-60" />
          </span>
          <span v-if="modelValue.length > 0" class="font-mono text-[11px] opacity-75">
            {{ modelValue.length }} 字符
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
            @click="emit('update:previewMode', !previewMode)"
          >
            <PencilLine v-if="previewMode" class="h-3.5 w-3.5" />
            <template v-else>
              <Shield class="h-3.5 w-3.5 opacity-75" />
              <span class="hidden sm:inline">预览</span>
            </template>
          </button>
          <button
            type="button"
            class="inline-flex h-7 w-7 items-center justify-center rounded-xl transition-colors disabled:opacity-45 cursor-pointer disabled:cursor-not-allowed"
            :class="modelValue.trim() ? 'bg-primary text-primary-foreground' : 'bg-foreground text-background'"
            :disabled="submitting || uploadingCount > 0 || !modelValue.trim()"
            title="发送回复 (Ctrl+Enter)"
            aria-label="发送回复"
            @click="emit('submit')"
          >
            <ArrowRight class="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </section>
  </Teleport>
</template>
