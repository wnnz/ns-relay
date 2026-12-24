<script setup lang="ts">
import { computed } from 'vue'
import { ChevronLeft, ChevronRight, MessageSquare, UserCheck } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import GlassSelect from '@/components/ui/GlassSelect.vue'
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

const pageOptions = computed(() =>
  Array.from({ length: props.totalPages }, (_, i) => ({
    value: i + 1,
    label: `${i + 1} / ${props.totalPages}`,
  })),
)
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

      <div v-if="totalPages > 1" class="flex items-center gap-1">
        <Button size="icon" variant="ghost" class="h-7 w-7" :disabled="currentPage <= 1" aria-label="上一页" @click="emit('go-page', currentPage - 1)">
          <ChevronLeft class="h-3.5 w-3.5" />
        </Button>
        <GlassSelect
          :model-value="currentPage"
          :options="pageOptions"
          size="xs"
          aria-label="选择页码"
          class="w-auto min-w-[4.75rem] font-mono"
          @update:model-value="emit('go-page', $event)"
        />
        <Button size="icon" variant="ghost" class="h-7 w-7" :disabled="currentPage >= totalPages" aria-label="下一页" @click="emit('go-page', currentPage + 1)">
          <ChevronRight class="h-3.5 w-3.5" />
        </Button>
      </div>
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

    <div v-if="totalPages > 1" class="flex items-center justify-between pt-1">
      <Button size="sm" variant="secondary" :disabled="currentPage <= 1" @click="emit('go-page', currentPage - 1)">
        <ChevronLeft class="h-4 w-4" />
        上一页
      </Button>
      <Button size="sm" variant="secondary" :disabled="currentPage >= totalPages" @click="emit('go-page', currentPage + 1)">
        下一页
        <ChevronRight class="h-4 w-4" />
      </Button>
    </div>
  </section>
</template>
