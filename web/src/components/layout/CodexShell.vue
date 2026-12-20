<script setup lang="ts">
import { Command, GitBranch, Hash, Plus, Search, Terminal } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import ThemeToggle from './ThemeToggle.vue'
import SidebarAccountFooter from './SidebarAccountFooter.vue'
import TabletNavRail from './TabletNavRail.vue'
import MobileTopBar from './MobileTopBar.vue'
import MobileBottomNav from './MobileBottomNav.vue'
import { useShellNav } from '@/composables/useShellNav'

const { route, ns, skinMeta, activeCategory, activeCategoryName, navItems, selectCategory, openSearch } = useShellNav()
</script>

<template>
  <div class="min-h-dvh flex flex-col bg-canvas">
    <MobileTopBar />

    <div class="flex flex-1 min-w-0">
      <!-- Flush Codex Desktop Left Sidebar -->
      <aside class="hidden lg:flex w-[256px] shrink-0 flex-col sticky top-0 h-dvh border-r border-border bg-background px-3 py-3">
        <div class="flex items-center justify-between gap-2 pb-3">
          <RouterLink to="/" class="flex items-center gap-2 min-w-0">
            <span class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground">
              <Terminal class="h-3.5 w-3.5" />
            </span>
            <div class="min-w-0">
              <p class="text-[13px] font-semibold leading-tight text-foreground truncate">Codex</p>
              <p class="font-mono text-[10px] text-muted-foreground truncate">ns-relay · main</p>
            </div>
          </RouterLink>
          <div class="flex items-center gap-0.5">
            <Button variant="ghost" size="icon" class="h-7 w-7" title="Command Palette (Ctrl+K)" @click="ns.commandPaletteOpen = true">
              <Command class="h-3.5 w-3.5 text-muted-foreground" />
            </Button>
            <ThemeToggle />
          </div>
        </div>

        <Button size="md" class="w-full justify-start px-3 mb-2.5 font-medium" @click="ns.newPostOpen = true">
          <Plus class="h-4 w-4" />
          <span>{{ skinMeta.ctaLabel }}</span>
        </Button>

        <nav class="space-y-0.5">
          <button
            type="button"
            class="flex h-8 w-full items-center justify-between gap-2 rounded-lg px-2.5 text-xs font-medium text-muted-foreground hover:bg-accent hover:text-foreground transition-colors cursor-pointer"
            @click="openSearch"
          >
            <span class="flex items-center gap-2 min-w-0">
              <Search class="h-3.5 w-3.5 shrink-0" />
              <span class="truncate">{{ skinMeta.nav.search }}</span>
            </span>
            <kbd class="rounded-md border border-border px-1.5 py-0.5 font-mono text-[10px]">/</kbd>
          </button>

          <RouterLink
            v-for="item in navItems"
            :key="item.name"
            :to="item.to"
            class="flex h-8 items-center justify-between gap-2 rounded-lg px-2.5 text-xs font-medium transition-colors"
            :class="
              route.name === item.name && (!activeCategory || activeCategory === 'all')
                ? 'bg-accent text-foreground font-semibold'
                : 'text-muted-foreground hover:bg-accent/70 hover:text-foreground'
            "
          >
            <span class="flex items-center gap-2 min-w-0">
              <component :is="item.icon" class="h-3.5 w-3.5 shrink-0" />
              <span class="truncate">{{ item.label }}</span>
            </span>
            <span
              v-if="item.badge && ns.unreadCount > 0"
              class="inline-flex h-4 min-w-4 items-center justify-center rounded-md bg-primary px-1 font-mono text-[10px] font-semibold text-primary-foreground"
            >
              {{ ns.unreadCount > 99 ? '99+' : ns.unreadCount }}
            </span>
          </RouterLink>
        </nav>

        <div class="mt-3 pt-3 border-t border-border flex-1 min-h-0 overflow-y-auto no-scrollbar">
          <p class="px-2 pb-1.5 font-mono text-[10px] font-semibold uppercase tracking-wider text-muted-foreground">
            Workspaces
          </p>
          <div class="space-y-0.5">
            <button
              v-for="cat in ns.categories"
              :key="cat.slug"
              type="button"
              class="flex h-8 w-full items-center justify-between gap-2 rounded-lg px-2 text-xs transition-colors cursor-pointer"
              :class="
                activeCategory === cat.slug
                  ? 'bg-accent text-foreground font-semibold'
                  : 'text-muted-foreground hover:bg-accent/60 hover:text-foreground'
              "
              @click="selectCategory(cat.slug)"
            >
              <span class="flex items-center gap-2 min-w-0">
                <Hash class="h-3 w-3 shrink-0 opacity-65" />
                <span class="truncate">{{ cat.name }}</span>
              </span>
              <span class="font-mono text-[10px] opacity-60 shrink-0">{{ cat.slug }}</span>
            </button>
          </div>
        </div>

        <SidebarAccountFooter />
      </aside>

      <!-- Tablet Rail -->
      <div class="hidden md:block lg:hidden p-3 pr-0">
        <TabletNavRail />
      </div>

      <!-- Main Codex Workspace Column -->
      <div class="flex-1 min-w-0 flex flex-col">
        <header class="hidden lg:flex h-11 sticky top-0 z-30 items-center justify-between border-b border-border bg-background/95 px-5">
          <div class="flex items-center gap-2.5 min-w-0 text-xs">
            <span class="font-mono font-semibold text-foreground">codex</span>
            <span class="text-muted-foreground">/</span>
            <span class="font-mono text-muted-foreground truncate">{{ activeCategoryName }}</span>
            <span class="inline-flex items-center gap-1 rounded-md border border-border bg-secondary px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">
              <GitBranch class="h-2.5 w-2.5" />
              main
            </span>
          </div>
          <div class="flex items-center gap-2">
            <button
              type="button"
              class="inline-flex h-7 items-center gap-2 rounded-lg border border-border bg-muted/60 px-2.5 font-mono text-[11px] text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
              @click="openSearch"
            >
              <Search class="h-3 w-3" />
              <span>Filter threads...</span>
              <kbd class="rounded-md bg-background px-1 text-[10px]">/</kbd>
            </button>
            <span class="inline-flex items-center gap-1.5 rounded-md bg-secondary px-2 py-0.5 font-mono text-[10.5px] text-foreground/80">
              <span class="h-1.5 w-1.5 rounded-full bg-emerald-500" />
              gpt-5-codex
            </span>
          </div>
        </header>

        <main class="w-full max-w-[920px] mx-auto flex-1 px-2.5 pt-1.5 pb-20 md:px-5 md:py-4">
          <slot />
        </main>
      </div>
    </div>

    <MobileBottomNav />
  </div>
</template>
