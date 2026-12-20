<script setup lang="ts">
import DefaultShell from './DefaultShell.vue'
import CodexShell from './CodexShell.vue'
import ClaudeShell from './ClaudeShell.vue'
import AntigravityShell from './AntigravityShell.vue'
import PullToRefreshIndicator from './PullToRefreshIndicator.vue'
import CommandPalette from './CommandPalette.vue'
import SearchOverlayModal from '@/components/search/SearchOverlayModal.vue'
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
  <ClaudeShell v-else-if="prefs.skin === 'claude'">
    <slot />
  </ClaudeShell>
  <AntigravityShell v-else-if="prefs.skin === 'antigravity'">
    <slot />
  </AntigravityShell>
  <DefaultShell v-else>
    <slot />
  </DefaultShell>

  <PullToRefreshIndicator />
  <ScrollToTop />
  <CommandPalette />
  <SearchOverlayModal />
  <NewPostModal />
  <CookieImportModal />
</template>
