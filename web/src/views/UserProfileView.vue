<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Award, Ban, Coins, ExternalLink, FileText, Mail, MessageSquare, ShieldCheck } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import MarkdownBody from '@/components/post/MarkdownBody.vue'
import UserActivityPanel, { type UserActivityTab } from '@/components/user/UserActivityPanel.vue'
import MessageChatDialog from '@/components/notifications/MessageChatDialog.vue'
import { accountApi } from '@/api/account'
import { extrasApi } from '@/api/extras'
import { userProfileCache } from '@/lib/viewCache'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { useToastStore } from '@/stores/toast'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { getSkinMeta } from '@/lib/skins'
import type { UserProfile } from '@/types/account'
import { ApiRequestError } from '@/types/api'

const route = useRoute()
const router = useRouter()
const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const toast = useToastStore()

const uid = computed(() => Number(route.params.uid || 0))
const memberQuery = computed(() => (typeof route.query.t === 'string' ? route.query.t.trim() : ''))
const loading = ref(false)
const muting = ref(false)
const error = ref('')
const profile = ref<UserProfile | null>(null)
const activeTab = ref<UserActivityTab>('posts')
const activityRef = ref<InstanceType<typeof UserActivityPanel> | null>(null)
const chatOpen = ref(false)

const resolvedUid = computed(() => profile.value?.uid || uid.value)
const canMessage = computed(
  () => ns.account.bound && resolvedUid.value > 0 && ns.account.uid !== resolvedUid.value,
)
const canMute = computed(
  () =>
    Boolean(profile.value?.username) &&
    resolvedUid.value !== ns.account.uid &&
    (!ns.account.username || ns.account.username !== profile.value?.username),
)
const existingMuteRule = computed(() => {
  const name = profile.value?.username?.toLowerCase()
  if (!name) return undefined
  return ns.muteRules.find((r) => r.kind === 'author' && r.pattern.toLowerCase() === name)
})

const formattedJoinedAt = computed(() => {
  const raw = profile.value?.joinedAt
  if (!raw) return ''
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
})

async function load(force = false) {
  if (!uid.value && memberQuery.value) {
    loading.value = true
    error.value = ''
    try {
      const res = await accountApi.resolveUserByName(memberQuery.value)
      await router.replace(`/user/${res.uid}`)
      return
    } catch (err) {
      error.value = err instanceof ApiRequestError ? err.message : `未能解析 @${memberQuery.value}`
      loading.value = false
      return
    }
  }
  if (!uid.value) return
  const cacheKey = String(uid.value)
  const cached = userProfileCache.get(cacheKey)
  if (cached && !force) {
    profile.value = cached.data
    error.value = ''
    loading.value = false
    if (cached.fresh) return
  } else {
    loading.value = !cached
  }
  error.value = ''
  try {
    const fresh = await accountApi.userProfile(uid.value)
    profile.value = fresh
    userProfileCache.set(cacheKey, fresh)
  } catch (err) {
    if (!cached) {
      error.value = err instanceof ApiRequestError ? err.message : '无法加载用户主页'
    }
  } finally {
    loading.value = false
  }
}

async function toggleMuteAuthor() {
  if (!profile.value?.username || muting.value) return
  muting.value = true
  try {
    if (existingMuteRule.value) {
      const id = existingMuteRule.value.id
      await extrasApi.deleteMuteRule(id)
      ns.muteRules = ns.muteRules.filter((r) => r.id !== id)
      toast.push(`已取消屏蔽 @${profile.value.username}`, { variant: 'success' })
    } else {
      const created = await extrasApi.createMuteRule('author', profile.value.username)
      ns.muteRules = [created, ...ns.muteRules]
      toast.push(`已屏蔽作者 @${profile.value.username}`, {
        description: '广场与搜索列表将自动隐藏该作者发布的帖子',
        variant: 'success',
      })
    }
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '操作失败'
    toast.push('更新作者屏蔽失败', { description: msg, variant: 'error' })
  } finally {
    muting.value = false
  }
}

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
    <PageHeader back-button sticky :center-title="profile?.username || (memberQuery ? `@${memberQuery}` : '')" @back="router.back()">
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

    <div v-if="loading" class="glass-card rounded-2xl p-8 text-center text-xs text-muted-foreground">
      {{ memberQuery && !uid ? `正在定位用户 @${memberQuery}...` : '正在获取用户资料...' }}
    </div>

    <div v-else-if="error" class="glass-card rounded-2xl p-8 text-center space-y-3">
      <p class="text-sm text-destructive">{{ error }}</p>
      <div class="flex flex-wrap justify-center gap-2">
        <Button size="sm" variant="secondary" @click="load">重试</Button>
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
      </div>
    </div>

    <template v-else-if="profile">
      <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-4">
        <div class="flex items-center gap-3.5">
          <AvatarImg
            :src="profile.avatar"
            :name="profile.username"
            class="h-14 w-14 rounded-xl text-lg ring-2 ring-border"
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
