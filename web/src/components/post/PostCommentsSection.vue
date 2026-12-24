<script setup lang="ts">
import { MessageSquare, UserCheck } from 'lucide-vue-next'
import PaginationBar from '@/components/ui/PaginationBar.vue'
import CommentCard from './CommentCard.vue'
import { isWorkspaceSkin } from '@/lib/skins'
import { usePreferencesStore } from '@/stores/preferences'
import type { CommentBusyAction } from '@/composables/useCommentActions'
import type { CommentItem, CommentReactionAction } from '@/types/feed'

const props = defineProps<{
  comments: CommentItem[]
  totalPages: number
  currentPage: number
  opOnly: boolean
  highlightedFloor: number | null
  canEditComment: (comment: CommentItem) => boolean
  canPinComment: (comment: CommentItem) => boolean
  pendingActionFor: (comment: CommentItem) => CommentBusyAction | null
}>()

const emit = defineEmits<{
  'update:opOnly': [value: boolean]
  'go-page': [page: number]
  quote: [comment: CommentItem]
  reply: [comment: CommentItem]
  pin: [comment: CommentItem]
  edit: [comment: CommentItem]
  react: [comment: CommentItem, action: CommentReactionAction]
}>()

const prefs = usePreferencesStore()
</script>

<template>
  <section :class="isWorkspaceSkin(prefs.skin) ? 'space-y-4' : 'space-y-2'">
    <div class="flex flex-wrap items-center justify-between gap-2 px-1">
      <div class="flex items-center gap-2">
        <h2
          v-if="isWorkspaceSkin(prefs.skin)"
          class="text-xs font-medium text-muted-foreground"
        >
          {{ prefs.skin === 'codex' ? `验证通过：共 ${comments.length} 条回复记录` : `已生成 ${comments.length} 条上下文` }}
        </h2>
        <h2 v-else class="text-xs sm:text-sm font-semibold flex items-center gap-1.5">
          <MessageSquare class="h-3.5 w-3.5 text-primary" />
          楼层讨论（{{ comments.length }}）
        </h2>
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-lg px-2.5 py-0.5 text-[11px] font-medium transition-colors cursor-pointer"
          :class="opOnly ? 'bg-primary text-primary-foreground' : 'glass-pill text-muted-foreground hover:text-foreground'"
          @click="emit('update:opOnly', !opOnly)"
        >
          <UserCheck class="h-3 w-3" />
          只看楼主
        </button>
      </div>

      <PaginationBar
        :current-page="currentPage"
        :total-pages="totalPages"
        compact
        @go="emit('go-page', $event)"
      />
    </div>

    <div
      v-if="comments.length === 0"
      :class="
        isWorkspaceSkin(prefs.skin)
          ? 'py-6 text-center text-xs text-muted-foreground'
          : 'glass-panel rounded-2xl p-4 text-center text-xs text-muted-foreground'
      "
    >
      {{ opOnly ? '本页暂无楼主回复。' : '本页暂无楼层回复，欢迎抢沙发。' }}
    </div>
    <div
      v-else
      :class="
        isWorkspaceSkin(prefs.skin)
          ? 'space-y-6 py-1'
          : 'glass-card rounded-2xl divide-y divide-border/55 overflow-hidden'
      "
    >
      <CommentCard
        v-for="c in comments"
        :key="c.id"
        :comment="c"
        :highlighted="highlightedFloor === c.floor"
        :can-edit="canEditComment(c)"
        :can-pin="canPinComment(c)"
        :pending-action="pendingActionFor(c)"
        @quote="emit('quote', $event)"
        @reply="emit('reply', $event)"
        @pin="emit('pin', $event)"
        @edit="emit('edit', $event)"
        @react="(cmt, act) => emit('react', cmt, act)"
      />
    </div>

    <PaginationBar
      :current-page="currentPage"
      :total-pages="totalPages"
      @go="emit('go-page', $event)"
    />
  </section>
</template>
