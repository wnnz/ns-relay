<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Bell,
  Bookmark,
  Command,
  Compass,
  PenSquare,
  Search,
  Settings,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import BrandMark from './BrandMark.vue'
import ThemeToggle from './ThemeToggle.vue'
import SidebarAccountFooter from './SidebarAccountFooter.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

const route = useRoute()
const router = useRouter()
const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const skinMeta = computed(() => getSkinMeta(prefs.skin))

const activeCategory = computed(() =>
  route.name === 'feed' ? String(route.query.category || 'all') : '',
)

const navItems = computed(() => [
  { to: '/', name: 'feed', label: skinMeta.value.nav.feed, icon: Compass },
  { to: '/notifications', name: 'notifications', label: skinMeta.value.nav.notifications, icon: Bell, badge: true },
  { to: '/library', name: 'library', label: skinMeta.value.nav.library, icon: Bookmark },
  { to: '/settings', name: 'settings', label: skinMeta.value.nav.settings, icon: Settings },
])

function selectCategory(slug: string) {
  void router.push({ path: '/', query: slug === 'all' ? {} : { category: slug } })
}
</script>

<template>
  <aside
    class="hidden lg:flex lg:w-60 xl:w-64 shrink-0 flex-col sticky top-3 h-[calc(100dvh-1.5rem)] glass-bar rounded-2xl p-3"
  >
    <div class="flex items-center justify-between px-0.5 pb-2.5">
      <RouterLink to="/" class="flex items-center gap-2.5 group">
        <BrandMark size="md" />
        <div>
          <p class="text-sm font-semibold tracking-tight text-foreground leading-tight">{{ skinMeta.brandName }}</p>
          <p class="text-[10px] text-muted-foreground">{{ skinMeta.brandSub }}</p>
        </div>
      </RouterLink>
      <div class="flex items-center gap-0.5">
        <Button
          variant="ghost"
          size="icon"
          class="h-8 w-8"
          title="快捷命令面板 (Ctrl+K)"
          aria-label="打开快捷命令面板"
          @click="ns.commandPaletteOpen = true"
        >
          <Command class="h-3.5 w-3.5 text-muted-foreground" />
        </Button>
        <ThemeToggle />
      </div>
    </div>

    <Button size="md" class="w-full mb-2.5 shadow-sm" @click="ns.newPostOpen = true">
      <PenSquare class="h-3.5 w-3.5" />
      {{ skinMeta.ctaLabel }}
    </Button>

    <nav class="space-y-1">
      <RouterLink
        :to="activeCategory && activeCategory !== 'all' ? { path: '/search', query: { category: activeCategory } } : '/search'"
        class="flex h-9 w-full items-center justify-between gap-2 rounded-xl px-2.5 text-[13px] font-medium transition-colors"
        :class="
          route.name === 'search'
            ? 'bg-primary/14 text-primary'
            : 'text-foreground/80 hover:bg-accent/70 hover:text-foreground'
        "
      >
        <span class="flex items-center gap-2 min-w-0">
          <Search class="h-3.5 w-3.5 shrink-0" />
          <span class="truncate">{{ skinMeta.nav.search }}</span>
        </span>
        <kbd class="rounded-md border border-border/70 bg-background/60 px-1.5 py-0.5 font-mono text-[10px] text-muted-foreground">/</kbd>
      </RouterLink>

      <RouterLink
        v-for="item in navItems"
        :key="item.name"
        :to="item.to"
        class="flex h-9 items-center justify-between gap-2 rounded-xl px-2.5 text-[13px] font-medium transition-colors"
        :class="
          route.name === item.name && (!activeCategory || activeCategory === 'all')
            ? 'bg-primary/14 text-primary'
            : 'text-foreground/80 hover:bg-accent/70 hover:text-foreground'
        "
      >
        <span class="flex items-center gap-2 min-w-0">
          <component :is="item.icon" class="h-3.5 w-3.5 shrink-0" />
          <span class="truncate">{{ item.label }}</span>
        </span>
        <span
          v-if="item.badge && ns.unreadCount > 0"
          class="inline-flex h-4 min-w-4 items-center justify-center rounded-md bg-rose-500 px-1 font-mono text-[10px] font-semibold text-white"
        >
          {{ ns.unreadCount > 99 ? '99+' : ns.unreadCount }}
        </span>
      </RouterLink>
    </nav>

    <div class="mt-2.5 pt-2.5 border-t border-border/60 flex-1 min-h-0 overflow-y-auto no-scrollbar">
      <p class="px-1.5 pb-2 text-[11px] font-semibold uppercase tracking-wider text-muted-foreground">
        {{ skinMeta.sectionTitle }}
      </p>
      <div class="grid grid-cols-2 gap-1.5 px-0.5">
        <button
          v-for="cat in ns.categories"
          :key="cat.slug"
          type="button"
          class="flex h-9 items-center justify-center rounded-xl border px-3 text-[13px] font-medium transition-[color,background-color,border-color,box-shadow] duration-150 cursor-pointer truncate"
          :class="
            activeCategory === cat.slug
              ? 'bg-primary text-primary-foreground border-transparent shadow-sm shadow-sky-500/20'
              : 'bg-background/45 border-border/55 text-foreground/85 hover:bg-accent/80 hover:border-primary/30 hover:text-foreground'
          "
          @click="selectCategory(cat.slug)"
        >
          {{ cat.name }}
        </button>
      </div>
    </div>

    <SidebarAccountFooter />
  </aside>
</template>
