<script setup lang="ts">
import AmbientBackdrop from './AmbientBackdrop.vue'
import DisguiseWindowBar from './DisguiseWindowBar.vue'
import PullToRefreshIndicator from './PullToRefreshIndicator.vue'
import DesktopSidebar from './DesktopSidebar.vue'
import TabletNavRail from './TabletNavRail.vue'
import MobileTopBar from './MobileTopBar.vue'
import MobileBottomNav from './MobileBottomNav.vue'
import CommandPalette from './CommandPalette.vue'
import ScrollToTop from './ScrollToTop.vue'
import SearchOverlayModal from '@/components/search/SearchOverlayModal.vue'
import NewPostModal from '@/components/compose/NewPostModal.vue'
import CookieImportModal from '@/components/account/CookieImportModal.vue'
import { useKeyboardShortcuts } from '@/composables/useKeyboardShortcuts'
import { useUnreadPolling } from '@/composables/useUnreadPolling'

useKeyboardShortcuts()
useUnreadPolling()
</script>

<template>
  <div class="min-h-dvh flex flex-col">
    <AmbientBackdrop />
    <DisguiseWindowBar />
    <PullToRefreshIndicator />
    <MobileTopBar />

    <div
      class="mx-auto flex w-full max-w-[1260px] flex-1 items-start gap-3 px-2.5 pt-1.5 pb-20 md:px-3.5 md:py-3 lg:gap-4 lg:px-5"
    >
      <DesktopSidebar />
      <TabletNavRail />

      <main class="min-w-0 flex-1 max-w-[960px] mx-auto w-full">
        <slot />
      </main>
    </div>

    <MobileBottomNav />
    <ScrollToTop />
    <CommandPalette />
    <SearchOverlayModal />
    <NewPostModal />
    <CookieImportModal />
  </div>
</template>
