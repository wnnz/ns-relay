<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { isSwipeGestureActive } from '@/lib/navStack'
import { usePreferencesStore } from '@/stores/preferences'

const prefs = usePreferencesStore()
const progress = ref(0)
let resizeObserver: ResizeObserver | null = null

function update() {
  const doc = document.documentElement
  const total = doc.scrollHeight - window.innerHeight
  progress.value = total > 0 ? Math.min(100, Math.max(0, (window.scrollY / total) * 100)) : 0
}

onMounted(() => {
  update()
  window.addEventListener('scroll', update, { passive: true })
  if (typeof ResizeObserver !== 'undefined') {
    resizeObserver = new ResizeObserver(update)
    resizeObserver.observe(document.documentElement)
  }
})

onUnmounted(() => {
  window.removeEventListener('scroll', update)
  resizeObserver?.disconnect()
})
</script>

<template>
  <Teleport to="body">
    <div
      v-if="prefs.skin === 'default' && !isSwipeGestureActive"
      class="pointer-events-none fixed inset-x-0 top-0 z-50 h-[2.5px] bg-transparent"
    >
      <div
        class="h-full bg-primary transition-[width] duration-75"
        :style="{ width: `${progress}%` }"
      />
    </div>
  </Teleport>
</template>
