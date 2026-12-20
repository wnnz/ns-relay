<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Award, Coins, Mail, MessageSquare, FileText } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import MarkdownBody from '@/components/post/MarkdownBody.vue'
import UserActivityPanel, { type UserActivityTab } from '@/components/user/UserActivityPanel.vue'
import MessageChatDialog from '@/components/notifications/MessageChatDialog.vue'
import { accountApi } from '@/api/account'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { getSkinMeta } from '@/lib/skins'
import type { UserProfile } from '@/types/account'
import { ApiRequestError } from '@/types/api'

const route = useRoute()
const router = useRouter()
const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const uid = computed(() => Number(route.params.uid))
const loading = ref(false)
const error = ref('')
const profile = ref<UserProfile | null>(null)
const activeTab = ref<UserActivityTab>('posts')
const activityRef = ref<InstanceType<typeof UserActivityPanel> | null>(null)
const chatOpen = ref(false)

const canMessage = computed(() => ns.account.bound && uid.value > 0 && ns.account.uid !== uid.value)

const formattedJoinedAt = computed(() => {
  const raw = profile.value?.joinedAt
  if (!raw) return ''
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
})

async function load() {
  if (!uid.value) return
  loading.value = true
  error.value = ''
  try {
    profile.value = await accountApi.userProfile(uid.value)
  } catch (err) {
    error.value = err instanceof ApiRequestError ? err.message : '无法加载用户主页'
  } finally {
    loading.value = false
  }
}

watch(
  [() => profile.value?.username, () => prefs.skin],
  ([name, skin]) => {
    if (name) document.title = `${name} · ${getSkinMeta(skin).tabSuffix}`
  },
)

watch(uid, () => void load(), { immediate: true })
usePullRefreshHandler(async () => {
  await load()
  activityRef.value?.reload()
})
</script>

<template>
  <div class="w-full space-y-3">
    <PageHeader back-button sticky :center-title="profile?.username" @back="router.back()">
      <template #actions>
        <Button v-if="canMessage && profile" size="sm" variant="secondary" @click="chatOpen = true">
          <Mail class="h-3.5 w-3.5" />
          发私信
        </Button>
        <Badge variant="outline" class="font-mono">UID {{ uid }}</Badge>
      </template>
    </PageHeader>

    <div v-if="loading" class="glass-card rounded-2xl p-8 text-center text-xs text-muted-foreground">
      正在获取用户资料...
    </div>

    <div v-else-if="error" class="glass-card rounded-2xl p-8 text-center space-y-3">
      <p class="text-sm text-destructive">{{ error }}</p>
      <Button size="sm" variant="secondary" @click="load">重试</Button>
    </div>

    <template v-else-if="profile">
      <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-4">
        <div class="flex items-center gap-3.5">
          <img
            v-if="profile.avatar"
            :src="profile.avatar"
            :alt="profile.username"
            class="h-14 w-14 rounded-xl object-cover ring-2 ring-border"
            referrerpolicy="no-referrer"
          />
          <div class="space-y-1 min-w-0">
            <div class="flex flex-wrap items-center gap-2">
              <h1 class="text-base sm:text-lg font-semibold truncate">{{ profile.username }}</h1>
              <Badge variant="default">Lv.{{ profile.rank }}</Badge>
            </div>
            <p v-if="profile.bio" class="text-xs text-muted-foreground">{{ profile.bio }}</p>
            <p v-if="formattedJoinedAt" class="text-[11px] font-mono text-muted-foreground">
              加入时间：{{ formattedJoinedAt }}
            </p>
          </div>
        </div>

        <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
          <div class="glass-panel rounded-xl p-3 text-center">
            <Award class="h-4 w-4 mx-auto text-sky-500 mb-1" />
            <p class="font-mono text-base font-semibold">{{ profile.rank }}</p>
            <p class="text-[11px] text-muted-foreground">等级</p>
          </div>
          <div class="glass-panel rounded-xl p-3 text-center">
            <Coins class="h-4 w-4 mx-auto text-amber-500 mb-1" />
            <p class="font-mono text-base font-semibold">{{ profile.coin }}</p>
            <p class="text-[11px] text-muted-foreground">鸡腿</p>
          </div>
          <button
            type="button"
            class="glass-panel rounded-xl p-3 text-center transition-colors cursor-pointer"
            :class="activeTab === 'posts' ? 'ring-1 ring-primary/55 bg-primary/8' : 'hover:bg-accent/45'"
            @click="activeTab = 'posts'"
          >
            <FileText class="h-4 w-4 mx-auto text-indigo-500 mb-1" />
            <p class="font-mono text-base font-semibold">{{ profile.postCount }}</p>
            <p class="text-[11px] text-muted-foreground">主题</p>
          </button>
          <button
            type="button"
            class="glass-panel rounded-xl p-3 text-center transition-colors cursor-pointer"
            :class="activeTab === 'comments' ? 'ring-1 ring-primary/55 bg-primary/8' : 'hover:bg-accent/45'"
            @click="activeTab = 'comments'"
          >
            <MessageSquare class="h-4 w-4 mx-auto text-emerald-500 mb-1" />
            <p class="font-mono text-base font-semibold">{{ profile.commentCount }}</p>
            <p class="text-[11px] text-muted-foreground">回复</p>
          </button>
        </div>

        <div
          v-if="profile.readme"
          class="glass-panel rounded-xl p-3.5 max-h-56 overflow-y-auto"
        >
          <MarkdownBody :markdown="profile.readme" />
        </div>
      </section>

      <UserActivityPanel
        ref="activityRef"
        v-model:tab="activeTab"
        :uid="uid"
        :post-count="profile.postCount"
        :comment-count="profile.commentCount"
      />
    </template>

    <MessageChatDialog
      v-model:open="chatOpen"
      :peer-uid="uid"
      :peer-name="profile?.username"
      :peer-avatar="profile?.avatar"
    />
  </div>
</template>
