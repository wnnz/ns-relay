<script setup lang="ts">
import { computed } from 'vue'
import { Check, MessageSquare } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import { formatRelativeTime } from '@/lib/time'
import type { NotificationItem } from '@/types/account'

const props = defineProps<{
  item: NotificationItem
}>()

const emit = defineEmits<{
  openChat: [item: NotificationItem]
  markOne: [item: NotificationItem]
}>()

const target = computed(() => {
  if (props.item.type === 'message') return undefined
  if (props.item.postId) {
    const q = props.item.page && props.item.page > 1 ? `?page=${props.item.page}` : ''
    const h = props.item.floor ? `#floor-${props.item.floor}` : ''
    return `/post/${props.item.postId}${q}${h}`
  }
  if (props.item.actorUid) return `/user/${props.item.actorUid}`
  return undefined
})

const actionLabel = computed(() => {
  if (props.item.type === 'reply') return '回复了你的主题'
  if (props.item.type === 'at') return '在帖子中 @ 了你'
  return '站内私信'
})
</script>

<template>
  <div class="flex items-start gap-3 px-4 py-3 transition-colors hover:bg-accent/35">
    <component
      :is="item.actorUid ? 'RouterLink' : 'div'"
      :to="item.actorUid ? `/user/${item.actorUid}` : undefined"
      class="relative shrink-0 mt-0.5"
      :title="item.actorUid ? `查看 ${item.actor || '用户'} 主页` : undefined"
    >
      <AvatarImg :src="item.actorAvatar" :name="item.actor || 'N'" class="h-8 w-8 rounded-xl text-xs" />
      <span
        v-if="!item.read"
        class="absolute -right-0.5 -top-0.5 h-2.5 w-2.5 rounded-full bg-rose-500 ring-2 ring-background"
      />
    </component>

    <component
      :is="item.type === 'message' ? 'button' : target ? 'RouterLink' : 'div'"
      :type="item.type === 'message' ? 'button' : undefined"
      :to="target"
      class="min-w-0 flex-1 space-y-1 text-left"
      :class="item.type === 'message' && item.actorUid ? 'cursor-pointer' : ''"
      @click="item.type === 'message' ? emit('openChat', item) : !item.read ? emit('markOne', item) : undefined"
    >
      <div class="flex flex-wrap items-center gap-1.5 text-xs">
        <span class="font-semibold text-foreground">{{ item.actor || '系统通知' }}</span>
        <span class="text-muted-foreground">{{ actionLabel }}</span>
        <Badge v-if="item.floor" variant="outline" class="text-[10px] px-1.5 py-0 font-mono">
          #{{ item.floor }}
        </Badge>
        <span v-if="item.createdAt" class="text-[11px] text-muted-foreground ml-auto">
          {{ formatRelativeTime(item.createdAt) }}
        </span>
      </div>
      <p v-if="item.postTitle" class="text-sm font-medium text-link hover:text-link-hover hover:underline line-clamp-1">
        {{ item.postTitle }}
      </p>
      <p v-if="item.excerpt" class="text-xs text-muted-foreground leading-relaxed line-clamp-2">
        {{ item.excerpt }}
      </p>
    </component>

    <Button
      v-if="item.type === 'message' && item.actorUid"
      size="sm"
      variant="ghost"
      class="h-7 px-2 text-xs shrink-0 text-muted-foreground hover:text-primary"
      @click="emit('openChat', item)"
    >
      <MessageSquare class="h-3.5 w-3.5" />
      对话
    </Button>

    <Button
      v-else-if="!item.read && item.rawId && item.type !== 'message'"
      size="icon"
      variant="ghost"
      class="h-7 w-7 shrink-0 text-muted-foreground hover:text-primary"
      title="标为已读"
      aria-label="标为已读"
      @click="emit('markOne', item)"
    >
      <Check class="h-3.5 w-3.5" />
    </Button>
  </div>
</template>
