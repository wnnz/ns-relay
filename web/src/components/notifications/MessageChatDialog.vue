<script setup lang="ts">
import { computed, ref, toRef } from 'vue'
import { ExternalLink, ImagePlus, Loader2, RefreshCw, Send } from 'lucide-vue-next'
import GlassDialog from '@/components/ui/GlassDialog.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import Button from '@/components/ui/Button.vue'
import Textarea from '@/components/ui/Textarea.vue'
import MarkdownBody from '@/components/post/MarkdownBody.vue'
import StickerPickerPopover from '@/components/compose/StickerPickerPopover.vue'
import { useDirectMessage } from '@/composables/useDirectMessage'
import { useNsAccountStore } from '@/stores/nsAccount'
import { formatRelativeTime } from '@/lib/time'

const props = defineProps<{
  open: boolean
  peerUid: number
  peerName?: string
  peerAvatar?: string
}>()

const emit = defineEmits<{
  'update:open': [value: boolean]
  viewed: [peerUid: number]
  sent: [peerUid: number]
}>()

const ns = useNsAccountStore()
const scrollEl = ref<HTMLElement | null>(null)
const fileInput = ref<HTMLInputElement | null>(null)
const areaComp = ref<{ elRef: HTMLTextAreaElement | null } | null>(null)
const rawTextarea = computed(() => areaComp.value?.elRef ?? null)

const {
  loading,
  sending,
  error,
  draft,
  useMarkdown,
  displayName,
  displayAvatar,
  messages,
  uploadingCount,
  isDragging,
  handlePaste,
  handleDrop,
  handleDragOver,
  handleDragLeave,
  loadThread,
  insertSticker,
  onPickImage,
  send,
} = useDirectMessage(
  toRef(props, 'open'),
  toRef(props, 'peerUid'),
  toRef(props, 'peerName'),
  toRef(props, 'peerAvatar'),
  rawTextarea,
  scrollEl,
  {
    onViewed: (uid) => emit('viewed', uid),
    onSent: (uid) => emit('sent', uid),
  },
)

function onKeydown(e: KeyboardEvent) {
  if ((e.ctrlKey || e.metaKey) && e.key === 'Enter') {
    e.preventDefault()
    void send()
  }
}
</script>

<template>
  <GlassDialog
    :open="open"
    :title="`与 ${displayName} 的私信`"
    class="max-w-2xl"
    @update:open="emit('update:open', $event)"
  >
    <div class="flex flex-col h-[min(66dvh,540px)]">
      <div class="flex items-center justify-between gap-2 pb-2.5 border-b border-border/60 shrink-0">
        <RouterLink
          v-if="peerUid"
          :to="`/user/${peerUid}`"
          class="flex items-center gap-2.5 min-w-0 group"
          @click="emit('update:open', false)"
        >
          <AvatarImg :src="displayAvatar" :name="displayName" class="h-8 w-8 rounded-xl text-xs shrink-0" />
          <div class="min-w-0">
            <div class="flex items-center gap-1.5">
              <span class="text-xs sm:text-[13px] font-semibold text-foreground group-hover:text-primary truncate">
                {{ displayName }}
              </span>
              <ExternalLink class="h-3 w-3 text-muted-foreground shrink-0" />
            </div>
            <p class="text-[11px] font-mono text-muted-foreground">UID {{ peerUid }}</p>
          </div>
        </RouterLink>
        <Button size="sm" variant="secondary" :disabled="loading" @click="loadThread(false)">
          <RefreshCw class="h-3.5 w-3.5" :class="loading ? 'animate-spin' : ''" />
          刷新
        </Button>
      </div>

      <div ref="scrollEl" class="flex-1 overflow-y-auto py-3 space-y-3 pr-1">
        <div v-if="loading && messages.length === 0" class="py-12 text-center text-xs text-muted-foreground">
          正在加载聊天记录...
        </div>
        <div v-else-if="error && messages.length === 0" class="py-12 text-center space-y-2.5">
          <p class="text-xs text-destructive">{{ error }}</p>
          <Button size="sm" variant="secondary" @click="loadThread(false)">重试</Button>
        </div>
        <div v-else-if="messages.length === 0" class="py-12 text-center text-xs text-muted-foreground">
          暂无历史私信，发一条消息开始对话吧。
        </div>

        <div
          v-for="m in messages"
          :key="m.id || `${m.senderId}-${m.createdAt}`"
          class="flex items-start gap-2"
          :class="m.fromMe ? 'justify-end' : 'justify-start'"
        >
          <AvatarImg
            v-if="!m.fromMe"
            :src="m.avatar || displayAvatar"
            :name="m.senderName || displayName"
            class="h-7 w-7 rounded-lg text-[11px] shrink-0 mt-0.5"
          />
          <div class="max-w-[82%] space-y-1" :class="m.fromMe ? 'items-end flex flex-col' : ''">
            <div
              class="rounded-xl px-3 py-2 text-xs sm:text-[13px] leading-relaxed break-words"
              :class="m.fromMe ? 'bg-primary/14 border border-primary/30 text-foreground' : 'glass-panel text-foreground'"
            >
              <MarkdownBody
                :markdown="m.isMarkdown ? m.content : undefined"
                :plain-text="!m.isMarkdown ? m.content : undefined"
                @navigate="emit('update:open', false)"
              />
            </div>
            <span v-if="m.createdAt" class="text-[10.5px] font-mono text-muted-foreground px-1">
              {{ formatRelativeTime(m.createdAt) }}
            </span>
          </div>
        </div>
      </div>

      <div class="pt-2.5 border-t border-border/60 space-y-2 shrink-0">
        <div class="rounded-xl transition-shadow" :class="isDragging ? 'ring-2 ring-primary' : ''">
          <Textarea
            ref="areaComp"
            v-model="draft"
            :rows="2"
            :disabled="sending"
            placeholder="输入私信内容（支持粘贴图片与表情，Ctrl + Enter 发送）..."
            class="min-h-[60px] max-h-32 text-xs sm:text-[13px] resize-none"
            @keydown="onKeydown"
            @paste="handlePaste"
            @drop="handleDrop"
            @dragover="handleDragOver"
            @dragleave="handleDragLeave"
          />
        </div>
        <div class="flex items-center justify-between gap-2">
          <div class="flex items-center gap-1.5">
            <input
              ref="fileInput"
              type="file"
              accept="image/png,image/jpeg,image/gif,image/webp,image/avif"
              multiple
              class="hidden"
              @change="onPickImage"
            />
            <StickerPickerPopover compact @select="insertSticker" />
            <button
              type="button"
              class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-accent hover:text-foreground transition-colors cursor-pointer"
              :disabled="uploadingCount > 0"
              :title="ns.nodeImage.configured ? '上传图片至私信' : '请先在设置页配置 NodeImage API Key'"
              aria-label="上传图片"
              @click="fileInput?.click()"
            >
              <Loader2 v-if="uploadingCount > 0" class="h-3.5 w-3.5 animate-spin" />
              <ImagePlus v-else class="h-3.5 w-3.5" />
            </button>
            <label class="inline-flex items-center gap-1.5 pl-1 text-xs text-muted-foreground cursor-pointer select-none">
              <input v-model="useMarkdown" type="checkbox" class="accent-primary" />
              <span>Markdown</span>
            </label>
          </div>
          <Button size="sm" :disabled="sending || uploadingCount > 0 || !draft.trim()" @click="send">
            <Send class="h-3.5 w-3.5" />
            {{ sending ? '发送中...' : '发送私信' }}
          </Button>
        </div>
      </div>
    </div>
  </GlassDialog>
</template>
