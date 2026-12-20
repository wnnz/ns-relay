<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { SwitchRoot, SwitchThumb } from 'reka-ui'
import { Copy, DownloadCloud, ExternalLink, RefreshCw, Rocket } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import GlassSelect from '@/components/ui/GlassSelect.vue'
import { extrasApi } from '@/api/extras'
import { formatRelativeTime } from '@/lib/utils'
import { useToastStore } from '@/stores/toast'
import type { UpdateStatus } from '@/types/extras'
import { ApiRequestError } from '@/types/api'

const toast = useToastStore()
const status = ref<UpdateStatus | null>(null)
const enabled = ref(true)
const autoApply = ref(false)
const notifyNewRelease = ref(true)
const intervalHours = ref(6)
const checking = ref(false)
const saving = ref(false)
const applying = ref(false)

const intervalOptions = [
  { value: 1, label: '每 1 小时' },
  { value: 6, label: '每 6 小时' },
  { value: 12, label: '每 12 小时' },
  { value: 24, label: '每 24 小时' },
]

const modeLabel = computed(() => {
  const m = status.value?.mode
  if (m === 'binary') return '独立二进制（支持自更新）'
  if (m === 'webhook') return 'Webhook 远程更新'
  return '只读容器（Podman / Docker）'
})

const containerUpgradeCmd = computed(() => {
  const img = status.value?.latest?.imageRef || 'ghcr.io/wnnz/ns-relay:latest'
  return `podman pull ${img} && systemctl restart nsrelay`
})

function syncForm(st: UpdateStatus) {
  status.value = st
  enabled.value = st.config.enabled
  autoApply.value = st.config.autoApply
  notifyNewRelease.value = st.config.notifyNewRelease
  intervalHours.value = st.config.intervalHours || 6
}

async function load() {
  try {
    syncForm(await extrasApi.getUpdateStatus())
  } catch {
    // ignore initial load error
  }
}

async function checkNow() {
  checking.value = true
  try {
    const st = await extrasApi.checkUpdate()
    syncForm(st)
    if (st.updateAvailable && st.latest) {
      toast.push(`发现新版本 ${st.latest.tag}`, { variant: 'success' })
    } else if (st.latest) {
      toast.push('当前已是最新版本', { description: `最新稳定版：${st.latest.tag}` })
    } else {
      toast.push('暂未检测到 GitHub Release', { description: `仓库：${st.repo}` })
    }
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '检查更新失败'
    toast.push('检查更新失败', { description: msg, variant: 'error' })
  } finally {
    checking.value = false
  }
}

