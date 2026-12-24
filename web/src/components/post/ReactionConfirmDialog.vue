<script setup lang="ts">
import { computed } from 'vue'
import GlassDialog from '@/components/ui/GlassDialog.vue'
import Button from '@/components/ui/Button.vue'
import type { PendingPaidReaction } from '@/composables/useCommentActions'

const props = defineProps<{
  target: PendingPaidReaction | null
}>()

const emit = defineEmits<{
  cancel: []
  confirm: []
}>()

const dialogMeta = computed(() => {
  switch (props.target?.action) {
    case 'like':
      return { title: '确认投喂鸡腿', confirmLabel: '确认投喂', variant: 'default' as const }
    case 'dislike':
      return { title: '确认点踩该回复', confirmLabel: '确认点踩', variant: 'destructive' as const }
    case 'pin':
      return { title: '确认置顶该回复', confirmLabel: '确认置顶', variant: 'default' as const }
    case 'unpin':
      return { title: '确认取消置顶', confirmLabel: '取消置顶', variant: 'secondary' as const }
    default:
      return { title: '确认操作', confirmLabel: '确认', variant: 'default' as const }
  }
})
</script>

<template>
  <GlassDialog
    :open="Boolean(target)"
    :title="dialogMeta.title"
    class="max-w-lg"
    @update:open="!$event && emit('cancel')"
  >
    <div v-if="target" class="space-y-4">
      <p class="text-xs sm:text-[13px] text-muted-foreground leading-relaxed">
        <template v-if="target.action === 'like'">
          将向 <strong class="text-foreground">@{{ target.comment.author }}</strong> 的
          <span class="font-mono">{{ target.comment.floor === 0 ? '主楼主题' : `#${target.comment.floor} 回复` }}</span> 投喂鸡腿。每日免费额度内不扣除个人鸡腿，超出后将消耗 1 个鸡腿，操作不可撤销。
        </template>
        <template v-else-if="target.action === 'dislike'">
          将对 <strong class="text-foreground">@{{ target.comment.author }}</strong> 的
          <span class="font-mono">{{ target.comment.floor === 0 ? '主楼主题' : `#${target.comment.floor} 回复` }}</span> 进行点踩（反对）。按 NodeSeek 规则将消耗你 2 个鸡腿，且操作不可撤销。
        </template>
        <template v-else-if="target.action === 'pin'">
          将置顶 <strong class="text-foreground">@{{ target.comment.author }}</strong> 的
          <span class="font-mono">#{{ target.comment.floor }}</span> 回复至帖子第 1 页顶部。按 NodeSeek 官方规则，置顶评论将消耗你 5 个鸡腿。
        </template>
        <template v-else>
          确定取消 <strong class="text-foreground">@{{ target.comment.author }}</strong> 的
          <span class="font-mono">#{{ target.comment.floor }}</span> 回复的置顶状态吗？
        </template>
      </p>
      <div class="flex items-center justify-end gap-2">
        <Button size="sm" variant="ghost" @click="emit('cancel')">取消</Button>
        <Button size="sm" :variant="dialogMeta.variant" @click="emit('confirm')">
          {{ dialogMeta.confirmLabel }}
        </Button>
      </div>
    </div>
  </GlassDialog>
</template>
