<script setup lang="ts">
import DefaultShell from './DefaultShell.vue'
import AntigravityShell from './AntigravityShell.vue'
import CodexShell from './CodexShell.vue'
import PullToRefreshIndicator from './PullToRefreshIndicator.vue'
import CommandPalette from './CommandPalette.vue'
import ScrollToTop from './ScrollToTop.vue'
import NewPostModal from '@/components/compose/NewPostModal.vue'
import CookieImportModal from '@/components/account/CookieImportModal.vue'
import { useKeyboardShortcuts } from '@/composables/useKeyboardShortcuts'
import { useUnreadPolling } from '@/composables/useUnreadPolling'
import { usePreferencesStore } from '@/stores/preferences'

useKeyboardShortcuts()
useUnreadPolling()
const prefs = usePreferencesStore()
</script>

<template>
  <CodexShell v-if="prefs.skin === 'codex'">
    <slot />
  </CodexShell>
  <AntigravityShell v-else-if="prefs.skin === 'antigravity'">
    <slot />
  </AntigravityShell>
  <DefaultShell v-else>
    <slot />
  </DefaultShell>

  <PullToRefreshIndicator />
  <ScrollToTop />
  <CommandPalette />
  <NewPostModal />
  <CookieImportModal />
</template>
