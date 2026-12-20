<script setup lang="ts">
import { computed, ref } from 'vue'
import {
  ChevronDown,
  ChevronRight,
  FileCode2,
  FolderOpen,
  GitBranch,
  Orbit,
  PenSquare,
  Search,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import ThemeToggle from './ThemeToggle.vue'
import SidebarAccountFooter from './SidebarAccountFooter.vue'
import TabletNavRail from './TabletNavRail.vue'
import MobileTopBar from './MobileTopBar.vue'
import MobileBottomNav from './MobileBottomNav.vue'
import { useShellNav } from '@/composables/useShellNav'

const {
  route,
  ns,
  activeCategory,
  activeTabTitle,
  navItems,
  selectCategory,
  openSearch,
} = useShellNav()

const explorerOpen = ref(true)
const treeExpanded = ref(true)

const editorTabs = computed(() => {
  const tabs = [
    { to: '/', name: 'feed', label: `${activeCategory.value || 'all'}.feed` },
    { to: '/notifications', name: 'notifications', label: 'inbox.log' },
    { to: '/library', name: 'library', label: 'bookmarks.json' },
    { to: '/settings', name: 'settings', label: 'settings.toml' },
  ]
  if (route.name === 'post' || route.name === 'user') {
    tabs.splice(1, 0, { to: route.fullPath, name: String(route.name), label: activeTabTitle.value })
  }
  return tabs
})
</script>

<template>
  <div class="min-h-dvh flex flex-col bg-canvas">
    <MobileTopBar />

    <!-- Antigravity IDE Top Title Bar (Desktop) -->
    <header class="hidden lg:flex h-9 sticky top-0 z-30 items-center justify-between border-b border-border bg-background px-3 text-xs select-none">
      <div class="flex items-center gap-2 min-w-0">
        <RouterLink to="/" class="inline-flex items-center gap-1.5 font-semibold text-foreground">
          <span class="inline-flex h-5 w-5 items-center justify-center rounded-md bg-primary text-primary-foreground">
            <Orbit class="h-3 w-3" />
          </span>
          <span>Antigravity</span>
        </RouterLink>
        <div class="flex items-center gap-0.5 text-[11px] text-muted-foreground pl-1">
          <button type="button" class="rounded-md px-1.5 py-0.5 hover:bg-accent hover:text-foreground cursor-pointer" @click="ns.newPostOpen = true">
            File
          </button>
          <button type="button" class="rounded-md px-1.5 py-0.5 hover:bg-accent hover:text-foreground cursor-pointer" @click="explorerOpen = !explorerOpen">
            View
          </button>
          <button type="button" class="rounded-md px-1.5 py-0.5 hover:bg-accent hover:text-foreground cursor-pointer" @click="ns.commandPaletteOpen = true">
            Agent
          </button>
        </div>
      </div>

      <button
        type="button"
        class="inline-flex h-6 w-80 max-w-[38vw] items-center justify-between gap-2 rounded-md border border-border bg-muted/70 px-2.5 text-[11px] text-muted-foreground hover:border-primary/40 hover:text-foreground transition-colors cursor-pointer"
        @click="openSearch"
      >
        <span class="flex items-center gap-1.5 truncate">
          <Search class="h-3 w-3 shrink-0" />
          <span class="truncate">ns-relay — Search workspace...</span>
        </span>
        <kbd class="font-mono text-[10px] opacity-75">/</kbd>
      </button>

      <div class="flex items-center gap-1.5">
        <span class="hidden xl:inline-flex items-center gap-1 rounded-md bg-secondary px-2 py-0.5 font-mono text-[10px] text-foreground/80">
          <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
          Agent Ready
        </span>
        <ThemeToggle />
      </div>
    </header>

    <div class="flex flex-1 min-w-0">
      <!-- Far-Left IDE Activity Bar -->
      <aside class="hidden lg:flex w-12 shrink-0 flex-col items-center justify-between sticky top-9 h-[calc(100dvh-3.75rem)] border-r border-border bg-background py-2.5">
        <div class="flex flex-col items-center gap-1.5">
          <button
            type="button"
            title="New Task"
            class="inline-flex h-8 w-8 items-center justify-center rounded-lg bg-primary text-primary-foreground hover:brightness-105 cursor-pointer"
            @click="ns.newPostOpen = true"
          >
            <PenSquare class="h-4 w-4" />
          </button>
          <button
            type="button"
            title="Search Workspace (/)"
            class="inline-flex h-8 w-8 items-center justify-center rounded-lg text-muted-foreground hover:bg-accent hover:text-foreground cursor-pointer"
            @click="openSearch"
          >
            <Search class="h-4 w-4" />
          </button>

          <RouterLink
            v-for="item in navItems"
            :key="item.name"
            :to="item.to"
            :title="item.label"
            class="relative inline-flex h-8 w-8 items-center justify-center rounded-lg transition-colors"
            :class="
              route.name === item.name
                ? 'bg-accent text-primary'
                : 'text-muted-foreground hover:bg-accent/70 hover:text-foreground'
            "
          >
            <component :is="item.icon" class="h-4 w-4" />
            <span
              v-if="item.badge && ns.unreadCount > 0"
              class="absolute right-1 top-1 h-2 w-2 rounded-full bg-rose-500"
            />
          </RouterLink>
        </div>

        <Button
          variant="ghost"
          size="icon"
          class="h-8 w-8"
          :title="explorerOpen ? '隐藏资源管理器' : '显示资源管理器'"
          @click="explorerOpen = !explorerOpen"
        >
          <FolderOpen class="h-4 w-4 text-muted-foreground" />
        </Button>
      </aside>

      <!-- Collapsible IDE Explorer Tree -->
      <aside
        v-if="explorerOpen"
        class="hidden lg:flex w-[228px] shrink-0 flex-col sticky top-9 h-[calc(100dvh-3.75rem)] border-r border-border bg-secondary/35 px-2.5 py-2.5"
      >
        <p class="px-1.5 pb-2 font-mono text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
          Explorer
        </p>

        <div class="flex-1 min-h-0 overflow-y-auto no-scrollbar space-y-1">
          <button
            type="button"
            class="flex w-full items-center gap-1 rounded-md px-1 py-1 font-mono text-[11px] font-semibold text-foreground hover:bg-accent/60 cursor-pointer"
            @click="treeExpanded = !treeExpanded"
          >
            <ChevronDown v-if="treeExpanded" class="h-3.5 w-3.5 shrink-0" />
            <ChevronRight v-else class="h-3.5 w-3.5 shrink-0" />
            <span class="truncate">NS-RELAY</span>
          </button>

          <div v-if="treeExpanded" class="space-y-0.5 pl-2">
            <button
              v-for="cat in ns.categories"
              :key="cat.slug"
              type="button"
              class="flex h-7 w-full items-center justify-between gap-1.5 rounded-md px-2 text-xs transition-colors cursor-pointer"
              :class="
                activeCategory === cat.slug
                  ? 'bg-primary/14 text-primary font-medium'
                  : 'text-muted-foreground hover:bg-accent/60 hover:text-foreground'
              "
              @click="selectCategory(cat.slug)"
            >
              <span class="flex items-center gap-1.5 min-w-0">
                <FileCode2 class="h-3.5 w-3.5 shrink-0 opacity-75" />
                <span class="truncate">{{ cat.name }}</span>
              </span>
              <span class="font-mono text-[10px] opacity-60 shrink-0">.md</span>
            </button>
          </div>
        </div>

        <SidebarAccountFooter />
      </aside>

      <div class="hidden md:block lg:hidden p-3 pr-0">
        <TabletNavRail />
      </div>

      <!-- Main IDE Editor Pane -->
      <div class="flex-1 min-w-0 flex flex-col">
        <div class="hidden lg:flex h-8 items-center border-b border-border bg-secondary/35 px-1.5 gap-0.5 overflow-x-auto no-scrollbar">
          <RouterLink
            v-for="tab in editorTabs"
            :key="tab.name"
            :to="tab.to"
            class="inline-flex h-full shrink-0 items-center gap-1.5 border-r border-border/60 px-3 font-mono text-[11px] transition-colors"
            :class="
              route.name === tab.name
                ? 'border-b-2 border-b-primary bg-background font-medium text-foreground'
                : 'text-muted-foreground hover:bg-background/50 hover:text-foreground'
            "
          >
            <FileCode2
              class="h-3 w-3 shrink-0"
              :class="route.name === tab.name ? 'text-primary' : 'opacity-65'"
            />
            <span>{{ tab.label }}</span>
          </RouterLink>
        </div>

        <main class="w-full max-w-[960px] mx-auto flex-1 px-2.5 pt-1.5 pb-20 md:px-5 md:py-3.5">
          <slot />
        </main>
      </div>
    </div>

    <!-- Bottom IDE Status Bar -->
    <footer class="hidden lg:flex h-6 sticky bottom-0 z-30 items-center justify-between border-t border-border bg-background px-3 font-mono text-[10.5px] text-muted-foreground select-none">
      <div class="flex items-center gap-3">
        <span class="inline-flex items-center gap-1 text-foreground/85">
          <GitBranch class="h-3 w-3 text-primary" />
          main
        </span>
        <span>{{ activeCategory || route.name }}</span>
      </div>
      <div class="flex items-center gap-3">
        <span>UTF-8</span>
        <span>Markdown</span>
        <span v-if="ns.account.username">{{ ns.account.username }} (Lv.{{ ns.account.rank ?? 0 }})</span>
      </div>
    </footer>

    <MobileBottomNav />
  </div>
</template>
