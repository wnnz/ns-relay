<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import {
  ChevronDown,
  ChevronLeft,
  ChevronRight,
  Minus,
  PanelLeft,
  PanelRight,
  Share,
  Square,
  X,
} from 'lucide-vue-next'
import ThemeToggle from './ThemeToggle.vue'
import CodexSidebar from './CodexSidebar.vue'
import CodexSummaryPanel from './CodexSummaryPanel.vue'
import TabletNavRail from './TabletNavRail.vue'
import MobileBottomNav from './MobileBottomNav.vue'
import { useShellNav } from '@/composables/useShellNav'

const { route, router, ns, breadcrumbTitle, openSearch } = useShellNav()

const sidebarOpen = ref(true)
const summaryOpen = ref(true)
const scrollPaneRef = ref<HTMLElement | null>(null)
const savedScroll = new Map<string, number>()

function goBackFromPost() {
  if (window.history.state?.back) {
    router.back()
  } else {
    void router.push('/')
  }
}

watch(
  () => route.fullPath,
  async (nextPath, prevPath) => {
    const el = scrollPaneRef.value
    if (!el) return
    if (prevPath) savedScroll.set(prevPath, el.scrollTop)
    await nextTick()
    if (!nextPath.includes('#')) {
      el.scrollTop = nextPath.startsWith('/post/') ? 0 : (savedScroll.get(nextPath) ?? 0)
    }
  },
)
</script>

<template>
  <div class="min-h-dvh lg:h-dvh lg:overflow-hidden flex flex-col bg-background">
    <!-- Codex Native Desktop Window Menu Bar (32px) -->
    <header
      class="codex-sidebar-surface hidden lg:flex h-[32px] shrink-0 items-center justify-between border-b border-border px-2.5 text-[12px] text-muted-foreground select-none"
    >
      <div class="flex items-center gap-0.5">
        <button
          type="button"
          class="inline-flex h-6 w-6 items-center justify-center rounded-md hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
          :title="sidebarOpen ? '收起侧边栏' : '展开侧边栏'"
          @click="sidebarOpen = !sidebarOpen"
        >
          <PanelLeft class="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          class="inline-flex h-6 w-6 items-center justify-center rounded-md hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
          title="后退"
          @click="router.back()"
        >
          <ChevronLeft class="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          class="inline-flex h-6 w-6 items-center justify-center rounded-md hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
          title="前进"
          @click="router.forward()"
        >
          <ChevronRight class="h-3.5 w-3.5" />
        </button>

        <div class="flex items-center gap-0.5 pl-1.5">
          <button
            type="button"
            class="rounded-md px-2 py-0.5 hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            @click="ns.newPostOpen = true"
          >
            文件
          </button>
          <button
            type="button"
            class="rounded-md px-2 py-0.5 hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            @click="openSearch"
          >
            编辑
          </button>
          <button
            type="button"
            class="rounded-md px-2 py-0.5 hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            @click="summaryOpen = !summaryOpen"
          >
            视图
          </button>
          <button
            type="button"
            class="rounded-md px-2 py-0.5 hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            @click="ns.commandPaletteOpen = true"
          >
            帮助
          </button>
        </div>
      </div>

      <div class="flex items-center gap-1">
        <ThemeToggle />
        <div class="flex items-center gap-2.5 pl-2 pr-1 text-muted-foreground/65" aria-hidden="true">
          <Minus class="h-3.5 w-3.5" />
          <Square class="h-3 w-3" />
          <X class="h-3.5 w-3.5" />
        </div>
      </div>
    </header>

    <!-- Full-Bleed 3-Column Codex Workspace -->
    <div class="flex flex-1 min-w-0 lg:min-h-0 lg:overflow-hidden">
      <CodexSidebar v-if="sidebarOpen" />

      <div class="hidden md:block lg:hidden p-3 pr-0">
        <TabletNavRail />
      </div>

      <!-- Center Conversation Workspace -->
      <div class="min-w-0 flex-1 flex flex-col bg-background lg:h-full lg:overflow-hidden">
        <!-- 42px Center Thread Title Bar -->
        <div
          class="hidden lg:flex h-[42px] shrink-0 items-center justify-between gap-3 border-b border-border px-4"
        >
          <div class="flex items-center gap-2.5 min-w-0">
            <button
              v-if="route.name === 'post'"
              type="button"
              class="inline-flex h-8 shrink-0 items-center gap-1 rounded-lg border border-border bg-secondary/80 px-3 text-[12.5px] font-medium text-foreground hover:bg-secondary active:scale-[0.98] transition-[background-color,transform] duration-150 cursor-pointer select-none -ml-1"
              title="返回列表 (Esc)"
              @click="goBackFromPost"
            >
              <ChevronLeft class="h-4 w-4 -ml-0.5 text-muted-foreground" />
              <span>返回</span>
            </button>
            <span class="truncate text-[13.5px] font-semibold text-foreground select-text">
              {{ breadcrumbTitle }}
            </span>
            <ChevronDown class="h-3.5 w-3.5 shrink-0 text-muted-foreground select-none" />
          </div>

          <div class="flex items-center gap-1 shrink-0 select-none">
            <div id="ag-topbar-slot" class="flex items-center gap-1 empty:hidden" />
            <button
              v-if="route.name !== 'post'"
              type="button"
              class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
              title="快捷命令与导出 (Ctrl+K)"
              @click="ns.commandPaletteOpen = true"
            >
              <Share class="h-3.5 w-3.5" />
            </button>
            <button
              v-if="!summaryOpen"
              type="button"
              class="hidden xl:inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
              title="展开摘要栏"
              @click="summaryOpen = true"
            >
              <PanelRight class="h-3.5 w-3.5" />
            </button>
          </div>
        </div>

        <!-- Scrollable Transcript Pane -->
        <div
          id="ag-scroll-pane"
          ref="scrollPaneRef"
          class="min-w-0 flex-1 lg:min-h-0 lg:overflow-y-auto ag-thin-scroll"
        >
          <main
            class="max-w-[760px] mx-auto w-full px-2.5 pt-[max(0.5rem,env(safe-area-inset-top,0px))] pb-20 md:px-6 md:pt-4 md:pb-6"
          >
            <slot />
          </main>
        </div>

        <!-- Docked Bottom Composer Slot ("和 Codex 一起工作") -->
        <div class="hidden lg:block shrink-0 w-full">
          <div id="ag-composer-slot" class="max-w-[760px] mx-auto w-full px-6 pt-1.5 pb-3.5 empty:hidden" />
        </div>
      </div>

      <CodexSummaryPanel v-if="summaryOpen" @close="summaryOpen = false" />
    </div>

    <MobileBottomNav />
  </div>
</template>
