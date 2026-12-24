<script setup lang="ts">
import { Drumstick, Loader2, Pencil, Pin, Quote, Reply, ThumbsDown, ThumbsUp } from 'lucide-vue-next'
import type { CommentBusyAction } from '@/composables/useCommentActions'
import type { CommentItem, CommentReactionAction } from '@/types/feed'

defineProps<{
  comment: CommentItem
  canEdit?: boolean
  canPin?: boolean
  pendingAction?: CommentBusyAction | null
}>()

const emit = defineEmits<{
  react: [action: CommentReactionAction]
  pin: []
  quote: []
  reply: []
  edit: []
}>()
</script>

<template>
  <div class="flex flex-wrap items-center justify-end gap-1.5 sm:gap-2.5 pt-1 text-[11.5px] text-muted-foreground select-none">
    <button
      type="button"
      class="inline-flex h-6 items-center gap-1 rounded-md px-1.5 transition-colors cursor-pointer disabled:cursor-default"
      :class="
        comment.upvoted
          ? 'bg-primary/12 text-primary font-medium'
          : 'hover:bg-accent/70 hover:text-foreground'
      "
      :disabled="Boolean(pendingAction) || Boolean(comment.upvoted)"
      :title="comment.upvoted ? '已点赞' : '点赞（免费，为作者增加星尘）'"
      @click="emit('react', 'upvote')"
    >
      <Loader2 v-if="pendingAction === 'upvote'" class="h-3.5 w-3.5 animate-spin" />
      <ThumbsUp v-else class="h-3.5 w-3.5" />
      <span class="font-mono">{{ comment.upvoteCount ?? 0 }}</span>
    </button>

    <button
      type="button"
      class="inline-flex h-6 items-center gap-1 rounded-md px-1.5 transition-colors cursor-pointer disabled:cursor-default"
      :class="
        comment.liked
          ? 'bg-amber-500/14 text-amber-600 dark:text-amber-400 font-medium'
          : 'hover:bg-accent/70 hover:text-amber-600 dark:hover:text-amber-400'
      "
      :disabled="Boolean(pendingAction) || Boolean(comment.liked)"
      :title="comment.liked ? '已投喂鸡腿' : '投喂鸡腿（每日免费额度内不扣鸡腿，超出消耗 1 鸡腿）'"
      @click="emit('react', 'like')"
    >
      <Loader2 v-if="pendingAction === 'like'" class="h-3.5 w-3.5 animate-spin" />
      <Drumstick v-else class="h-3.5 w-3.5" />
      <span class="font-mono">{{ comment.likeCount ?? 0 }}</span>
    </button>

    <button
      type="button"
      class="inline-flex h-6 items-center gap-1 rounded-md px-1.5 transition-colors cursor-pointer disabled:cursor-default"
      :class="
        comment.disliked
          ? 'bg-rose-500/14 text-rose-600 dark:text-rose-400 font-medium'
          : 'hover:bg-accent/70 hover:text-rose-600 dark:hover:text-rose-400'
      "
      :disabled="Boolean(pendingAction) || Boolean(comment.disliked)"
      :title="comment.disliked ? '已点踩' : '点踩（反对，消耗 2 鸡腿）'"
      @click="emit('react', 'dislike')"
    >
      <Loader2 v-if="pendingAction === 'dislike'" class="h-3.5 w-3.5 animate-spin" />
      <ThumbsDown v-else class="h-3.5 w-3.5" />
      <span class="font-mono">{{ comment.dislikeCount ?? 0 }}</span>
    </button>

    <button
      v-if="canPin"
      type="button"
      class="inline-flex h-6 items-center gap-1 rounded-md px-1.5 transition-colors cursor-pointer disabled:cursor-default"
      :class="
        comment.isPinned
          ? 'bg-emerald-500/14 text-emerald-600 dark:text-emerald-400 font-medium'
          : 'hover:bg-accent/70 hover:text-foreground'
      "
      :disabled="Boolean(pendingAction)"
      :title="comment.isPinned ? '取消置顶该回复' : '置顶该回复（消耗 5 鸡腿）'"
      @click="emit('pin')"
    >
      <Loader2 v-if="pendingAction === 'pin'" class="h-3 w-3 animate-spin" />
      <Pin v-else class="h-3 w-3" />
      <span>{{ comment.isPinned ? '已置顶' : '置顶' }}</span>
    </button>

    <button
      type="button"
      class="inline-flex h-6 items-center gap-1 rounded-md px-1.5 hover:bg-accent/70 hover:text-foreground transition-colors cursor-pointer"
      :title="`引用回复 @${comment.author} #${comment.floor}`"
      @click="emit('quote')"
    >
      <Quote class="h-3 w-3" />
      <span>引用</span>
    </button>

    <button
      v-if="canEdit"
      type="button"
      class="inline-flex h-6 items-center gap-1 rounded-md px-1.5 hover:bg-accent/70 hover:text-primary transition-colors cursor-pointer"
      title="编辑我的回复"
      @click="emit('edit')"
    >
      <Pencil class="h-3 w-3" />
      <span>编辑</span>
    </button>

    <button
      v-else
      type="button"
      class="inline-flex h-6 items-center gap-1 rounded-md px-1.5 hover:bg-accent/70 hover:text-foreground transition-colors cursor-pointer"
      :title="`回复 @${comment.author} #${comment.floor}`"
      @click="emit('reply')"
    >
      <Reply class="h-3 w-3" />
      <span>回复</span>
    </button>
  </div>
</template>
