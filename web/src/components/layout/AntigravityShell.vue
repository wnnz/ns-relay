<script setup lang="ts">
import { nextTick, ref, watch } from 'vue'
import {
  ArrowLeft,
  ArrowRight,
  MoreVertical,
  Orbit,
  PanelLeft,
  PanelRight,
  Search,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import ThemeToggle from './ThemeToggle.vue'
import AntigravitySidebar from './AntigravitySidebar.vue'
import AntigravityInspector from './AntigravityInspector.vue'
import TabletNavRail from './TabletNavRail.vue'
import MobileTopBar from './MobileTopBar.vue'
import MobileBottomNav from './MobileBottomNav.vue'
import { useShellNav } from '@/composables/useShellNav'

const { route, router, ns, breadcrumbTitle, openSearch } = useShellNav()

const sidebarOpen = ref(true)
const inspectorOpen = ref(true)
const scrollDots = [0, 1, 2, 3, 4, 5, 6, 7]
const activeDot = ref(0)
const scrollPaneRef = ref<HTMLElement | null>(null)
const savedScroll = new Map<string, number>()

function updateActiveDot() {
  const el = scrollPaneRef.value
  if (!el) return
  const max = el.scrollHeight - el.clientHeight
  if (max <= 8) {
    activeDot.value = 0
    return
  }
  const ratio = Math.min(1, Math.max(0, el.scrollTop / max))
  activeDot.value = Math.min(7, Math.round(ratio * 7))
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
    updateActiveDot()
  },
)
</script>

<template>
  <div class="min-h-dvh lg:h-dvh lg:overflow-hidden flex flex-col bg-canvas">
    <MobileTopBar />

    <!-- Antigravity 2.0 Top Window Bar (Desktop, measured 46px) -->
    <header class="hidden lg:flex h-[46px] sticky top-0 z-30 shrink-0 items-center justify-between bg-canvas px-3 select-none">
      <div class="flex items-center gap-1 min-w-0">
        <div
          class="flex items-center gap-1.5 shrink-0 transition-all duration-200"
          :class="sidebarOpen ? 'w-[258px]' : 'w-auto pr-2'"
        >
          <RouterLink
            to="/"
            class="inline-flex h-8 w-8 items-center justify-center rounded-lg text-foreground hover:bg-secondary transition-colors"
            title="Antigravity Workspace"
          >
            <Orbit class="h-4 w-4" />
          </RouterLink>
          <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8 text-muted-foreground"
            :title="sidebarOpen ? '收起侧边栏' : '展开侧边栏'"
            @click="sidebarOpen = !sidebarOpen"
          >
            <PanelLeft class="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8 text-muted-foreground"
            title="后退"
            @click="router.back()"
          >
            <ArrowLeft class="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8 text-muted-foreground"
            title="前进"
            @click="router.forward()"
          >
            <ArrowRight class="h-4 w-4" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="h-8 w-8 text-muted-foreground"
            title="搜索会话 (/)"
            @click="openSearch"
          >
            <Search class="h-4 w-4" />
          </Button>
        </div>

        <div class="flex items-center gap-2 min-w-0 pl-1 text-[13.5px]">
          <RouterLink to="/" class="text-muted-foreground hover:text-foreground transition-colors shrink-0">
            NSRelay
          </RouterLink>
          <span class="text-muted-foreground/55">/</span>
          <span class="font-medium text-foreground truncate">{{ breadcrumbTitle }}</span>
        </div>
      </div>

      <div class="flex items-center gap-0.5 shrink-0">
        <Button
          variant="ghost"
          size="icon"
          class="h-7 w-7 text-muted-foreground"
          title="快捷命令 (Ctrl+K)"
          @click="ns.commandPaletteOpen = true"
        >
          <MoreVertical class="h-3.5 w-3.5" />
        </Button>
        <Button
          variant="ghost"
          size="icon"
          class="hidden xl:inline-flex h-7 w-7"
          :class="inspectorOpen ? 'bg-secondary text-foreground' : 'text-muted-foreground'"
          :title="inspectorOpen ? '隐藏右侧概览面板' : '显示右侧概览面板'"
          @click="inspectorOpen = !inspectorOpen"
        >
          <PanelRight class="h-3.5 w-3.5" />
        </Button>
        <ThemeToggle />
      </div>
    </header>

    <div class="flex flex-1 min-w-0 lg:min-h-0 lg:overflow-hidden">
      <AntigravitySidebar v-if="sidebarOpen" />

      <div class="hidden md:block lg:hidden p-3 pr-0">
        <TabletNavRail />
      </div>

      <!-- Large Pure-White Rounded Antigravity Center Canvas -->
      <div
        class="relative flex-1 min-w-0 flex lg:h-[calc(100%-0.5rem)] lg:mr-2 lg:mb-2 lg:rounded-2xl lg:border lg:border-border/80 lg:bg-background lg:overflow-hidden"
        :class="sidebarOpen ? '' : 'lg:ml-2'"
      >
        <div
          class="hidden xl:flex w-6 shrink-0 flex-col items-center pt-20 gap-2.5 select-none pointer-events-none"
          aria-hidden="true"
        >
          <span
            v-for="dot in scrollDots"
            :key="dot"
            class="h-1.5 w-1.5 rounded-full transition-colors"
            :class="dot === activeDot ? 'bg-foreground/75' : 'bg-border'"
          />
        </div>

        <div class="min-w-0 flex-1 flex flex-col lg:h-full lg:overflow-hidden">
          <div class="hidden lg:block shrink-0 w-full" :class="inspectorOpen ? 'xl:pr-[324px]' : ''">
            <div id="ag-topbar-slot" class="max-w-[780px] mx-auto w-full px-6 pt-3 pb-1 empty:hidden" />
          </div>

          <div
            id="ag-scroll-pane"
            ref="scrollPaneRef"
            class="min-w-0 flex-1 lg:min-h-0 lg:overflow-y-auto ag-thin-scroll"
            @scroll.passive="updateActiveDot"
          >
            <div :class="inspectorOpen ? 'xl:pr-[324px]' : ''">
              <main class="max-w-[780px] mx-auto w-full px-2.5 pt-1.5 pb-20 md:px-6 md:pt-3 md:pb-6">
                <slot />
              </main>
            </div>
          </div>

          <div class="hidden lg:block shrink-0 w-full" :class="inspectorOpen ? 'xl:pr-[324px]' : ''">
            <div id="ag-composer-slot" class="max-w-[780px] mx-auto w-full px-6 pt-1.5 pb-3 empty:hidden" />
          </div>
        </div>

        <AntigravityInspector v-if="inspectorOpen" />
      </div>
    </div>

    <MobileBottomNav />
  </div>
</template>
