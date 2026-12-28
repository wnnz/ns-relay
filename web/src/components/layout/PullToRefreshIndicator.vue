<script setup lang="ts">
import { computed } from 'vue'
import { ArrowDown, RefreshCw } from 'lucide-vue-next'
import { usePullToRefresh } from '@/composables/usePullToRefresh'

const { pullDistance, pulling, refreshing, threshold } = usePullToRefresh()

const visible = computed(() => pullDistance.value > 4 || refreshing.value)
const ready = computed(() => pullDistance.value >= threshold)
const progress = computed(() => Math.min(1, pullDistance.value / threshold))

const panelStyle = computed(() => ({
  transform: `translate(-50%, ${Math.max(0, pullDistance.value - 12)}px)`,
  opacity: refreshing.value ? 1 : Math.min(1, progress.value * 1.15),
}))

const label = computed(() => {
  if (refreshing.value) return '正在刷新...'
  return ready.value ? '松开立即刷新' : '下拉刷新'
})
</script>

<template>
  <div
    v-show="visible"
    aria-live="polite"
    :style="panelStyle"
    class="lg:hidden pointer-events-none fixed left-1/2 top-[calc(3.25rem+env(safe-area-inset-top))] md:top-3 z-40"
    :class="pulling ? '' : 'transition-[height,opacity] duration-200'"
  >
    <div
      class="glass-overlay inline-flex items-center gap-2 rounded-xl px-3.5 py-1.5 text-xs font-medium text-foreground"
    >
      <RefreshCw v-if="refreshing" class="h-3.5 w-3.5 animate-spin text-primary shrink-0" />
      <ArrowDown
        v-else
        class="h-3.5 w-3.5 shrink-0 transition-transform duration-150"
        :class="ready ? 'rotate-180 text-primary' : 'text-muted-foreground'"
      />
      <span>{{ label }}</span>
    </div>
  </div>
</template>
