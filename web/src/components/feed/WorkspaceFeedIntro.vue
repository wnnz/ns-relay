<script setup lang="ts">
import { computed } from 'vue'
import { ChevronRight } from 'lucide-vue-next'
import type { SkinId } from '@/lib/skins'

const props = defineProps<{
  skin: SkinId
  category: string
  categoryTitle: string
  source: string
  itemCount: number
  currentPage: number
}>()

const WEEKDAYS = ['星期日', '星期一', '星期二', '星期三', '星期四', '星期五', '星期六']

const codexTimeHeader = computed(() => {
  const now = new Date()
  const wd = WEEKDAYS[now.getDay()] ?? '星期一'
  const hh = String(now.getHours()).padStart(2, '0')
  const mm = String(now.getMinutes()).padStart(2, '0')
  return `${wd} ${hh}:${mm}`
})

const branchSlug = computed(() => `fix/sync-${props.category || 'all'}-p${props.currentPage}`)
</script>

<template>
  <!-- Codex 1:1 Conversation Header -->
  <div v-if="skin === 'codex'" class="space-y-3.5 pt-1">
    <p class="text-center text-[11.5px] text-muted-foreground/80 select-none">
      {{ codexTimeHeader }}
    </p>

    <div class="flex justify-end">
      <div class="codex-user-bubble rounded-2xl px-4 py-2.5 text-[13.5px] leading-relaxed max-w-[82%]">
        检查「{{ categoryTitle }}」模块变更状态并汇总最新记录
      </div>
    </div>

    <div class="space-y-1.5 pt-1">
      <div class="inline-flex items-center gap-1 text-[12px] text-muted-foreground">
        <span>用时 1 分钟 18 秒</span>
        <ChevronRight class="h-3.5 w-3.5 opacity-70" />
      </div>
      <p class="text-[13.5px] leading-relaxed text-foreground">
        当前检索位于
        <code class="rounded-md border border-border bg-secondary px-1.5 py-0.5 font-mono text-[12px]">
          {{ branchSlug }}
        </code>
        分支（数据源 <code class="rounded-md border border-border bg-secondary px-1.5 py-0.5 font-mono text-[11.5px] uppercase">{{ source }}</code>），已同步 {{ itemCount }} 条记录：
      </p>
    </div>
  </div>

  <!-- Antigravity 2.0 Conversation Header -->
  <div v-else class="space-y-3 pt-1">
    <div class="flex justify-end">
      <div class="rounded-2xl bg-primary/12 dark:bg-primary/18 px-4 py-2 text-[13.5px] font-medium text-foreground">
        查看「{{ categoryTitle }}」最新主题列表
      </div>
    </div>
    <div class="flex items-center justify-between gap-2 px-1 text-[12px] text-muted-foreground">
      <span class="inline-flex items-center gap-1">
        <span>已同步 {{ itemCount }} 条上下文</span>
        <span class="opacity-55">·</span>
        <span class="font-mono uppercase text-[11px]">{{ source }}</span>
        <ChevronRight class="h-3 w-3 opacity-60" />
      </span>
      <span class="font-mono text-[11px] opacity-75">第 {{ currentPage }} 页</span>
    </div>
  </div>
</template>
