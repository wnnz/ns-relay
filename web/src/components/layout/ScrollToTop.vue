<script setup lang="ts">
import { onMounted, onUnmounted, ref } from 'vue'
import { ArrowUp } from 'lucide-vue-next'
import { isSwipeGestureActive } from '@/lib/navStack'
import { usePreferencesStore } from '@/stores/preferences'

const prefs = usePreferencesStore()
const visible = ref(false)

function onScroll() {
  visible.value = window.scrollY > 360
}

function scrollTop() {
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

onMounted(() => window.addEventListener('scroll', onScroll, { passive: true }))
onUnmounted(() => window.removeEventListener('scroll', onScroll))
</script>

<template>
  <button
    v-if="visible && !isSwipeGestureActive && prefs.skin === 'default'"
    type="button"
    class="glass-bar fixed bottom-20 right-4 md:bottom-6 md:right-6 z-40 inline-flex h-10 w-10 items-center justify-center rounded-xl text-foreground hover:text-primary hover:scale-105 transition-[color,transform,opacity] duration-150 cursor-pointer"
    title="回到顶部"
    aria-label="回到顶部"
    @click="scrollTop"
  >
    <ArrowUp class="h-4 w-4" />
  </button>
</template>
