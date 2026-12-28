import { computed, ref } from 'vue'
import { AtSign, Mail, MessageCircleReply } from 'lucide-vue-next'
import { accountApi } from '@/api/account'
import { notificationsCache } from '@/lib/viewCache'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import type { NotificationCounts, NotificationItem } from '@/types/account'
import { ApiRequestError } from '@/types/api'

export type NotificationTabKind = 'reply' | 'at' | 'message'

export function useNotifications() {
  const ns = useNsAccountStore()
  const toast = useToastStore()

  const kind = ref<NotificationTabKind>('reply')
  const loading = ref(false)
  const marking = ref(false)
  const error = ref('')
  const items = ref<NotificationItem[]>([])
  const counts = ref<NotificationCounts>({ unreadTotal: 0, reply: 0, at: 0, message: 0 })
  const chatOpen = ref(false)
  const chatPeerUid = ref(0)
  const chatPeerName = ref('')
  const chatPeerAvatar = ref('')

  let requestSeq = 0

  const tabItems = computed(() => [
    { value: 'reply' as const, label: '回复我的', shortLabel: '回复', icon: MessageCircleReply, badge: counts.value.reply },
    { value: 'at' as const, label: '@ 提到我', shortLabel: '@我', icon: AtSign, badge: counts.value.at },
    { value: 'message' as const, label: '站内私信', shortLabel: '私信', icon: Mail, badge: counts.value.message },
  ])

  const hasUnreadInTab = computed(() => items.value.some((i) => !i.read))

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
    void accountApi
      .unreadCount()
      .then((c) => {
        counts.value = c
        ns.unreadCount = c.unreadTotal
      })
      .catch(() => {})
  }

  function onChatSent() {
    notificationsCache.invalidate('message')
    if (kind.value === 'message') void load(true)
  }

  async function load(force = false) {
    const seq = ++requestSeq
    if (!ns.account.bound) {
      items.value = []
      loading.value = false
      error.value = ''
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
      if (seq !== requestSeq || kind.value !== cacheKey) return
      items.value = res.items
      if (res.counts) counts.value = res.counts
      ns.unreadCount = res.unreadTotal
    } catch (err) {
      if (seq !== requestSeq) return
      if (!cached) {
        error.value = err instanceof ApiRequestError ? err.message : '加载通知失败'
      }
    } finally {
      if (seq === requestSeq) loading.value = false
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

  return {
    ns,
    kind,
    loading,
    marking,
    error,
    items,
    counts,
    tabItems,
    hasUnreadInTab,
    chatOpen,
    chatPeerUid,
    chatPeerName,
    chatPeerAvatar,
    openChat,
    onChatViewed,
    onChatSent,
    load,
    markOne,
    markAll,
  }
}
