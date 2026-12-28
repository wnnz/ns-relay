<script setup lang="ts">
import { onActivated, onDeactivated, watch } from 'vue'
import { Bell, CheckCheck, KeyRound } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import StateCard from '@/components/ui/StateCard.vue'
import NotificationListCard from '@/components/notifications/NotificationListCard.vue'
import MessageChatDialog from '@/components/notifications/MessageChatDialog.vue'
import { useNotifications } from '@/composables/useNotifications'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'

defineOptions({ name: 'NotificationsView' })

const {
  ns,
  kind,
  loading,
  marking,
  error,
  items,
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
} = useNotifications()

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

    <StateCard v-if="!ns.account.bound" title="绑定 NodeSeek Cookie 后即可查看站内回复与私信">
      <template #actions>
        <Button size="sm" @click="ns.cookieModalOpen = true">
          <KeyRound class="h-4 w-4" />
          立即导入会话
        </Button>
      </template>
    </StateCard>

    <StateCard v-else-if="loading" variant="loading" title="正在同步站内通知..." />

    <StateCard v-else-if="error" variant="error" :title="error">
      <template #actions>
        <Button size="sm" variant="secondary" @click="load(true)">重试</Button>
      </template>
    </StateCard>

    <StateCard v-else-if="items.length === 0" variant="loading" title="当前分类暂无通知消息。" />

    <NotificationListCard
      v-else
      :items="items"
      @open-chat="openChat"
      @mark-one="markOne"
    />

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
