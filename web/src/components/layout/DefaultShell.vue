<script setup lang="ts">
import AmbientBackdrop from './AmbientBackdrop.vue'
import DesktopSidebar from './DesktopSidebar.vue'
import TabletNavRail from './TabletNavRail.vue'
import MobileTopBar from './MobileTopBar.vue'
import MobileBottomNav from './MobileBottomNav.vue'
</script>

<template>
  <div class="min-h-dvh flex flex-col">
    <AmbientBackdrop />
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
  </div>
</template>
