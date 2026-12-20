<script setup lang="ts">
import type { Component } from 'vue'
import { ArrowLeft } from 'lucide-vue-next'
import Button from './Button.vue'
import GlassIconBadge from './GlassIconBadge.vue'

withDefaults(
  defineProps<{
    title?: string
    centerTitle?: string
    icon?: Component
    tone?: 'blue' | 'violet' | 'emerald' | 'amber' | 'rose'
    backButton?: boolean
    sticky?: boolean
  }>(),
  {
    tone: 'blue',
    backButton: false,
    sticky: false,
  },
)

const emit = defineEmits<{
  back: []
}>()
</script>

<template>
  <header
    class="glass-bar rounded-2xl min-h-[52px] px-3.5 py-2 flex flex-wrap items-center justify-between gap-2"
    :class="sticky ? 'sticky top-[calc(3.5rem+env(safe-area-inset-top))] md:top-3 z-30' : ''"
  >
    <div class="flex items-center gap-2 min-w-0">
      <Button
        v-if="backButton"
        size="sm"
        variant="ghost"
        class="shrink-0 -ml-1.5"
        @click="emit('back')"
      >
        <ArrowLeft class="h-4 w-4" />
        返回
      </Button>
      <GlassIconBadge v-else-if="icon" :icon="icon" :tone="tone" size="sm" />
      <h1
        v-if="title"
        class="text-[15px] sm:text-base font-semibold leading-none tracking-tight text-foreground truncate"
      >
        {{ title }}
      </h1>
      <slot name="title-extra" />
    </div>

    <p
      v-if="centerTitle"
      class="hidden sm:block min-w-0 flex-1 truncate text-center text-xs font-medium text-foreground/75 px-2"
    >
      {{ centerTitle }}
    </p>

    <div v-if="$slots.actions" class="flex flex-wrap items-center gap-1.5 shrink-0">
      <slot name="actions" />
    </div>
  </header>
</template>
