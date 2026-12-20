<script setup lang="ts">
import { Command, Folder, PanelLeft, Plus, Search, Sparkles } from 'lucide-vue-next'
import { ref } from 'vue'
import Button from '@/components/ui/Button.vue'
import ThemeToggle from './ThemeToggle.vue'
import SidebarAccountFooter from './SidebarAccountFooter.vue'
import TabletNavRail from './TabletNavRail.vue'
import MobileTopBar from './MobileTopBar.vue'
import MobileBottomNav from './MobileBottomNav.vue'
import { useShellNav } from '@/composables/useShellNav'

const { route, ns, skinMeta, activeCategory, activeCategoryName, navItems, selectCategory, openSearch } = useShellNav()
const sidebarCollapsed = ref(false)
</script>

<template>
  <div class="min-h-dvh flex flex-col bg-canvas">
    <MobileTopBar />

    <div class="flex flex-1 min-w-0">
      <!-- Warm Claude Desktop Collapsible Left Sidebar -->
      <aside
        class="hidden lg:flex shrink-0 flex-col sticky top-0 h-dvh border-r border-border bg-secondary/55 transition-all duration-200"
        :class="sidebarCollapsed ? 'w-14 px-2 py-3 items-center' : 'w-[260px] px-3 py-3'"
      >
        <div
          class="flex items-center gap-2 pb-3 w-full"
          :class="sidebarCollapsed ? 'flex-col' : 'justify-between'"
        >
          <RouterLink v-if="!sidebarCollapsed" to="/" class="flex items-center gap-2 min-w-0">
            <span class="inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg bg-primary text-primary-foreground">
              <Sparkles class="h-3.5 w-3.5" />
            </span>
            <span class="font-serif text-base font-semibold tracking-tight text-foreground truncate">
              Claude
            </span>
          </RouterLink>
          <div class="flex items-center gap-0.5" :class="sidebarCollapsed ? 'flex-col' : ''">
            <Button
              variant="ghost"
              size="icon"
              class="h-7 w-7"
              :title="sidebarCollapsed ? '展开侧边栏' : '收起侧边栏'"
              @click="sidebarCollapsed = !sidebarCollapsed"
            >
              <PanelLeft class="h-3.5 w-3.5 text-muted-foreground" />
            </Button>
            <ThemeToggle />
          </div>
        </div>

        <Button
          :size="sidebarCollapsed ? 'icon' : 'md'"
          class="mb-2.5"
          :class="sidebarCollapsed ? 'h-9 w-9' : 'w-full justify-start px-3'"
          :title="skinMeta.ctaLabel"
          @click="ns.newPostOpen = true"
        >
          <Plus class="h-4 w-4 shrink-0" />
          <span v-if="!sidebarCollapsed">{{ skinMeta.ctaLabel }}</span>
        </Button>

        <nav class="space-y-0.5 w-full">
          <button
            type="button"
            class="flex h-8 w-full items-center gap-2 rounded-lg px-2 text-xs font-medium text-muted-foreground hover:bg-accent hover:text-foreground transition-colors cursor-pointer"
            :class="sidebarCollapsed ? 'justify-center' : 'justify-between'"
            :title="skinMeta.nav.search"
            @click="openSearch"
          >
            <span class="flex items-center gap-2 min-w-0">
              <Search class="h-3.5 w-3.5 shrink-0" />
              <span v-if="!sidebarCollapsed" class="truncate">{{ skinMeta.nav.search }}</span>
            </span>
            <kbd v-if="!sidebarCollapsed" class="rounded-md border border-border px-1.5 py-0.5 font-mono text-[10px]">/</kbd>
          </button>

          <RouterLink
            v-for="item in navItems"
            :key="item.name"
            :to="item.to"
            :title="item.label"
            class="flex h-8 items-center gap-2 rounded-lg px-2 text-xs font-medium transition-colors"
            :class="[
              sidebarCollapsed ? 'justify-center' : 'justify-between',
              route.name === item.name && (!activeCategory || activeCategory === 'all')
                ? 'bg-accent text-primary font-semibold'
                : 'text-muted-foreground hover:bg-accent/60 hover:text-foreground',
            ]"
          >
            <span class="flex items-center gap-2 min-w-0">
              <component :is="item.icon" class="h-3.5 w-3.5 shrink-0" />
              <span v-if="!sidebarCollapsed" class="truncate">{{ item.label }}</span>
            </span>
            <span
              v-if="!sidebarCollapsed && item.badge && ns.unreadCount > 0"
              class="inline-flex h-4 min-w-4 items-center justify-center rounded-md bg-primary px-1 font-mono text-[10px] font-semibold text-primary-foreground"
            >
              {{ ns.unreadCount > 99 ? '99+' : ns.unreadCount }}
            </span>
          </RouterLink>
        </nav>

        <div
          v-if="!sidebarCollapsed"
          class="mt-3 pt-3 border-t border-border flex-1 min-h-0 overflow-y-auto no-scrollbar w-full"
        >
          <p class="px-2 pb-1.5 text-[10.5px] font-semibold uppercase tracking-wider text-muted-foreground">
            Projects
          </p>
          <div class="space-y-0.5">
            <button
              v-for="cat in ns.categories"
              :key="cat.slug"
              type="button"
              class="flex h-8 w-full items-center gap-2 rounded-lg px-2 text-xs transition-colors cursor-pointer"
              :class="
                activeCategory === cat.slug
                  ? 'bg-accent text-primary font-semibold'
                  : 'text-muted-foreground hover:bg-accent/55 hover:text-foreground'
              "
              @click="selectCategory(cat.slug)"
            >
              <Folder class="h-3.5 w-3.5 shrink-0 opacity-70" />
              <span class="truncate">{{ cat.name }}</span>
            </button>
          </div>
        </div>

        <SidebarAccountFooter v-if="!sidebarCollapsed" class="w-full" />
      </aside>

      <div class="hidden md:block lg:hidden p-3 pr-0">
        <TabletNavRail />
      </div>

      <!-- Centered Warm Editorial Claude Column -->
      <div class="flex-1 min-w-0 flex flex-col">
        <header class="hidden lg:flex h-11 sticky top-0 z-30 items-center justify-between px-6 border-b border-border/70 bg-canvas/95">
          <div class="flex items-center gap-2 text-xs text-muted-foreground min-w-0">
            <span class="font-medium text-foreground">Claude Sonnet 4</span>
            <span class="opacity-50">/</span>
            <span class="truncate">{{ activeCategory ? activeCategoryName : 'Workspace' }}</span>
          </div>
          <Button variant="ghost" size="sm" class="text-xs text-muted-foreground" @click="ns.commandPaletteOpen = true">
            <Command class="h-3.5 w-3.5" />
            <span>Quick Switch</span>
          </Button>
        </header>

        <main class="w-full max-w-[820px] mx-auto flex-1 px-2.5 pt-1.5 pb-20 md:px-6 md:py-5">
          <slot />
        </main>
      </div>
    </div>

    <MobileBottomNav />
  </div>
</template>
