<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { usePreferencesStore } from '@/stores/preferences'

const prefs = usePreferencesStore()
const progress = ref(0)

function update() {
  const doc = document.documentElement
  const total = doc.scrollHeight - window.innerHeight
  progress.value = total > 0 ? Math.min(100, Math.max(0, (window.scrollY / total) * 100)) : 0
}

onMounted(() => {
  update()
  window.addEventListener('scroll', update, { passive: true })
})

onUnmounted(() => {
  window.removeEventListener('scroll', update)
})
</script>

<template>
  <div v-if="prefs.skin === 'default'" class="pointer-events-none fixed inset-x-0 top-0 z-50 h-[2.5px] bg-transparent">
    <div
      class="h-full bg-gradient-to-r from-sky-500 to-indigo-500 transition-[width] duration-75"
      :style="{ width: `${progress}%` }"
    />
  </div>
</template>
