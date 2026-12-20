<script setup lang="ts">
import { ref } from 'vue'
import {
  ArrowLeft,
  ArrowRight,
  Blocks,
  Clock,
  Folder,
  ListFilter,
  MoreVertical,
  Orbit,
  PanelLeft,
  PanelRight,
  Plus,
  Search,
  Settings,
  SlidersHorizontal,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import ThemeToggle from './ThemeToggle.vue'
import AntigravityInspector from './AntigravityInspector.vue'
import TabletNavRail from './TabletNavRail.vue'
import MobileTopBar from './MobileTopBar.vue'
import MobileBottomNav from './MobileBottomNav.vue'
import { useShellNav } from '@/composables/useShellNav'

const {
  route,
  router,
  ns,
  activeCategory,
  breadcrumbTitle,
  categoryGroups,
  selectCategory,
  openSearch,
} = useShellNav()

const sidebarOpen = ref(true)
const inspectorOpen = ref(true)
const scrollDots = [0, 1, 2, 3, 4, 5, 6, 7]
</script>

<template>
  <div class="min-h-dvh flex flex-col bg-canvas">
    <MobileTopBar />

    <!-- Antigravity 2.0 Top Window Bar (Desktop) -->
    <header class="hidden lg:flex h-10 sticky top-0 z-30 items-center justify-between bg-canvas px-2.5 select-none">
      <div class="flex items-center gap-1 min-w-0">
        <div
          class="flex items-center gap-0.5 shrink-0 transition-all duration-200"
          :class="sidebarOpen ? 'w-[234px]' : 'w-auto pr-2'"
        >
          <RouterLink
            to="/"
            class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-foreground hover:bg-secondary transition-colors"
            title="Antigravity Workspace"
          >
            <Orbit class="h-4 w-4" />
          </RouterLink>
          <Button
            variant="ghost"
            size="icon"
            class="h-7 w-7 text-muted-foreground"
            :title="sidebarOpen ? '收起侧边栏' : '展开侧边栏'"
            @click="sidebarOpen = !sidebarOpen"
          >
            <PanelLeft class="h-3.5 w-3.5" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="h-7 w-7 text-muted-foreground"
            title="后退"
            @click="router.back()"
          >
            <ArrowLeft class="h-3.5 w-3.5" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="h-7 w-7 text-muted-foreground"
            title="前进"
            @click="router.forward()"
          >
            <ArrowRight class="h-3.5 w-3.5" />
          </Button>
          <Button
            variant="ghost"
            size="icon"
            class="h-7 w-7 text-muted-foreground"
            title="搜索会话 (/)"
            @click="openSearch"
          >
            <Search class="h-3.5 w-3.5" />
          </Button>
        </div>

        <div class="flex items-center gap-1.5 min-w-0 pl-1 text-[13px]">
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

    <div class="flex flex-1 min-w-0">
      <!-- Antigravity 2.0 Left Sidebar (on soft gray window chrome) -->
      <aside
        v-if="sidebarOpen"
        class="hidden lg:flex w-[244px] shrink-0 flex-col sticky top-10 h-[calc(100dvh-2.5rem)] bg-canvas px-2.5 pb-2.5 pt-0.5 select-none"
      >
        <button
          type="button"
          class="flex h-9 w-full items-center gap-2 rounded-xl bg-secondary px-3 text-[13px] font-medium text-foreground hover:bg-accent transition-colors cursor-pointer mb-2"
          @click="ns.newPostOpen = true"
        >
          <Plus class="h-4 w-4 shrink-0" />
          <span>新建会话</span>
        </button>

        <nav class="space-y-0.5 pb-2.5">
          <RouterLink
            to="/"
            class="flex h-8 items-center gap-2.5 rounded-lg px-2.5 text-[13px] transition-colors"
            :class="
              route.name === 'feed' && (!activeCategory || activeCategory === 'all')
                ? 'bg-secondary font-medium text-foreground'
                : 'text-foreground/80 hover:bg-secondary/65'
            "
          >
            <Clock class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            <span class="truncate">自动化</span>
          </RouterLink>
          <RouterLink
            to="/notifications"
            class="flex h-8 items-center justify-between gap-2 rounded-lg px-2.5 text-[13px] transition-colors"
            :class="
              route.name === 'notifications'
                ? 'bg-secondary font-medium text-foreground'
                : 'text-foreground/80 hover:bg-secondary/65'
            "
          >
            <span class="flex items-center gap-2.5 min-w-0">
              <Blocks class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
              <span class="truncate">插件</span>
            </span>
            <span
              v-if="ns.unreadCount > 0"
              class="rounded-md bg-primary/14 px-1.5 py-0 font-mono text-[10px] font-semibold text-primary"
            >
              {{ ns.unreadCount > 99 ? '99+' : ns.unreadCount }}
            </span>
          </RouterLink>
          <RouterLink
            to="/library"
            class="flex h-8 items-center gap-2.5 rounded-lg px-2.5 text-[13px] transition-colors"
            :class="
              route.name === 'library'
                ? 'bg-secondary font-medium text-foreground'
                : 'text-foreground/80 hover:bg-secondary/65'
            "
          >
            <SlidersHorizontal class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            <span class="truncate">Powertools</span>
          </RouterLink>
        </nav>

        <!-- 项目 (板块列表) -->
        <div class="flex-1 min-h-0 overflow-y-auto no-scrollbar border-t border-border/60 pt-2.5 space-y-3">
          <div class="flex items-center justify-between px-2 text-[11px] font-medium text-muted-foreground">
            <span>项目</span>
            <ListFilter class="h-3 w-3 opacity-65" />
          </div>

          <div v-for="group in categoryGroups" :key="group.label" class="space-y-0.5">
            <p class="flex items-center gap-1.5 px-2 py-1 text-[11.5px] font-medium text-muted-foreground">
              <Folder class="h-3.5 w-3.5 shrink-0 opacity-75" />
              <span>{{ group.label }}</span>
            </p>
            <button
              v-for="cat in group.items"
              :key="cat.slug"
              type="button"
              class="flex h-8 w-full items-center justify-between gap-2 rounded-lg px-3 text-[12.5px] transition-colors cursor-pointer"
              :class="
                activeCategory === cat.slug
                  ? 'bg-secondary font-medium text-foreground'
                  : 'text-foreground/80 hover:bg-secondary/60'
              "
              @click="selectCategory(cat.slug)"
            >
              <span class="truncate">{{ cat.name }}</span>
              <span class="font-mono text-[10.5px] text-muted-foreground/80 shrink-0">
                {{ activeCategory === cat.slug ? 'now' : cat.slug }}
              </span>
            </button>
          </div>
        </div>

        <div class="pt-2 border-t border-border/60">
          <RouterLink
            to="/settings"
            class="flex h-8 items-center gap-2 rounded-lg px-2 text-[12.5px] transition-colors"
            :class="
              route.name === 'settings'
                ? 'bg-secondary font-medium text-foreground'
                : 'text-muted-foreground hover:bg-secondary/65 hover:text-foreground'
            "
          >
            <Settings class="h-3.5 w-3.5 shrink-0" />
            <span>设置</span>
          </RouterLink>
        </div>
      </aside>

      <!-- Tablet Rail -->
      <div class="hidden md:block lg:hidden p-3 pr-0">
        <TabletNavRail />
      </div>

      <!-- Large Pure-White Rounded Antigravity Center Canvas -->
      <div
        class="flex-1 min-w-0 flex lg:mr-2 lg:mb-2 lg:rounded-2xl lg:border lg:border-border lg:bg-background"
        :class="sidebarOpen ? '' : 'lg:ml-2'"
      >
        <!-- Subtle Left Scroll Marker Rail -->
        <div
          class="hidden xl:flex w-6 shrink-0 flex-col items-center pt-20 gap-2.5 select-none pointer-events-none"
          aria-hidden="true"
        >
          <span
            v-for="dot in scrollDots"
            :key="dot"
            class="h-1.5 w-1.5 rounded-full"
            :class="dot === 5 ? 'bg-foreground/75' : 'bg-border'"
          />
        </div>

        <main class="min-w-0 flex-1 max-w-[820px] mx-auto w-full min-h-[calc(100dvh-3.25rem)] flex flex-col px-2.5 pt-1.5 pb-20 md:px-6 md:pt-4 md:pb-3">
          <slot />
        </main>

        <AntigravityInspector v-if="inspectorOpen" />
      </div>
    </div>

    <MobileBottomNav />
  </div>
</template>
