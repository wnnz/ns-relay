<script setup lang="ts">
import { ref } from 'vue'
import { Check, ChevronRight, Copy, CornerUpLeft } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import MarkdownBody from './MarkdownBody.vue'
import { formatRelativeTime } from '@/lib/utils'
import { usePreferencesStore } from '@/stores/preferences'
import type { CommentItem } from '@/types/feed'

const props = defineProps<{
  comment: CommentItem
  highlighted?: boolean
}>()

const emit = defineEmits<{
  reply: [comment: CommentItem]
}>()

const prefs = usePreferencesStore()
const copied = ref(false)

function copyPlainText() {
  const el = document.createElement('div')
  el.innerHTML = props.comment.contentHtml
  const text = (el.textContent || '').trim()
  if (!text) return
  void navigator.clipboard?.writeText(text).then(() => {
    copied.value = true
    window.setTimeout(() => {
      copied.value = false
    }, 1400)
  })
}
</script>

<template>
  <!-- Antigravity 2.0: OP follow-up as right-aligned user bubble -->
  <article
    v-if="prefs.skin === 'antigravity' && comment.isOp"
    :id="`floor-${comment.floor}`"
    class="scroll-mt-20 flex flex-col items-end space-y-1 transition-all duration-300"
    :class="highlighted ? 'rounded-xl ring-2 ring-primary/65 bg-primary/8 px-3 py-2 -mx-3' : ''"
  >
    <div class="w-fit max-w-[90%] sm:max-w-[82%] rounded-2xl bg-primary/12 dark:bg-primary/18 px-4 py-2.5">
      <MarkdownBody :html="comment.contentHtml" />
    </div>
    <div class="flex items-center gap-2 px-1 text-[11px] text-muted-foreground/80">
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded-md px-1 py-0.5 hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
        :title="`引用回复 @${comment.author} #${comment.floor}`"
        @click="emit('reply', comment)"
      >
        <CornerUpLeft class="h-3 w-3" />
      </button>
      <span>{{ comment.author }}</span>
      <span class="font-mono">#{{ comment.floor }}</span>
      <span>{{ formatRelativeTime(comment.createdAt) }}</span>
    </div>
  </article>

  <!-- Antigravity 2.0: Borderless AI-style response turn on pure white canvas -->
  <article
    v-else-if="prefs.skin === 'antigravity'"
    :id="`floor-${comment.floor}`"
    class="scroll-mt-20 space-y-1.5 transition-all duration-300"
    :class="highlighted ? 'rounded-xl ring-2 ring-primary/65 bg-primary/8 px-3 py-2 -mx-3' : ''"
  >
    <header class="flex items-center gap-1 text-[12px] text-muted-foreground">
      <RouterLink
        v-if="comment.authorUid"
        :to="`/user/${comment.authorUid}`"
        class="hover:text-foreground transition-colors"
      >
        {{ comment.author }}
      </RouterLink>
      <span v-else>{{ comment.author }}</span>
      <span class="opacity-55">·</span>
      <span>{{ formatRelativeTime(comment.createdAt) }}</span>
      <ChevronRight class="h-3 w-3 opacity-60" />
    </header>

    <div class="text-foreground">
      <MarkdownBody :html="comment.contentHtml" />
    </div>

    <footer class="flex items-center gap-1 pt-0.5 text-[11px] text-muted-foreground/75">
      <button
        type="button"
        class="inline-flex h-6 w-6 items-center justify-center rounded-md hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
        title="复制内容"
        @click="copyPlainText"
      >
        <Check v-if="copied" class="h-3 w-3 text-emerald-600" />
        <Copy v-else class="h-3 w-3" />
      </button>
      <button
        type="button"
        class="inline-flex h-6 w-6 items-center justify-center rounded-md hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
        :title="`引用回复 @${comment.author} #${comment.floor}`"
        @click="emit('reply', comment)"
      >
        <CornerUpLeft class="h-3 w-3" />
      </button>
      <span class="font-mono pl-1">#{{ comment.floor }}</span>
    </footer>
  </article>

  <!-- Default NSRelay glassmorphism forum floor -->
  <article
    v-else
    :id="`floor-${comment.floor}`"
    class="scroll-mt-20 px-3.5 py-2.5 sm:px-4 sm:py-3 space-y-1.5 transition-colors duration-300"
    :class="highlighted ? 'bg-primary/10 ring-1 ring-inset ring-primary/55' : ''"
  >
    <header class="flex items-center justify-between gap-2">
      <div class="flex items-center gap-2 min-w-0">
        <AvatarImg
          :src="comment.authorAvatar"
          :name="comment.author || 'U'"
          class="h-6 w-6 rounded-lg text-[11px]"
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
        </div>
      </div>

      <div class="flex items-center gap-2 shrink-0">
        <button
          type="button"
          class="inline-flex items-center gap-0.5 rounded-md px-1.5 py-0.5 text-[11px] text-muted-foreground hover:bg-accent hover:text-primary transition-colors cursor-pointer"
          :title="`引用回复 @${comment.author} #${comment.floor}`"
          @click="emit('reply', comment)"
        >
          <CornerUpLeft class="h-3 w-3" />
          <span class="hidden sm:inline">回复</span>
        </button>
        <span class="font-mono text-[11px] text-muted-foreground">
          #{{ comment.floor }}
        </span>
      </div>
    </header>

    <MarkdownBody :html="comment.contentHtml" />
  </article>
</template>
