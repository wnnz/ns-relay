<script setup lang="ts">
import NotificationRow from '@/components/notifications/NotificationRow.vue'
import type { NotificationItem } from '@/types/account'

defineProps<{
  items: NotificationItem[]
}>()

const emit = defineEmits<{
  openChat: [item: NotificationItem]
  markOne: [item: NotificationItem]
}>()
</script>

<template>
  <div class="glass-card rounded-2xl divide-y divide-border/55 overflow-hidden">
    <NotificationRow
      v-for="item in items"
      :key="item.id"
      :item="item"
      @open-chat="emit('openChat', $event)"
      @mark-one="emit('markOne', $event)"
    />
  </div>
</template>
