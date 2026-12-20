<script setup lang="ts">
import { CornerUpLeft } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import MarkdownBody from './MarkdownBody.vue'
import { formatRelativeTime } from '@/lib/utils'
import type { CommentItem } from '@/types/feed'

defineProps<{
  comment: CommentItem
}>()

const emit = defineEmits<{
  reply: [comment: CommentItem]
}>()
</script>

<template>
  <article :id="`floor-${comment.floor}`" class="scroll-mt-20 px-3.5 py-2.5 sm:px-4 sm:py-3 space-y-1.5">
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
