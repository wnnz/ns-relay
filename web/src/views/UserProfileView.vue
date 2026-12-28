<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Ban, ExternalLink, Mail, ShieldCheck } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import StateCard from '@/components/ui/StateCard.vue'
import UserProfileHeaderCard from '@/components/user/UserProfileHeaderCard.vue'
import UserActivityPanel, { type UserActivityTab } from '@/components/user/UserActivityPanel.vue'
import MessageChatDialog from '@/components/notifications/MessageChatDialog.vue'
import { useUserProfile } from '@/composables/useUserProfile'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

const route = useRoute()
const router = useRouter()
const prefs = usePreferencesStore()

const uid = computed(() => Number(route.params.uid || 0))
const memberQuery = computed(() => (typeof route.query.t === 'string' ? route.query.t.trim() : ''))
const activeTab = ref<UserActivityTab>('posts')
const activityRef = ref<InstanceType<typeof UserActivityPanel> | null>(null)
const chatOpen = ref(false)

const {
  loading,
  muting,
  error,
  profile,
  resolvedUid,
  canMessage,
  canMute,
  existingMuteRule,
  formattedJoinedAt,
  load,
  toggleMuteAuthor,
} = useUserProfile(uid, memberQuery)

watch(
  [() => profile.value?.username, () => prefs.skin],
  ([name, skin]) => {
    if (name) document.title = `${name} · ${getSkinMeta(skin).tabSuffix}`
  },
)

watch([uid, memberQuery], () => void load(), { immediate: true })
usePullRefreshHandler(async () => {
  await load(true)
  activityRef.value?.reload()
})
</script>

<template>
  <div class="w-full space-y-3">
    <PageHeader
      back-button
      sticky
      :center-title="profile?.username || (memberQuery ? `@${memberQuery}` : '')"
      @back="router.back()"
    >
      <template #actions>
        <Button
          v-if="canMute && profile"
          size="sm"
          :variant="existingMuteRule ? 'default' : 'secondary'"
          :disabled="muting"
          :title="existingMuteRule ? '取消屏蔽该作者' : '在列表中屏蔽该作者的帖子'"
          @click="toggleMuteAuthor"
        >
          <ShieldCheck v-if="existingMuteRule" class="h-3.5 w-3.5" />
          <Ban v-else class="h-3.5 w-3.5" />
          <span class="hidden sm:inline">{{ existingMuteRule ? '已屏蔽' : '屏蔽作者' }}</span>
        </Button>
        <Button v-if="canMessage && profile" size="sm" variant="secondary" @click="chatOpen = true">
          <Mail class="h-3.5 w-3.5" />
          <span>发私信</span>
        </Button>
        <Badge v-if="resolvedUid > 0" variant="outline" class="font-mono">UID {{ resolvedUid }}</Badge>
      </template>
    </PageHeader>

    <StateCard
      v-if="loading"
      variant="loading"
      :title="memberQuery && !uid ? `正在定位用户 @${memberQuery}...` : '正在获取用户资料...'"
    />

    <StateCard v-else-if="error" variant="error" :title="error">
      <template #actions>
        <Button size="sm" variant="secondary" @click="load()">重试</Button>
        <a
          v-if="memberQuery"
          :href="`https://www.nodeseek.com/member?t=${encodeURIComponent(memberQuery)}`"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex h-8 items-center gap-1.5 rounded-lg bg-primary px-3 text-xs font-medium text-primary-foreground"
        >
          <ExternalLink class="h-3.5 w-3.5" />
          在原站查看 @{{ memberQuery }}
        </a>
      </template>
    </StateCard>

    <template v-else-if="profile">
      <UserProfileHeaderCard
        v-model:active-tab="activeTab"
        :profile="profile"
        :formatted-joined-at="formattedJoinedAt"
      />

      <UserActivityPanel
        ref="activityRef"
        v-model:tab="activeTab"
        :uid="resolvedUid"
        :post-count="profile.postCount"
        :comment-count="profile.commentCount"
      />
    </template>

    <MessageChatDialog
      v-model:open="chatOpen"
      :peer-uid="resolvedUid"
      :peer-name="profile?.username"
      :peer-avatar="profile?.avatar"
    />
  </div>
</template>
