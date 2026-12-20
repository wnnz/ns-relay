<script setup lang="ts">
import { ref, watch } from 'vue'
import { cn } from '@/lib/utils'
import type { HTMLAttributes } from 'vue'

const props = defineProps<{
  src?: string
  name: string
  class?: HTMLAttributes['class']
}>()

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
  <img
    v-if="currentSrc && !failed"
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
