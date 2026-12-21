<script setup lang="ts">
import GlassDialog from '@/components/ui/GlassDialog.vue'
import Button from '@/components/ui/Button.vue'
import type { PendingPaidReaction } from '@/composables/useCommentActions'

defineProps<{
  target: PendingPaidReaction | null
}>()

const emit = defineEmits<{
  cancel: []
  confirm: []
}>()
</script>

<template>
  <GlassDialog
    :open="Boolean(target)"
    :title="target?.action === 'like' ? '确认投喂鸡腿' : '确认点踩该回复'"
    class="max-w-lg"
    @update:open="!$event && emit('cancel')"
  >
    <div v-if="target" class="space-y-4">
      <p class="text-xs sm:text-[13px] text-muted-foreground leading-relaxed">
        <template v-if="target.action === 'like'">
          将向 <strong class="text-foreground">@{{ target.comment.author }}</strong> 的
          <span class="font-mono">#{{ target.comment.floor }}</span> 回复投喂鸡腿。每日免费额度内不扣除个人鸡腿，超出后将消耗 1 个鸡腿，操作不可撤销。
        </template>
        <template v-else>
          将对 <strong class="text-foreground">@{{ target.comment.author }}</strong> 的
          <span class="font-mono">#{{ target.comment.floor }}</span> 回复进行点踩（反对）。按 NodeSeek 规则将消耗你 2 个鸡腿，且操作不可撤销。
        </template>
      </p>
      <div class="flex items-center justify-end gap-2">
        <Button size="sm" variant="ghost" @click="emit('cancel')">取消</Button>
        <Button
          size="sm"
          :variant="target.action === 'dislike' ? 'destructive' : 'default'"
          @click="emit('confirm')"
        >
          {{ target.action === 'like' ? '确认投喂' : '确认点踩' }}
        </Button>
      </div>
    </div>
  </GlassDialog>
</template>
