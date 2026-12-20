<script setup lang="ts">
import { computed } from 'vue'
import { PenSquare } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import BrandMark from './BrandMark.vue'
import ThemeToggle from './ThemeToggle.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const skinMeta = computed(() => getSkinMeta(prefs.skin))
</script>

<template>
  <header class="md:hidden sticky top-0 z-30 safe-top px-2.5 pt-2 pb-1">
    <div class="glass-bar flex h-11 items-center justify-between rounded-2xl px-2.5">
      <RouterLink to="/" class="flex items-center gap-2 min-w-0">
        <BrandMark size="sm" />
        <span class="text-sm font-semibold tracking-tight truncate">{{ skinMeta.brandName }}</span>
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
          <span class="hidden min-[380px]:inline">{{ prefs.skin === 'default' ? '发帖' : '新建' }}</span>
        </Button>
      </div>
    </div>
  </header>
</template>
