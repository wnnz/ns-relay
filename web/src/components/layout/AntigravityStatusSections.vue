<script setup lang="ts">
import { computed, ref } from 'vue'
import { ChevronRight, Sparkles } from 'lucide-vue-next'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

const ns = useNsAccountStore()
const toast = useToastStore()
const checkingIn = ref(false)

const autoTime = computed(() => {
  const c = ns.autoCheckin.config
  if (!c.enabled) return ''
  return `${String(c.hour).padStart(2, '0')}:${String(c.minute).padStart(2, '0')}`
})

async function doCheckin(random: boolean) {
  if (checkingIn.value) return
  checkingIn.value = true
  try {
    const res = await ns.checkin(random)
    toast.push(res.success ? '每日签到完成' : '签到提示', {
      description: res.message,
      variant: res.success ? 'success' : 'default',
    })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '签到请求失败'
    toast.push('签到失败', { description: msg, variant: 'error' })
  } finally {
    checkingIn.value = false
  }
}
</script>

<template>
  <!-- 任务进度 (实时会话与快捷签到) -->
  <section class="px-3 py-2.5 space-y-2">
    <div class="flex items-center gap-1.5 px-1 text-[11.5px] text-muted-foreground">
      <span>任务进度</span>
      <span class="inline-flex h-4 min-w-4 items-center justify-center rounded-md bg-primary/15 px-1 font-mono text-[10px] font-semibold text-primary">
        {{ ns.account.rank ?? 0 }}
      </span>
    </div>

    <component
      :is="ns.account.uid ? 'RouterLink' : 'div'"
      :to="ns.account.uid ? `/user/${ns.account.uid}` : undefined"
      class="flex items-center gap-2.5 px-1 py-0.5 text-[12.5px] hover:text-primary transition-colors"
    >
      <Sparkles
        class="h-4 w-4 shrink-0"
        :class="ns.account.verified ? 'text-foreground' : 'text-muted-foreground'"
      />
      <span class="truncate text-foreground">
        <span class="text-muted-foreground">{{ ns.account.verified ? '已连接：' : '状态：' }}</span>
        <strong class="font-medium">{{ ns.account.username || (ns.account.bound ? 'session' : 'offline') }}</strong>
      </span>
    </component>

    <div class="flex items-center justify-between gap-2 px-1 text-[11px] text-muted-foreground">
      <div v-if="ns.account.bound" class="flex items-center gap-2">
        <button
          type="button"
          class="inline-flex items-center gap-0.5 hover:text-foreground transition-colors cursor-pointer disabled:opacity-50"
          :disabled="checkingIn"
          title="执行随机签到"
          @click="doCheckin(true)"
        >
          <span>随机签到</span>
          <ChevronRight class="h-3 w-3 opacity-70" />
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-0.5 hover:text-foreground transition-colors cursor-pointer disabled:opacity-50"
          :disabled="checkingIn"
          title="执行固定签到"
          @click="doCheckin(false)"
        >
          <span>固定</span>
          <ChevronRight class="h-3 w-3 opacity-70" />
        </button>
      </div>
      <button
        v-else
        type="button"
        class="inline-flex items-center gap-0.5 text-primary hover:underline cursor-pointer"
        @click="ns.cookieModalOpen = true"
      >
        <span>导入会话</span>
        <ChevronRight class="h-3 w-3" />
      </button>

      <span class="font-mono text-[10.5px] shrink-0">
        {{ autoTime ? `定时 ${autoTime}` : '就绪' }}
      </span>
    </div>
  </section>

  <!-- 当前额度 (实时账号/服务指标 + Antigravity 蓝底进度胶囊) -->
  <section class="px-3 py-2.5 space-y-2">
    <div class="flex items-center gap-1.5 px-1 text-[11.5px] text-muted-foreground">
      <span>当前额度</span>
      <span class="inline-flex h-4 min-w-4 items-center justify-center rounded-md bg-muted px-1 font-mono text-[10px]">
        2
      </span>
    </div>

    <div class="space-y-1.5 px-1">
      <div class="flex items-center justify-between gap-2">
        <span class="font-semibold text-foreground">Account</span>
        <div class="flex items-center gap-1.5 font-mono text-[11px]">
          <span class="inline-flex items-center gap-1.5 rounded-md bg-muted/75 border-b-2 border-primary px-1.5 py-0.5">
            <span class="text-[10px] text-muted-foreground">Lv</span>
            <span class="font-medium text-foreground">{{ ns.account.rank ?? 0 }}</span>
          </span>
          <span class="inline-flex items-center gap-1.5 rounded-md bg-muted/75 border-b-2 border-primary px-1.5 py-0.5">
            <span class="text-[10px] text-muted-foreground">Pts</span>
            <span class="font-medium text-foreground">{{ ns.account.coin ?? 0 }}</span>
          </span>
        </div>
      </div>

      <div class="flex items-center justify-between gap-2">
        <span class="font-semibold text-foreground">Relay</span>
        <div class="flex items-center gap-1.5 font-mono text-[11px]">
          <span
            class="inline-flex items-center gap-1.5 rounded-md bg-muted/75 border-b-2 px-1.5 py-0.5"
            :class="ns.nodeImage.configured ? 'border-primary' : 'border-border'"
          >
            <span class="text-[10px] text-muted-foreground">Img</span>
            <span class="font-medium text-foreground">{{ ns.nodeImage.configured ? '100%' : '0%' }}</span>
          </span>
          <span class="inline-flex items-center gap-1.5 rounded-md bg-muted/75 border-b-2 border-primary px-1.5 py-0.5">
            <span class="text-[10px] text-muted-foreground">Msg</span>
            <span class="font-medium text-foreground">{{ ns.unreadCount }}</span>
          </span>
        </div>
      </div>
    </div>
  </section>
</template>
