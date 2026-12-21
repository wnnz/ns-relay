<script setup lang="ts">
import type { Component } from 'vue'
import { ArrowLeft } from 'lucide-vue-next'
import Button from './Button.vue'
import GlassIconBadge from './GlassIconBadge.vue'
import { isWorkspaceSkin } from '@/lib/skins'
import { usePreferencesStore } from '@/stores/preferences'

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

const prefs = usePreferencesStore()
</script>

<template>
  <header
    class="w-full flex flex-nowrap items-center justify-between gap-1.5 sm:gap-2"
    :class="[
      isWorkspaceSkin(prefs.skin)
        ? 'bg-background/95 border-b border-border/60 h-[44px] min-h-[44px] px-1 py-1.5'
        : 'glass-bar rounded-2xl h-[52px] min-h-[52px] px-3 sm:px-3.5 py-2',
      sticky ? 'sticky top-[max(0.375rem,env(safe-area-inset-top,0px))] md:top-3 lg:top-[var(--sticky-top-lg)] z-30' : '',
    ]"
  >
    <div class="flex items-center gap-1.5 sm:gap-2 min-w-0 flex-1">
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
      <template v-else-if="icon">
        <GlassIconBadge v-if="prefs.skin === 'default'" :icon="icon" :tone="tone" size="sm" />
        <component :is="icon" v-else class="h-4 w-4 shrink-0 text-muted-foreground" />
      </template>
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

    <div v-if="$slots.actions" class="flex flex-nowrap items-center gap-1 sm:gap-1.5 shrink-0">
      <slot name="actions" />
    </div>
  </header>
</template>
