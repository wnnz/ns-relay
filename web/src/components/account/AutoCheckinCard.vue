<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { SwitchRoot, SwitchThumb } from 'reka-ui'
import { CalendarCheck2, CheckCircle2, Clock, XCircle } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import GlassSelect from '@/components/ui/GlassSelect.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

const ns = useNsAccountStore()
const toast = useToastStore()

const enabled = ref(false)
const random = ref(true)
const hour = ref(8)
const minute = ref(15)
const saving = ref(false)
const running = ref(false)

const pad = (n: number) => String(n).padStart(2, '0')
const hourOptions = Array.from({ length: 24 }, (_, i) => ({ value: i, label: `${pad(i)} 时` }))
const minuteOptions = Array.from({ length: 60 }, (_, i) => ({ value: i, label: `${pad(i)} 分` }))

const scheduleLabel = computed(() => `${pad(hour.value)}:${pad(minute.value)}`)

function syncFromStore() {
  const c = ns.autoCheckin.config
  enabled.value = c.enabled
  random.value = c.random
  hour.value = c.hour
  minute.value = c.minute
}

watch(() => ns.autoCheckin.config, syncFromStore, { immediate: true, deep: true })

onMounted(() => {
  void ns.refreshAutoCheckin()
})

async function save() {
  saving.value = true
  try {
    await ns.saveAutoCheckin({
      enabled: enabled.value,
      random: random.value,
      hour: hour.value,
      minute: minute.value,
    })
    toast.push('每日自动签到设置已保存', {
      description: enabled.value
        ? `将于每日 ${scheduleLabel.value}（北京时间）自动执行`
        : '已暂停每日自动签到',
      variant: 'success',
    })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '保存失败'
    toast.push('保存失败', { description: msg, variant: 'error' })
  } finally {
    saving.value = false
  }
}

async function runNow() {
  running.value = true
  try {
    const res = await ns.checkin(random.value)
    toast.push(res.success ? '立即签到成功' : '签到提示', {
      description: res.message,
      variant: res.success ? 'success' : 'default',
    })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '签到请求失败'
    toast.push('签到失败', { description: msg, variant: 'error' })
  } finally {
    running.value = false
  }
}
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-3.5">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2.5">
        <GlassIconBadge :icon="Clock" tone="amber" size="sm" />
        <h2 class="text-sm font-semibold">每日自动签到</h2>
      </div>
      <div class="flex items-center gap-2.5">
        <Badge :variant="ns.autoCheckin.config.enabled ? 'success' : 'outline'">
          {{ ns.autoCheckin.config.enabled ? `已开启 · ${pad(ns.autoCheckin.config.hour)}:${pad(ns.autoCheckin.config.minute)}` : '未开启' }}
        </Badge>
        <SwitchRoot
          v-model="enabled"
          aria-label="开启每日自动签到"
          class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer items-center rounded-full border border-border transition-colors data-[state=checked]:bg-primary data-[state=unchecked]:bg-secondary"
        >
          <SwitchThumb
            class="pointer-events-none block h-4 w-4 rounded-full bg-white shadow-sm transition-transform data-[state=checked]:translate-x-5.5 data-[state=unchecked]:translate-x-1"
          />
        </SwitchRoot>
      </div>
    </div>

    <p class="text-xs text-muted-foreground leading-relaxed">
      服务端后台按北京时间（UTC+8）每日自动执行一次官方签到，重启不丢失；当日若已手动签到将自动跳过。
    </p>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3">
      <div class="space-y-1.5">
        <p class="text-xs font-medium text-muted-foreground">签到模式</p>
        <div class="grid grid-cols-2 gap-1.5">
          <Button size="sm" :variant="random ? 'default' : 'secondary'" @click="random = true">
            随机鸡腿
          </Button>
          <Button size="sm" :variant="!random ? 'default' : 'secondary'" @click="random = false">
            固定 5 鸡腿
          </Button>
        </div>
      </div>

      <div class="space-y-1.5">
        <p class="text-xs font-medium text-muted-foreground">每日执行时间（北京时间）</p>
        <div class="flex items-center gap-1.5">
          <GlassSelect
            v-model="hour"
            :options="hourOptions"
            size="sm"
            aria-label="签到小时"
            class="flex-1 font-mono"
          />
          <span class="font-mono text-xs text-muted-foreground">:</span>
          <GlassSelect
            v-model="minute"
            :options="minuteOptions"
            size="sm"
            aria-label="签到分钟"
            class="flex-1 font-mono"
          />
        </div>
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
      <span v-if="ns.autoCheckin.nextRunAt" class="text-[11px] font-mono text-muted-foreground">
        下次执行：{{ ns.autoCheckin.nextRunAt }} (UTC+8)
      </span>
      <span v-else class="text-[11px] text-muted-foreground">
        {{ ns.account.bound ? '开启并保存后即生效' : '请先在上方绑定 NodeSeek Cookie' }}
      </span>

      <div class="flex items-center gap-2">
        <Button size="sm" variant="secondary" :disabled="running || !ns.account.bound" @click="runNow">
          <CalendarCheck2 class="h-3.5 w-3.5" />
          {{ running ? '签到中...' : '立即测试' }}
        </Button>
        <Button size="sm" :disabled="saving" @click="save">
          {{ saving ? '保存中...' : '保存设置' }}
        </Button>
      </div>
    </div>

    <div v-if="ns.autoCheckin.logs.length > 0" class="pt-2 border-t border-border/60 space-y-1.5">
      <p class="text-[11px] font-medium text-muted-foreground">最近签到记录</p>
      <div class="divide-y divide-border/45 rounded-xl bg-background/40 border border-border/50 overflow-hidden">
        <div
          v-for="item in ns.autoCheckin.logs.slice(0, 6)"
          :key="item.id"
          class="flex items-center justify-between gap-2 px-3 py-1.5 text-xs"
        >
          <div class="flex items-center gap-2 min-w-0">
            <CheckCircle2 v-if="item.success" class="h-3.5 w-3.5 shrink-0 text-emerald-500" />
            <XCircle v-else class="h-3.5 w-3.5 shrink-0 text-rose-500" />
            <span class="font-mono text-[11px] text-muted-foreground shrink-0">{{ item.runDate }}</span>
            <Badge variant="outline" class="text-[10px] px-1.5 py-0">
              {{ item.triggerType === 'auto' ? '自动' : '手动' }}
            </Badge>
            <span class="truncate text-foreground/85">{{ item.message }}</span>
          </div>
          <span v-if="item.gain" class="shrink-0 font-mono text-[11px] text-emerald-600 dark:text-emerald-400">
            +{{ item.gain }}
          </span>
        </div>
      </div>
    </div>
  </section>
</template>
