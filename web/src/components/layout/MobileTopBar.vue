<script setup lang="ts">
import { PenSquare, Sparkles } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import ThemeToggle from './ThemeToggle.vue'
import { useNsAccountStore } from '@/stores/nsAccount'

const ns = useNsAccountStore()
</script>

<template>
  <header class="md:hidden sticky top-0 z-30 safe-top px-2.5 pt-2 pb-1">
    <div class="glass-bar flex h-11 items-center justify-between rounded-2xl px-2.5">
      <RouterLink to="/" class="flex items-center gap-2 min-w-0">
        <GlassIconBadge :icon="Sparkles" tone="blue" size="sm" />
        <span class="text-sm font-semibold tracking-tight truncate">NSRelay</span>
      </RouterLink>

      <div class="flex items-center gap-1">
        <ThemeToggle />
        <Button
          size="sm"
          class="h-8 rounded-xl px-2.5 text-xs"
          aria-label="发布新主题"
          @click="ns.newPostOpen = true"
        >
          <PenSquare class="h-3.5 w-3.5" />
          <span class="hidden min-[380px]:inline">发帖</span>
        </Button>
      </div>
    </div>
  </header>
</template>