async function saveConfig() {
  saving.value = true
  try {
    const st = await extrasApi.saveUpdateConfig({
      enabled: enabled.value,
      autoApply: autoApply.value,
      notifyNewRelease: notifyNewRelease.value,
      intervalHours: intervalHours.value,
    })
    syncForm(st)
    toast.push('自动更新策略已保存', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '保存失败'
    toast.push('保存失败', { description: msg, variant: 'error' })
  } finally {
    saving.value = false
  }
}

async function applyNow() {
  applying.value = true
  try {
    const res = await extrasApi.applyUpdate()
    toast.push(res.applied ? '更新任务已执行' : '更新提示', {
      description: res.message,
      variant: res.applied ? 'success' : 'default',
    })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '执行更新失败'
    toast.push('更新失败', { description: msg, variant: 'error' })
  } finally {
    applying.value = false
  }
}

async function copyCmd() {
  try {
    await navigator.clipboard.writeText(containerUpgradeCmd.value)
    toast.push('已复制容器更新命令', { variant: 'success' })
  } catch {
    toast.push('复制失败，请手动选中复制', { variant: 'error' })
  }
}

onMounted(() => void load())
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-3.5">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2.5">
        <GlassIconBadge :icon="DownloadCloud" tone="blue" size="sm" />
        <h2 class="text-sm font-semibold">版本信息与自动更新</h2>
      </div>
      <Badge v-if="status?.updateAvailable && status.latest" variant="warning">
        发现新版本 {{ status.latest.tag }}
      </Badge>
      <Badge v-else-if="status?.latest" variant="success">已是最新</Badge>
      <Badge v-else variant="outline">{{ status?.current.version || 'dev' }}</Badge>
    </div>

    <div v-if="status" class="grid grid-cols-1 sm:grid-cols-3 gap-2">
      <div class="glass-panel rounded-xl px-3 py-2 space-y-0.5">
        <p class="text-[11px] text-muted-foreground">当前版本</p>
        <p class="font-mono text-xs font-semibold text-foreground truncate">
          {{ status.current.version }}
          <span v-if="status.current.commit && status.current.commit !== 'none'" class="text-muted-foreground font-normal">
            ({{ status.current.commit }})
          </span>
        </p>
      </div>
      <div class="glass-panel rounded-xl px-3 py-2 space-y-0.5">
        <p class="text-[11px] text-muted-foreground">GitHub 最新版</p>
        <div class="flex items-center gap-1.5">
          <span class="font-mono text-xs font-semibold text-foreground truncate">
            {{ status.latest?.tag || '尚未发布' }}
          </span>
          <a
            v-if="status.latest?.htmlUrl"
            :href="status.latest.htmlUrl"
            target="_blank"
            rel="noopener noreferrer"
            class="text-link hover:text-link-hover"
            title="查看 GitHub Release"
          >
            <ExternalLink class="h-3 w-3" />
          </a>
        </div>
      </div>
      <div class="glass-panel rounded-xl px-3 py-2 space-y-0.5">
        <p class="text-[11px] text-muted-foreground">部署模式</p>
        <p class="text-xs font-medium text-foreground truncate">{{ modeLabel }}</p>
      </div>
    </div>

    <div v-if="status?.latest?.body" class="glass-panel rounded-xl p-3 space-y-1">
      <p class="text-[11px] font-medium text-muted-foreground">
        {{ status.latest.name }} 更新说明
      </p>
      <pre class="whitespace-pre-wrap font-sans text-xs text-foreground/85 leading-relaxed max-h-32 overflow-y-auto">{{ status.latest.body }}</pre>
    </div>

    <div class="grid grid-cols-1 sm:grid-cols-2 gap-3 pt-1">
      <div class="space-y-2 text-xs">
        <label class="flex items-center justify-between gap-2">
          <span class="text-foreground/90">后台定时检查 GitHub Release</span>
          <SwitchRoot
            v-model="enabled"
            aria-label="开启后台检查更新"
            class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer items-center rounded-full border border-border transition-colors data-[state=checked]:bg-primary data-[state=unchecked]:bg-secondary"
          >
            <SwitchThumb
              class="pointer-events-none block h-4 w-4 rounded-full bg-white shadow-sm transition-transform data-[state=checked]:translate-x-5.5 data-[state=unchecked]:translate-x-1"
            />
          </SwitchRoot>
        </label>

        <label class="flex items-center justify-between gap-2">
          <span class="text-foreground/90">发现新版本时推送提醒</span>
          <SwitchRoot
            v-model="notifyNewRelease"
            aria-label="新版本推送提醒"
            class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer items-center rounded-full border border-border transition-colors data-[state=checked]:bg-primary data-[state=unchecked]:bg-secondary"
          >
            <SwitchThumb
              class="pointer-events-none block h-4 w-4 rounded-full bg-white shadow-sm transition-transform data-[state=checked]:translate-x-5.5 data-[state=unchecked]:translate-x-1"
            />
          </SwitchRoot>
        </label>
      </div>

      <div class="space-y-2 text-xs">
        <div class="flex items-center justify-between gap-2">
          <span class="text-foreground/90 shrink-0">检查频率</span>
          <GlassSelect
            v-model="intervalHours"
            :options="intervalOptions"
            size="sm"
            aria-label="检查更新频率"
            class="w-32"
          />
        </div>

        <label v-if="status?.canSelfApply" class="flex items-center justify-between gap-2">
          <span class="text-foreground/90">校验 SHA-256 后自动更新重启</span>
          <SwitchRoot
            v-model="autoApply"
            aria-label="自动下载并安装更新"
            class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer items-center rounded-full border border-border transition-colors data-[state=checked]:bg-primary data-[state=unchecked]:bg-secondary"
          >
            <SwitchThumb
              class="pointer-events-none block h-4 w-4 rounded-full bg-white shadow-sm transition-transform data-[state=checked]:translate-x-5.5 data-[state=unchecked]:translate-x-1"
            />
          </SwitchRoot>
        </label>
        <p v-else class="text-[11px] text-muted-foreground leading-relaxed">
          只读容器支持 Quadlet <code class="font-mono">AutoUpdate=registry</code> 或配置 <code class="font-mono">UPDATE_WEBHOOK_URL</code> 自动更新。
        </p>
      </div>
    </div>

    <div
      v-if="status?.updateAvailable && !status.canSelfApply"
      class="glass-panel rounded-xl px-3 py-2 flex items-center justify-between gap-2"
    >
      <code class="font-mono text-[11px] text-foreground truncate">{{ containerUpgradeCmd }}</code>
      <Button size="sm" variant="ghost" class="h-7 px-2 shrink-0" @click="copyCmd">
        <Copy class="h-3 w-3" />
        复制
      </Button>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
      <span class="text-[11px] font-mono text-muted-foreground">
        {{ status?.checkedAt ? `上次检查：${formatRelativeTime(status.checkedAt)}` : '尚未检查更新' }}
      </span>
      <div class="flex flex-wrap items-center gap-2">
        <Button size="sm" variant="secondary" :disabled="checking" @click="checkNow">
          <RefreshCw class="h-3.5 w-3.5" :class="checking ? 'animate-spin' : ''" />
          {{ checking ? '检查中...' : '检查更新' }}
        </Button>
        <Button
          v-if="status?.updateAvailable && status.canSelfApply"
          size="sm"
          :disabled="applying"
          @click="applyNow"
        >
          <Rocket class="h-3.5 w-3.5" />
          {{ applying ? '更新中...' : '立即更新' }}
        </Button>
        <Button size="sm" variant="secondary" :disabled="saving" @click="saveConfig">
          {{ saving ? '保存中...' : '保存策略' }}
        </Button>
      </div>
    </div>
  </section>
</template>
