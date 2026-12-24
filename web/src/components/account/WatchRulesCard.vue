<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { SwitchRoot, SwitchThumb } from 'reka-ui'
import { Check, Pencil, Plus, Radar, RefreshCw, Trash2, X } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import Input from '@/components/ui/Input.vue'
import GlassSelect from '@/components/ui/GlassSelect.vue'
import { extrasApi } from '@/api/extras'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { formatRelativeTime } from '@/lib/utils'
import type { WatchHit, WatchRule } from '@/types/extras'
import { ApiRequestError } from '@/types/api'

const ns = useNsAccountStore()
const toast = useToastStore()

const rules = ref<WatchRule[]>([])
const hits = ref<WatchHit[]>([])
const name = ref('')
const category = ref('trade')
const keywords = ref('')
const excludeKeywords = ref('')
const scanning = ref(false)
const scanWebFeed = ref(false)
const editingId = ref<number | null>(null)
const editName = ref('')
const editCategory = ref('trade')
const editKeywords = ref('')
const editExcludeKeywords = ref('')
const savingEdit = ref(false)
const categoryOptions = computed(() => ns.categories.map((c) => ({ value: c.slug, label: c.name })))

function categoryLabel(slug: string): string {
  return ns.categories.find((c) => c.slug === slug)?.name || slug
}

async function load() {
  const [r, h, opt] = await Promise.allSettled([
    extrasApi.listWatchRules(),
    extrasApi.listWatchHits(),
    extrasApi.getWatchOptions(),
  ])
  if (r.status === 'fulfilled') rules.value = r.value
  if (h.status === 'fulfilled') hits.value = h.value
  if (opt.status === 'fulfilled') scanWebFeed.value = opt.value.scanWebFeed
}

async function toggleWebFeedScan(next: boolean) {
  const prev = scanWebFeed.value
  scanWebFeed.value = next
  try {
    const saved = await extrasApi.saveWatchOptions({ scanWebFeed: next })
    scanWebFeed.value = saved.scanWebFeed
    toast.push(saved.scanWebFeed ? '已开启网页端权限帖补充扫描' : '已恢复纯 RSS 监控模式', {
      variant: 'success',
    })
  } catch (err) {
    scanWebFeed.value = prev
    const msg = err instanceof ApiRequestError ? err.message : '保存失败'
    toast.push('更新监控选项失败', { description: msg, variant: 'error' })
  }
}

onMounted(() => void load())

