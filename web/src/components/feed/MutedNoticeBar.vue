<script setup lang="ts">
import Button from '@/components/ui/Button.vue'

defineProps<{
  mutedCount: number
  showMuted: boolean
  itemUnit?: string
}>()

const emit = defineEmits<{
  toggle: []
}>()
</script>

<template>
  <div
    v-if="mutedCount > 0 || showMuted"
    class="flex items-center justify-between px-1 text-xs text-muted-foreground"
  >
    <span>
      {{ showMuted ? '当前已显示全部被屏蔽内容' : `内容净化已隐藏本页 ${mutedCount} 条${itemUnit || '帖子'}` }}
    </span>
    <Button size="xs" variant="ghost" class="h-7 px-2 text-xs text-primary" @click="emit('toggle')">
      {{ showMuted ? '恢复隐藏' : '临时查看' }}
    </Button>
  </div>
</template>
