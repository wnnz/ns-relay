<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Award, Coins, MessageSquare, FileText } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { accountApi } from '@/api/account'
import { usePreferencesStore } from '@/stores/preferences'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { getSkinMeta } from '@/lib/skins'
import type { UserProfile } from '@/types/account'
import { ApiRequestError } from '@/types/api'

const route = useRoute()
const router = useRouter()
const prefs = usePreferencesStore()
const uid = computed(() => Number(route.params.uid))
const loading = ref(false)
const error = ref('')
const profile = ref<UserProfile | null>(null)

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
usePullRefreshHandler(() => load())
</script>

<template>
  <div class="w-full space-y-3">
    <PageHeader back-button :center-title="profile?.username" @back="router.back()">
      <template #actions>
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

    <section v-else-if="profile" class="glass-card rounded-2xl p-5 sm:p-6 space-y-5">
      <div class="flex items-center gap-4">
        <img
          v-if="profile.avatar"
          :src="profile.avatar"
          :alt="profile.username"
          class="h-16 w-16 rounded-2xl object-cover ring-2 ring-border"
          referrerpolicy="no-referrer"
        />
        <div class="space-y-1 min-w-0">
          <div class="flex flex-wrap items-center gap-2">
            <h1 class="text-lg font-semibold truncate">{{ profile.username }}</h1>
            <Badge variant="default">Lv.{{ profile.rank }}</Badge>
          </div>
          <p v-if="profile.bio" class="text-xs text-muted-foreground">{{ profile.bio }}</p>
          <p v-if="profile.joinedAt" class="text-[11px] text-muted-foreground">
            加入时间：{{ profile.joinedAt }}
          </p>
        </div>
      </div>

      <div class="grid grid-cols-2 sm:grid-cols-4 gap-2.5">
        <div class="glass-panel rounded-2xl p-3 text-center">
          <Award class="h-4 w-4 mx-auto text-sky-500 mb-1" />
          <p class="font-mono text-base font-semibold">{{ profile.rank }}</p>
          <p class="text-[11px] text-muted-foreground">等级</p>
        </div>
        <div class="glass-panel rounded-2xl p-3 text-center">
          <Coins class="h-4 w-4 mx-auto text-amber-500 mb-1" />
          <p class="font-mono text-base font-semibold">{{ profile.coin }}</p>
          <p class="text-[11px] text-muted-foreground">鸡腿</p>
        </div>
        <div class="glass-panel rounded-2xl p-3 text-center">
          <FileText class="h-4 w-4 mx-auto text-indigo-500 mb-1" />
          <p class="font-mono text-base font-semibold">{{ profile.postCount }}</p>
          <p class="text-[11px] text-muted-foreground">主题</p>
        </div>
        <div class="glass-panel rounded-2xl p-3 text-center">
          <MessageSquare class="h-4 w-4 mx-auto text-emerald-500 mb-1" />
          <p class="font-mono text-base font-semibold">{{ profile.commentCount }}</p>
          <p class="text-[11px] text-muted-foreground">回复</p>
        </div>
      </div>
    </section>
  </div>
</template>
