<script setup lang="ts">
import { computed, onActivated, onDeactivated, ref, watch } from 'vue'
import { AtSign, Bell, Check, CheckCheck, KeyRound, Mail, MessageCircleReply, MessageSquare } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import MessageChatDialog from '@/components/notifications/MessageChatDialog.vue'
import { accountApi } from '@/api/account'
import { notificationsCache } from '@/lib/viewCache'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { formatRelativeTime } from '@/lib/utils'
import type { NotificationCounts, NotificationItem } from '@/types/account'
import { ApiRequestError } from '@/types/api'

defineOptions({ name: 'NotificationsView' })

const ns = useNsAccountStore()
const toast = useToastStore()
const kind = ref<'reply' | 'at' | 'message'>('reply')
const loading = ref(false)
const marking = ref(false)
const error = ref('')
const items = ref<NotificationItem[]>([])
const counts = ref<NotificationCounts>({ unreadTotal: 0, reply: 0, at: 0, message: 0 })
const chatOpen = ref(false)
const chatPeerUid = ref(0)
const chatPeerName = ref('')
const chatPeerAvatar = ref('')

const tabItems = computed(() => [
  { value: 'reply' as const, label: '回复我的', shortLabel: '回复', icon: MessageCircleReply, badge: counts.value.reply },
  { value: 'at' as const, label: '@ 提到我', shortLabel: '@我', icon: AtSign, badge: counts.value.at },
  { value: 'message' as const, label: '站内私信', shortLabel: '私信', icon: Mail, badge: counts.value.message },
])

const hasUnreadInTab = computed(() => items.value.some((i) => !i.read))

function itemTarget(item: NotificationItem): string | undefined {
  if (item.type === 'message') return undefined
  if (item.postId) {
    const q = item.page && item.page > 1 ? `?page=${item.page}` : ''
    const h = item.floor ? `#floor-${item.floor}` : ''
    return `/post/${item.postId}${q}${h}`
  }
  if (item.actorUid) return `/user/${item.actorUid}`
  return undefined
}

function openChat(item: NotificationItem) {
  if (!item.actorUid) return
  chatPeerUid.value = item.actorUid
  chatPeerName.value = item.actor || `UID ${item.actorUid}`
  chatPeerAvatar.value = item.actorAvatar || ''
  chatOpen.value = true
}

function onChatViewed(peerUid: number) {
  items.value = items.value.map((it) => (it.type === 'message' && it.actorUid === peerUid ? { ...it, read: true } : it))
  notificationsCache.invalidate('message')
  void accountApi.unreadCount().then((c) => {
    counts.value = c
    ns.unreadCount = c.unreadTotal
  })
}

function onChatSent() {
  notificationsCache.invalidate('message')
  if (kind.value === 'message') void load(true)
}

function actionLabel(item: NotificationItem): string {
  if (item.type === 'reply') return '回复了你的主题'
  if (item.type === 'at') return '在帖子中 @ 了你'
  return '站内私信'
}

async function load(force = false) {
  if (!ns.account.bound) {
    items.value = []
    return
  }
  const cacheKey = kind.value
  const cached = notificationsCache.get(cacheKey)
  if (cached && !force) {
    items.value = cached.data.items
    if (cached.data.counts) counts.value = cached.data.counts
    ns.unreadCount = cached.data.unreadTotal
    error.value = ''
    loading.value = false
    if (cached.fresh) return
  }

  loading.value = !cached
  error.value = ''
  try {
    const res = await accountApi.notifications(cacheKey)
    notificationsCache.set(cacheKey, res)
    if (kind.value !== cacheKey) return
    items.value = res.items
    if (res.counts) {
      counts.value = res.counts
    }
    ns.unreadCount = res.unreadTotal
  } catch (err) {
    if (!cached) {
      error.value = err instanceof ApiRequestError ? err.message : '加载通知失败'
    }
  } finally {
    loading.value = false
  }
}

