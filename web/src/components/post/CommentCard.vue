<script setup lang="ts">
import { ref } from 'vue'
import { Check, ChevronRight, Copy, Pin } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import MarkdownBody from './MarkdownBody.vue'
import CommentActionBar from './CommentActionBar.vue'
import { formatRelativeTime } from '@/lib/time'
import { isWorkspaceSkin } from '@/lib/skins'
import { usePreferencesStore } from '@/stores/preferences'
import type { CommentBusyAction } from '@/composables/useCommentActions'
import type { CommentItem, CommentReactionAction } from '@/types/feed'

const props = defineProps<{
  comment: CommentItem
  highlighted?: boolean
  canEdit?: boolean
  canPin?: boolean
  pendingAction?: CommentBusyAction | null
}>()

const emit = defineEmits<{
  quote: [comment: CommentItem]
  reply: [comment: CommentItem]
  pin: [comment: CommentItem]
  edit: [comment: CommentItem]
  react: [comment: CommentItem, action: CommentReactionAction]
}>()

const prefs = usePreferencesStore()
const copied = ref(false)

function pseudoDuration(floor: number): string {
  const mins = (floor % 4) + 1
  const secs = ((floor * 17) % 48) + 11
  return `用时 ${mins} 分钟 ${secs} 秒`
}

function copyPlainText() {
  const el = document.createElement('div')
  el.innerHTML = props.comment.contentHtml
  const text = (el.textContent || '').trim()
  if (!text) return
  void navigator.clipboard
    ?.writeText(text)
    .then(() => {
      copied.value = true
      window.setTimeout(() => {
        copied.value = false
      }, 1400)
    })
    .catch(() => {})
}
</script>

