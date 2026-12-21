<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import {
  Activity,
  CalendarCheck2,
  KeyRound,
  LogOut,
  Settings,
  ShieldCheck,
  Unlink,
  User,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import AutoCheckinCard from '@/components/account/AutoCheckinCard.vue'
import PushConfigCard from '@/components/account/PushConfigCard.vue'
import WatchRulesCard from '@/components/account/WatchRulesCard.vue'
import MuteRulesCard from '@/components/account/MuteRulesCard.vue'
import NodeImageConfigCard from '@/components/account/NodeImageConfigCard.vue'
import AppearanceCard from '@/components/account/AppearanceCard.vue'
import UpdateCard from '@/components/account/UpdateCard.vue'
import PasswordUpdateCard from '@/components/account/PasswordUpdateCard.vue'
import { useAuthStore } from '@/stores/auth'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

const router = useRouter()
const auth = useAuthStore()
const ns = useNsAccountStore()
const toast = useToastStore()

type SettingsTab = 'account' | 'monitor' | 'filter' | 'appearance' | 'security' | 'update'
const activeTab = ref<SettingsTab>('account')
const probing = ref(false)

const tabs: Array<{ value: SettingsTab; label: string }> = [
  { value: 'account', label: '账号与签到' },
  { value: 'monitor', label: '推送与蹲鸡' },
  { value: 'filter', label: '净化与图床' },
  { value: 'appearance', label: '外观设置' },
  { value: 'security', label: '门禁安全' },
  { value: 'update', label: '版本更新' },
]

async function handleCheckin() {
  try {
    const res = await ns.checkin(true)
    toast.push(res.success ? '签到完成' : '签到提示', {
      description: res.message,
      variant: res.success ? 'success' : 'default',
    })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '签到失败'
    toast.push('签到失败', { description: msg, variant: 'error' })
  }
}

async function handleHealthCheck() {
  probing.value = true
  try {
    const info = await ns.runHealthCheck()
    toast.push(info.verified ? '会话巡检正常' : '会话状态提醒', {
      description: info.statusNote || (info.username ? `当前账号：${info.username}` : ''),
      variant: info.verified ? 'success' : 'error',
    })
  } finally {
    probing.value = false
  }
}

async function handleUnbind() {
  await ns.unbindCookie()
  toast.push('已解除 NodeSeek 会话绑定')
}

async function handleLogout() {
  await auth.logout()
  void router.replace('/login')
}
</script>

<template>
  <div class="w-full space-y-3">
    <PageHeader title="偏好与凭证中心" :icon="Settings" tone="violet">
      <template #title-extra>
        <Badge variant="outline" class="hidden min-[380px]:inline-flex shrink-0 font-mono text-[10px]">
          {{ auth.username }}
        </Badge>
      </template>

      <template #actions>
        <Button size="sm" variant="ghost" class="text-destructive" @click="handleLogout">
          <LogOut class="h-3.5 w-3.5" />
          退出
        </Button>
      </template>
    </PageHeader>

    <SegmentedTabs v-model="activeTab" :items="tabs" aria-label="设置分组" />

    <template v-if="activeTab === 'account'">
      <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-3">
        <div class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex items-center gap-2.5">
            <GlassIconBadge :icon="ShieldCheck" tone="blue" size="sm" />
            <h2 class="text-sm font-semibold">NodeSeek 会话凭证</h2>
          </div>
          <Badge :variant="ns.account.bound ? 'success' : 'warning'">
            {{ ns.account.bound ? (ns.account.verified ? '已验证' : '已导入') : '未绑定' }}
          </Badge>
        </div>

        <p v-if="ns.account.statusNote" class="text-xs text-muted-foreground leading-relaxed">
          {{ ns.account.statusNote }}
        </p>
        <p v-else class="text-xs text-muted-foreground leading-relaxed">
          支持导入浏览器 Cookie 或 Copy as cURL，后端每日自动巡检登录态，失效时可通过推送通道提醒更新。
        </p>

        <div class="flex flex-wrap items-center gap-2">
          <Button size="sm" @click="ns.cookieModalOpen = true">
            <KeyRound class="h-3.5 w-3.5" />
            {{ ns.account.bound ? '更新 Cookie / cURL' : '导入 Cookie / cURL' }}
          </Button>
          <Button v-if="ns.account.bound" size="sm" variant="secondary" :disabled="probing" @click="handleHealthCheck">
            <Activity class="h-3.5 w-3.5" />
            {{ probing ? '巡检中...' : '检测会话' }}
          </Button>
          <Button v-if="ns.account.bound" size="sm" variant="secondary" @click="handleCheckin">
            <CalendarCheck2 class="h-3.5 w-3.5" />
            立即签到
          </Button>
          <Button
            v-if="ns.account.uid"
            size="sm"
            variant="secondary"
            @click="router.push(`/user/${ns.account.uid}`)"
          >
            <User class="h-3.5 w-3.5" />
            我的主题与评论
          </Button>
          <Button v-if="ns.account.bound" size="sm" variant="ghost" class="text-destructive" @click="handleUnbind">
            <Unlink class="h-3.5 w-3.5" />
            解绑
          </Button>
        </div>
      </section>

      <AutoCheckinCard />
    </template>

    <template v-else-if="activeTab === 'monitor'">
      <PushConfigCard />
      <WatchRulesCard />
    </template>

    <template v-else-if="activeTab === 'filter'">
      <MuteRulesCard />
      <NodeImageConfigCard />
    </template>

    <template v-else-if="activeTab === 'appearance'">
      <AppearanceCard />
    </template>

    <template v-else-if="activeTab === 'security'">
      <PasswordUpdateCard />
    </template>

    <template v-else>
      <UpdateCard />
    </template>
  </div>
</template>