async function addRule() {
  if (!keywords.value.trim()) return
  try {
    const created = await extrasApi.createWatchRule({
      name: name.value.trim() || keywords.value.trim(),
      category: category.value,
      keywords: keywords.value.trim(),
      excludeKeywords: excludeKeywords.value.trim(),
    })
    rules.value.unshift(created)
    name.value = ''
    keywords.value = ''
    excludeKeywords.value = ''
    toast.push('已添加蹲鸡监控规则', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '添加失败'
    toast.push('添加失败', { description: msg, variant: 'error' })
  }
}

function startEdit(rule: WatchRule) {
  editingId.value = rule.id
  editName.value = rule.name
  editCategory.value = rule.category || 'trade'
  editKeywords.value = rule.keywords
  editExcludeKeywords.value = rule.excludeKeywords || ''
}

function cancelEdit() { editingId.value = null }

async function saveEdit(rule: WatchRule) {
  if (!editKeywords.value.trim() || savingEdit.value) return
  savingEdit.value = true
  try {
    const updated = await extrasApi.updateWatchRule(rule.id, {
      name: editName.value.trim() || editKeywords.value.trim(),
      category: editCategory.value,
      keywords: editKeywords.value.trim(),
      excludeKeywords: editExcludeKeywords.value.trim(),
      enabled: rule.enabled,
    })
    rules.value = rules.value.map((r) => (r.id === rule.id ? updated : r))
    editingId.value = null
    toast.push('监控规则已更新', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '保存失败'
    toast.push('更新失败', { description: msg, variant: 'error' })
  } finally {
    savingEdit.value = false
  }
}

async function toggleRule(rule: WatchRule) {
  try {
    const updated = await extrasApi.updateWatchRule(rule.id, {
      name: rule.name,
      category: rule.category,
      keywords: rule.keywords,
      excludeKeywords: rule.excludeKeywords,
      enabled: !rule.enabled,
    })
    rules.value = rules.value.map((r) => (r.id === rule.id ? updated : r))
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '操作失败'
    toast.push('更新失败', { description: msg, variant: 'error' })
  }
}

async function removeRule(id: number) {
  try {
    await extrasApi.deleteWatchRule(id)
    if (editingId.value === id) editingId.value = null
    rules.value = rules.value.filter((r) => r.id !== id)
    toast.push('已删除监控规则')
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '删除失败'
    toast.push('删除失败', { description: msg, variant: 'error' })
  }
}

async function scanNow() {
  scanning.value = true
  try {
    const res = await extrasApi.scanWatchNow()
    await load()
    toast.push('监控扫描完成', {
      description: `检查 ${res.scannedPosts} 帖，新命中 ${res.newHits} 条，推送 ${res.notified} 条`,
      variant: 'success',
    })
  } finally {
    scanning.value = false
  }
}
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-3.5">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2.5">
        <GlassIconBadge :icon="Radar" tone="violet" size="sm" />
        <h2 class="text-sm font-semibold">交易 / 情报关键词监控（蹲鸡提醒）</h2>
      </div>
      <Button size="sm" variant="secondary" :disabled="scanning" @click="scanNow">
        <RefreshCw class="h-3.5 w-3.5" :class="scanning ? 'animate-spin' : ''" />
        立即扫描
      </Button>
    </div>

    <p class="text-xs text-muted-foreground leading-relaxed">
      每 60 秒默认拉取官方 RSS（不消耗搜索配额），按板块与关键词匹配标题与摘要。逗号表示「或」，<code>+</code> 表示「且」（如 <code>DMIT+Pro, 瓦工+GIA</code>），命中后自动推送直达链接。
    </p>

    <label class="glass-panel rounded-xl px-3 py-2 flex items-center justify-between gap-3 text-xs cursor-pointer">
      <span class="text-foreground/90 leading-snug">
        已绑定 Cookie 时同步低频扫描网页端最新列表（覆盖设置 <code class="font-mono">Lv.1+</code> 阅读权限的交易/拼车帖）
      </span>
      <SwitchRoot
        :model-value="scanWebFeed"
        aria-label="开启网页端权限帖补充扫描"
        class="relative inline-flex h-6 w-11 shrink-0 cursor-pointer items-center rounded-full border border-border transition-colors data-[state=checked]:bg-primary data-[state=unchecked]:bg-secondary"
        @update:model-value="toggleWebFeedScan"
      >
        <SwitchThumb
          class="pointer-events-none block h-4 w-4 rounded-full bg-white shadow-sm transition-transform data-[state=checked]:translate-x-5.5 data-[state=unchecked]:translate-x-1"
        />
      </SwitchRoot>
    </label>

    <div class="grid grid-cols-1 sm:grid-cols-4 gap-2">
      <Input v-model="name" name="ns-watch-name" no-autofill placeholder="规则名（如 DMIT 捡漏）" class="h-9 text-xs" />
      <GlassSelect v-model="category" :options="categoryOptions" aria-label="监控板块" class="text-xs" />
      <Input v-model="keywords" name="ns-watch-keywords" no-autofill placeholder="关键词（逗号或 + 组合）" class="h-9 text-xs" />
      <div class="flex gap-1.5">
        <Input v-model="excludeKeywords" name="ns-watch-exclude" no-autofill placeholder="排除词（如 收）" class="h-9 text-xs flex-1" />
        <Button size="md" class="px-3" :disabled="!keywords.trim()" @click="addRule">
          <Plus class="h-3.5 w-3.5" />
        </Button>
      </div>
    </div>

    <div v-if="rules.length > 0" class="divide-y divide-border/50 rounded-xl border border-border/60 bg-background/40 overflow-hidden">
      <div v-for="r in rules" :key="r.id" class="px-3 py-2 text-xs">
        <div v-if="editingId === r.id" class="space-y-2 py-0.5">
          <div class="grid grid-cols-1 sm:grid-cols-4 gap-2">
            <Input v-model="editName" name="ns-watch-edit-name" no-autofill placeholder="规则名" class="h-9 text-xs" />
            <GlassSelect v-model="editCategory" :options="categoryOptions" aria-label="编辑监控板块" class="text-xs" />
            <Input v-model="editKeywords" name="ns-watch-edit-keywords" no-autofill placeholder="关键词（逗号或 + 组合）" class="h-9 text-xs" />
            <Input v-model="editExcludeKeywords" name="ns-watch-edit-exclude" no-autofill placeholder="排除词（可选）" class="h-9 text-xs" />
          </div>
          <div class="flex items-center justify-end gap-1.5">
            <Button size="sm" variant="secondary" :disabled="savingEdit" @click="cancelEdit">
              <X class="h-3.5 w-3.5" />
              取消
            </Button>
            <Button size="sm" :disabled="savingEdit || !editKeywords.trim()" @click="saveEdit(r)">
              <Check class="h-3.5 w-3.5" />
              {{ savingEdit ? '保存中...' : '保存' }}
            </Button>
          </div>
        </div>

        <div v-else class="flex flex-wrap items-center justify-between gap-2">
          <div class="flex flex-wrap items-center gap-1.5 min-w-0">
            <Badge :variant="r.enabled ? 'success' : 'outline'" class="text-[10px]">
              {{ r.enabled ? '监听中' : '已暂停' }}
            </Badge>
            <span class="font-medium text-foreground">{{ r.name }}</span>
            <Badge variant="default" class="text-[10px]">{{ categoryLabel(r.category) }}</Badge>
            <span class="font-mono text-[11px] text-muted-foreground">{{ r.keywords }}</span>
            <span v-if="r.excludeKeywords" class="text-[11px] text-rose-500">排除: {{ r.excludeKeywords }}</span>
          </div>
          <div class="flex items-center gap-1">
            <Button size="icon" variant="ghost" class="h-7 w-7 text-muted-foreground hover:text-primary" title="编辑规则" aria-label="编辑规则" @click="startEdit(r)">
              <Pencil class="h-3.5 w-3.5" />
            </Button>
            <Button size="sm" variant="ghost" class="h-7 px-2 text-xs" @click="toggleRule(r)">
              {{ r.enabled ? '暂停' : '启用' }}
            </Button>
            <Button size="icon" variant="ghost" class="h-7 w-7 text-destructive" title="删除规则" aria-label="删除规则" @click="removeRule(r.id)">
              <Trash2 class="h-3.5 w-3.5" />
            </Button>
          </div>
        </div>
      </div>
    </div>

    <div v-if="hits.length > 0" class="pt-1 space-y-1.5">
      <p class="text-[11px] font-medium text-muted-foreground">最近命中记录</p>
      <div class="divide-y divide-border/45 rounded-xl border border-border/50 bg-background/35 overflow-hidden">
        <RouterLink
          v-for="h in hits.slice(0, 8)"
          :key="h.id"
          :to="`/post/${h.postId}`"
          class="flex items-center justify-between gap-2 px-3 py-1.5 text-xs hover:bg-accent/50"
        >
          <span class="truncate font-medium text-foreground">{{ h.title }}</span>
          <span class="shrink-0 text-[11px] text-muted-foreground">
            {{ h.ruleName || h.category }} · {{ formatRelativeTime(h.createdAt) }}
          </span>
        </RouterLink>
      </div>
    </div>
  </section>
</template>
