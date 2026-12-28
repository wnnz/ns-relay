<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { Activity, CalendarCheck2, KeyRound, ShieldCheck, Unlink, User } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'
import Button from '@/components/ui/Button.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

const router = useRouter()
const ns = useNsAccountStore()
const toast = useToastStore()
const probing = ref(false)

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
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-3">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-3">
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
</template>
