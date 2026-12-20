<script setup lang="ts">
import { computed } from 'vue'
import { Orbit } from 'lucide-vue-next'
import { usePreferencesStore } from '@/stores/preferences'

const props = withDefaults(
  defineProps<{
    size?: 'sm' | 'md' | 'lg'
  }>(),
  { size: 'md' },
)

const prefs = usePreferencesStore()

const defaultImgClass = computed(() => {
  if (props.size === 'sm') return 'h-7 w-7'
  if (props.size === 'lg') return 'h-11 w-11'
  return 'h-9 w-9'
})

const boxClass = computed(() => {
  if (props.size === 'sm') return 'h-6 w-6 rounded-lg'
  if (props.size === 'lg') return 'h-10 w-10 rounded-xl'
  return 'h-8 w-8 rounded-xl'
})

const iconClass = computed(() => {
  if (props.size === 'sm') return 'h-3.5 w-3.5'
  if (props.size === 'lg') return 'h-5 w-5'
  return 'h-4 w-4'
})
</script>

<template>
  <img
    v-if="prefs.skin === 'default'"
    src="/icon.svg?v=3"
    alt="NSRelay"
    :class="defaultImgClass"
    class="shrink-0 select-none"
    draggable="false"
  />
  <span
    v-else
    :class="boxClass"
    class="inline-flex shrink-0 items-center justify-center bg-foreground text-background"
    aria-hidden="true"
  >
    <Orbit :class="iconClass" />
  </span>
</template>
