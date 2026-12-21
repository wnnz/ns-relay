<script setup lang="ts" generic="T extends string = string">
import type { Component } from 'vue'

export interface SegmentedTabItem<V extends string = string> {
  value: V
  label: string
  shortLabel?: string
  icon?: Component
  badge?: number
}

defineProps<{
  modelValue: T
  items: SegmentedTabItem<T>[]
  ariaLabel?: string
}>()

const emit = defineEmits<{
  'update:modelValue': [value: T]
}>()
</script>

<template>
  <div
    role="tablist"
    :aria-label="ariaLabel"
    class="glass-pill inline-flex h-8 max-w-full items-center gap-0.5 rounded-xl p-[3px] overflow-x-auto no-scrollbar"
  >
    <button
      v-for="item in items"
      :key="item.value"
      type="button"
      role="tab"
      :aria-selected="modelValue === item.value"
      class="inline-flex h-[26px] shrink-0 items-center gap-1 sm:gap-1.5 rounded-lg px-2 sm:px-2.5 text-xs font-medium leading-none whitespace-nowrap transition-colors cursor-pointer"
      :class="
        modelValue === item.value
          ? 'bg-primary text-primary-foreground shadow-xs'
          : 'text-muted-foreground hover:text-foreground'
      "
      @click="emit('update:modelValue', item.value)"
    >
      <component
        :is="item.icon"
        v-if="item.icon"
        class="h-3.5 w-3.5 shrink-0"
        :class="item.shortLabel ? 'hidden sm:block' : ''"
      />
      <template v-if="item.shortLabel">
        <span class="sm:hidden">{{ item.shortLabel }}</span>
        <span class="hidden sm:inline">{{ item.label }}</span>
      </template>
      <span v-else>{{ item.label }}</span>
      <span
        v-if="item.badge && item.badge > 0"
        class="inline-flex h-4 min-w-4 items-center justify-center rounded-md px-1 font-mono text-[10px] font-semibold leading-none"
        :class="modelValue === item.value ? 'bg-white/25 text-white' : 'bg-rose-500 text-white'"
      >
        {{ item.badge > 99 ? '99+' : item.badge }}
      </span>
    </button>
  </div>
</template>
