<script setup lang="ts">
import { computed, type Component } from 'vue'
import { cn } from '@/lib/utils'

const props = withDefaults(
  defineProps<{
    icon: Component
    tone?: 'blue' | 'violet' | 'emerald' | 'amber' | 'rose'
    size?: 'sm' | 'md' | 'lg'
  }>(),
  {
    tone: 'blue',
    size: 'md',
  },
)

const wrapClass = computed(() => {
  if (props.size === 'sm') return 'h-6 w-6'
  if (props.size === 'lg') return 'h-10 w-10'
  return 'h-8 w-8'
})

const iconClass = computed(() => {
  if (props.size === 'sm') return 'h-3.5 w-3.5'
  if (props.size === 'lg') return 'h-5 w-5'
  return 'h-4 w-4'
})
</script>

<template>
  <span :class="cn('glass-icon-wrap', `glass-tone-${tone}`, wrapClass)" aria-hidden="true">
    <span class="glass-icon-back" />
    <span class="glass-icon-front">
      <component :is="icon" :class="iconClass" />
    </span>
  </span>
</template>