async function markOne(item: NotificationItem) {
  if (item.read || !item.rawId) return
  try {
    const updated = await accountApi.markNotificationsRead({ kind: kind.value, ids: [item.rawId] })
    item.read = true
    counts.value = updated
    ns.unreadCount = updated.unreadTotal
    notificationsCache.invalidate(kind.value)
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '标记已读失败'
    toast.push('操作失败', { description: msg, variant: 'error' })
  }
}

async function markAll() {
  marking.value = true
  try {
    const updated = await accountApi.markNotificationsRead({ kind: kind.value, all: true })
    items.value = items.value.map((i) => ({ ...i, read: true }))
    counts.value = updated
    ns.unreadCount = updated.unreadTotal
    notificationsCache.invalidate(kind.value)
    toast.push('已全部标为已读', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '操作失败'
    toast.push('标记已读失败', { description: msg, variant: 'error' })
  } finally {
    marking.value = false
  }
}

watch([kind, () => ns.account.bound], () => void load(), { immediate: true })
onActivated(() => void load())
onDeactivated(() => {
  chatOpen.value = false
})
usePullRefreshHandler(() => load(true))
</script>

<template>
  <div class="w-full space-y-3">
    <PageHeader title="消息通知" :icon="Bell" tone="emerald">
      <template #actions>
        <SegmentedTabs v-model="kind" :items="tabItems" aria-label="通知分类" />

        <Button
          v-if="ns.account.bound && hasUnreadInTab"
          size="sm"
          variant="secondary"
          :disabled="marking"
          title="全部标为已读"
          @click="markAll"
        >
          <CheckCheck class="h-3.5 w-3.5" />
          <span class="hidden sm:inline">全部已读</span>
        </Button>
      </template>
    </PageHeader>

    <div v-if="!ns.account.bound" class="glass-card rounded-2xl p-8 text-center space-y-3">
      <p class="text-sm font-medium">绑定 NodeSeek Cookie 后即可查看站内回复与私信</p>
      <Button size="sm" @click="ns.cookieModalOpen = true">
        <KeyRound class="h-4 w-4" />
        立即导入会话
      </Button>
    </div>

    <div v-else-if="loading" class="glass-card rounded-2xl p-8 text-center text-xs text-muted-foreground">
      正在同步站内通知...
    </div>

    <div v-else-if="error" class="glass-card rounded-2xl p-8 text-center space-y-3">
      <p class="text-sm text-destructive">{{ error }}</p>
      <Button size="sm" variant="secondary" @click="load(true)">重试</Button>
    </div>

    <div v-else-if="items.length === 0" class="glass-card rounded-2xl p-8 text-center text-xs text-muted-foreground">
      当前分类暂无通知消息。
    </div>

    <div v-else class="glass-card rounded-2xl divide-y divide-border/55 overflow-hidden">
      <div
        v-for="item in items"
        :key="item.id"
        class="flex items-start gap-3 px-4 py-3 transition-colors hover:bg-accent/35"
      >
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
          :is="item.type === 'message' ? 'button' : itemTarget(item) ? 'RouterLink' : 'div'"
          :type="item.type === 'message' ? 'button' : undefined"
          :to="itemTarget(item)"
          class="min-w-0 flex-1 space-y-1 text-left"
          :class="item.type === 'message' && item.actorUid ? 'cursor-pointer' : ''"
          @click="item.type === 'message' ? openChat(item) : !item.read ? markOne(item) : undefined"
        >
          <div class="flex flex-wrap items-center gap-1.5 text-xs">
            <span class="font-semibold text-foreground">{{ item.actor || '系统通知' }}</span>
            <span class="text-muted-foreground">{{ actionLabel(item) }}</span>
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
          @click="openChat(item)"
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
          @click="markOne(item)"
        >
          <Check class="h-3.5 w-3.5" />
        </Button>
      </div>
    </div>

    <MessageChatDialog
      v-model:open="chatOpen"
      :peer-uid="chatPeerUid"
      :peer-name="chatPeerName"
      :peer-avatar="chatPeerAvatar"
      @viewed="onChatViewed"
      @sent="onChatSent"
    />
  </div>
</template>