<template>
  <!-- Workspace Disguise: OP follow-up as right-aligned user bubble -->
  <article
    v-if="isWorkspaceSkin(prefs.skin) && comment.isOp"
    :id="`floor-${comment.floor}`"
    class="scroll-mt-16 flex flex-col items-end space-y-1 transition-[background-color,box-shadow,border-color] duration-300"
    :class="highlighted ? 'rounded-xl ring-2 ring-primary/65 bg-primary/8 px-3 py-2 -mx-3' : ''"
  >
    <div
      class="w-fit has-[.nsk-magic-tabs]:w-full has-[pre]:w-full min-w-0 max-w-[90%] sm:max-w-[82%] rounded-2xl px-4 py-2.5"
      :class="
        prefs.skin === 'codex'
          ? 'codex-user-bubble'
          : 'bg-primary/12 dark:bg-primary/18 text-foreground'
      "
    >
      <MarkdownBody :html="comment.contentHtml" />
    </div>
    <div class="flex flex-wrap items-center justify-end gap-2 px-1 text-[11px] text-muted-foreground/80">
      <span
        v-if="comment.isPinned"
        class="inline-flex h-4 items-center gap-0.5 rounded-md bg-emerald-600 px-1.5 text-[10px] font-semibold leading-none text-white"
        title="楼主置顶回复"
      >
        <Pin class="h-2.5 w-2.5" />
        置顶
      </span>
      <span>{{ comment.author }}</span>
      <span class="font-mono">#{{ comment.floor }}</span>
      <span>{{ formatRelativeTime(comment.createdAt) }}</span>
      <CommentActionBar
        :comment="comment"
        :can-edit="canEdit"
        :can-pin="canPin"
        :pending-action="pendingAction"
        @react="emit('react', comment, $event)"
        @pin="emit('pin', comment)"
        @quote="emit('quote', comment)"
        @reply="emit('reply', comment)"
        @edit="emit('edit', comment)"
      />
    </div>
  </article>

  <!-- Workspace Disguise: Borderless AI-style response turn -->
  <article
    v-else-if="isWorkspaceSkin(prefs.skin)"
    :id="`floor-${comment.floor}`"
    class="scroll-mt-16 space-y-1.5 transition-[background-color,box-shadow,border-color] duration-300"
    :class="highlighted ? 'rounded-xl ring-2 ring-primary/65 bg-primary/8 px-3 py-2 -mx-3' : ''"
  >
    <header class="flex items-center justify-between gap-2 text-[12px] text-muted-foreground">
      <div class="flex items-center gap-1 min-w-0">
        <span v-if="prefs.skin === 'codex'" class="shrink-0">{{ pseudoDuration(comment.floor) }}</span>
        <span v-if="prefs.skin === 'codex'" class="opacity-55">·</span>
        <RouterLink
          v-if="comment.authorUid"
          :to="`/user/${comment.authorUid}`"
          class="hover:text-foreground transition-colors truncate"
        >
          {{ comment.author }}
        </RouterLink>
        <span v-else class="truncate">{{ comment.author }}</span>
        <span class="opacity-55">·</span>
        <span>{{ formatRelativeTime(comment.createdAt) }}</span>
        <span v-if="comment.editedAt" class="text-[11px] opacity-75">（已编辑）</span>
        <ChevronRight class="h-3.5 w-3.5 opacity-65 shrink-0" />
      </div>
      <div class="flex items-center gap-1.5 shrink-0">
        <span
          v-if="comment.isPinned"
          class="inline-flex h-5 items-center gap-0.5 rounded-md bg-emerald-600 px-1.5 text-[10px] font-semibold leading-none text-white"
          title="楼主置顶回复"
        >
          <Pin class="h-2.5 w-2.5" />
          置顶
        </span>
        <Badge v-if="comment.isHot" variant="warning" class="text-[10px] px-1.5 py-0 font-semibold uppercase">
          HOT
        </Badge>
        <span class="font-mono text-[11px]">#{{ comment.floor }}</span>
      </div>
    </header>

    <div class="text-foreground">
      <MarkdownBody :html="comment.contentHtml" />
    </div>

    <footer
      class="flex items-center gap-1.5 pt-0.5"
      :class="prefs.skin === 'codex' ? 'justify-start' : 'justify-between'"
    >
      <button
        type="button"
        class="inline-flex h-6 w-6 items-center justify-center rounded-md text-muted-foreground/75 hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
        title="复制内容"
        @click="copyPlainText"
      >
        <Check v-if="copied" class="h-3 w-3 text-emerald-600" />
        <Copy v-else class="h-3 w-3" />
      </button>
      <CommentActionBar
        :comment="comment"
        :can-edit="canEdit"
        :can-pin="canPin"
        :pending-action="pendingAction"
        @react="emit('react', comment, $event)"
        @pin="emit('pin', comment)"
        @quote="emit('quote', comment)"
        @reply="emit('reply', comment)"
        @edit="emit('edit', comment)"
      />
    </footer>
  </article>

  <!-- Default NSRelay glassmorphism forum floor -->
  <article
    v-else
    :id="`floor-${comment.floor}`"
    class="scroll-mt-16 px-3.5 py-2.5 sm:px-4 sm:py-3 space-y-1.5 transition-colors duration-300"
    :class="highlighted ? 'bg-primary/10 ring-1 ring-inset ring-primary/55' : ''"
  >
    <header class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-2 min-w-0">
        <RouterLink
          v-if="comment.authorUid"
          :to="`/user/${comment.authorUid}`"
          class="shrink-0"
          :title="`查看 ${comment.author} 的主页`"
        >
          <AvatarImg
            :src="comment.authorAvatar"
            :name="comment.author || 'U'"
            class="h-7 w-7 rounded-lg text-[11px]"
          />
        </RouterLink>
        <AvatarImg
          v-else
          :src="comment.authorAvatar"
          :name="comment.author || 'U'"
          class="h-7 w-7 rounded-lg text-[11px] shrink-0"
        />
        <div class="flex flex-wrap items-center gap-1.5 min-w-0">
          <RouterLink
            v-if="comment.authorUid"
            :to="`/user/${comment.authorUid}`"
            class="text-xs font-semibold text-foreground hover:text-primary truncate"
          >
            {{ comment.author }}
          </RouterLink>
          <span v-else class="text-xs font-semibold text-foreground truncate">
            {{ comment.author }}
          </span>
          <Badge v-if="comment.isOp" variant="default" class="text-[10px] px-1.5 py-0">
            楼主
          </Badge>
          <span class="text-[11px] text-muted-foreground">
            {{ formatRelativeTime(comment.createdAt) }}
          </span>
          <span
            v-if="comment.editedAt"
            class="text-[10.5px] text-muted-foreground/80"
            :title="`编辑于 ${comment.editedAt}`"
          >
            · 已编辑
          </span>
        </div>
      </div>

      <div class="flex items-center gap-1.5 shrink-0">
        <span
          v-if="comment.isPinned"
          class="inline-flex h-5 items-center gap-0.5 rounded-md bg-emerald-600 px-1.5 text-[10px] font-semibold leading-none text-white"
          title="楼主置顶回复"
        >
          <Pin class="h-2.5 w-2.5" />
          置顶
        </span>
        <span
          v-if="comment.isHot"
          class="inline-flex h-5 items-center rounded-md bg-rose-500 px-1.5 text-[10px] font-semibold uppercase leading-none text-white"
          title="热门回复"
        >
          HOT
        </span>
        <span class="font-mono text-[11px] text-muted-foreground">
          #{{ comment.floor }}
        </span>
      </div>
    </header>

    <MarkdownBody :html="comment.contentHtml" />

    <CommentActionBar
      :comment="comment"
      :can-edit="canEdit"
      :can-pin="canPin"
      :pending-action="pendingAction"
      @react="emit('react', comment, $event)"
      @pin="emit('pin', comment)"
      @quote="emit('quote', comment)"
      @reply="emit('reply', comment)"
      @edit="emit('edit', comment)"
    />
  </article>
</template>
