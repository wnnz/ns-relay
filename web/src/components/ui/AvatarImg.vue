<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { cn } from '@/lib/utils'
import { usePreferencesStore } from '@/stores/preferences'
import type { HTMLAttributes } from 'vue'

const props = defineProps<{
  src?: string
  name: string
  class?: HTMLAttributes['class']
}>()

const prefs = usePreferencesStore()
const isDisguised = computed(() => prefs.skin !== 'default')
const currentSrc = ref(props.src ?? '')
const failed = ref(false)
let proxyTried = false

watch(
  () => props.src,
  (next) => {
    currentSrc.value = next ?? ''
    failed.value = false
    proxyTried = false
  },
)

function onError() {
  if (!proxyTried && currentSrc.value && currentSrc.value.startsWith('http')) {
    proxyTried = true
    currentSrc.value = `/api/v1/images/proxy?url=${encodeURIComponent(currentSrc.value)}`
    return
  }
  failed.value = true
}
</script>

<template>
  <span
    v-if="isDisguised"
    :class="
      cn(
        'inline-flex shrink-0 items-center justify-center border border-border bg-secondary font-mono font-semibold text-foreground/80',
        props.class,
      )
    "
  >
    {{ (name || 'U').slice(0, 1).toUpperCase() }}
  </span>
  <img
    v-else-if="currentSrc && !failed"
    :src="currentSrc"
    :alt="name"
    :class="cn('object-cover ring-1 ring-border/80 shrink-0', props.class)"
    loading="lazy"
    referrerpolicy="no-referrer"
    @error="onError"
  />
  <span
    v-else
    :class="
      cn(
        'inline-flex shrink-0 items-center justify-center bg-primary/14 font-semibold text-primary',
        props.class,
      )
    "
  >
    {{ (name || 'U').slice(0, 1).toUpperCase() }}
  </span>
</template>
