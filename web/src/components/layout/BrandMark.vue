<script setup lang="ts">
import { computed, useId } from 'vue'
import { Orbit } from 'lucide-vue-next'
import { usePreferencesStore } from '@/stores/preferences'

const props = withDefaults(
  defineProps<{
    size?: 'sm' | 'md' | 'lg'
  }>(),
  { size: 'md' },
)

const prefs = usePreferencesStore()
const uid = useId()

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
  <svg
    v-if="prefs.skin === 'default'"
    xmlns="http://www.w3.org/2000/svg"
    viewBox="0 0 512 512"
    role="img"
    aria-label="NSRelay"
    :class="defaultImgClass"
    class="shrink-0 select-none"
  >
    <defs>
      <linearGradient :id="`ns-back-${uid}`" x1="0%" y1="0%" x2="100%" y2="100%">
        <stop offset="0%" style="stop-color: var(--brand-stop-1)" />
        <stop offset="55%" style="stop-color: var(--brand-stop-2)" />
        <stop offset="100%" style="stop-color: var(--brand-stop-3)" />
      </linearGradient>
      <linearGradient :id="`ns-glass-${uid}`" x1="0%" y1="0%" x2="100%" y2="100%">
        <stop offset="0%" stop-color="#ffffff" stop-opacity="0.93" />
        <stop offset="100%" style="stop-color: var(--brand-glass-tint)" stop-opacity="0.76" />
      </linearGradient>
      <linearGradient :id="`ns-ink-${uid}`" x1="0%" y1="0%" x2="100%" y2="100%">
        <stop offset="0%" style="stop-color: var(--brand-ink-1)" />
        <stop offset="100%" style="stop-color: var(--brand-ink-2)" />
      </linearGradient>
    </defs>
    <g transform="translate(278 232) rotate(8) translate(-182 -182)">
      <rect x="0" y="0" width="364" height="364" rx="104" :fill="`url(#ns-back-${uid})`" />
    </g>
    <rect
      x="48"
      y="96"
      width="364"
      height="364"
      rx="104"
      :fill="`url(#ns-glass-${uid})`"
      stroke="#ffffff"
      stroke-opacity="0.96"
      stroke-width="10"
    />
    <g fill="none" :stroke="`url(#ns-ink-${uid})`" stroke-width="30" stroke-linecap="round" stroke-linejoin="round">
      <path d="M 118 350 L 118 206 L 198 350 L 198 206" />
      <path d="M 334 226 C 326 210 310 206 294 206 C 270 206 254 220 254 240 C 254 264 276 270 296 278 C 318 286 338 294 338 316 C 338 338 320 350 294 350 C 274 350 260 342 252 328" />
    </g>
  </svg>
  <span
    v-else
    :class="boxClass"
    class="inline-flex shrink-0 items-center justify-center bg-foreground text-background"
    aria-hidden="true"
  >
    <Orbit :class="iconClass" />
  </span>
</template>
