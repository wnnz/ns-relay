<script setup lang="ts">
import { computed } from 'vue'
import { Orbit, Sparkles, Terminal } from 'lucide-vue-next'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import { usePreferencesStore } from '@/stores/preferences'

const props = withDefaults(
  defineProps<{
    size?: 'sm' | 'md' | 'lg'
  }>(),
  { size: 'md' },
)

const prefs = usePreferencesStore()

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
  <GlassIconBadge
    v-if="prefs.skin === 'default'"
    :icon="Sparkles"
    tone="blue"
    :size="size"
  />
  <span
    v-else
    :class="boxClass"
    class="inline-flex shrink-0 items-center justify-center bg-primary text-primary-foreground shadow-xs"
    aria-hidden="true"
  >
    <Terminal v-if="prefs.skin === 'codex'" :class="iconClass" />
    <Sparkles v-else-if="prefs.skin === 'claude'" :class="iconClass" />
    <Orbit v-else :class="iconClass" />
  </span>
</template>
