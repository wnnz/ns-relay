<script setup lang="ts">
import type { Category } from '@/types/feed'

defineProps<{
  categories: Category[]
  active: string
}>()

const emit = defineEmits<{
  select: [slug: string]
}>()
</script>

<template>
  <div class="glass-dock md:rounded-2xl md:p-1.5">
    <div
      class="flex items-center gap-1.5 overflow-x-auto no-scrollbar pb-0.5 -mx-1 px-1 md:mx-0 md:px-0 md:pb-0"
      role="tablist"
      aria-label="板块筛选"
    >
      <button
        v-for="cat in categories"
        :key="cat.slug"
        type="button"
        role="tab"
        :aria-selected="active === cat.slug"
        class="shrink-0 h-9 rounded-xl px-3.5 text-[13px] font-medium transition-[color,background-color,border-color,box-shadow] duration-150 cursor-pointer whitespace-nowrap"
        :class="
          active === cat.slug
            ? 'bg-primary text-primary-foreground shadow-xs'
            : 'glass-dock-item text-muted-foreground hover:bg-accent/70 hover:text-foreground'
        "
        @click="emit('select', cat.slug)"
      >
        {{ cat.name }}
      </button>
    </div>
  </div>
</template>
