<script setup lang="ts">
import { computed } from 'vue'
import { useRoute } from 'vue-router'
import {
  Bell,
  Bookmark,
  Compass,
  PenSquare,
  Search,
  Settings,
  User,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import BrandMark from './BrandMark.vue'
import ThemeToggle from './ThemeToggle.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

const route = useRoute()
const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const skinMeta = computed(() => getSkinMeta(prefs.skin))

const navItems = [
  { to: '/', name: 'feed', label: '广场', icon: Compass },
  { to: '/notifications', name: 'notifications', label: '通知', icon: Bell },
  { to: '/library', name: 'library', label: '收藏', icon: Bookmark },
  { to: '/settings', name: 'settings', label: '设置', icon: Settings },
]
</script>

<template>
  <aside
    class="hidden md:flex lg:hidden w-[68px] shrink-0 flex-col items-center sticky top-3 h-[calc(100dvh-1.5rem)] glass-bar rounded-2xl py-3 px-1.5 gap-2.5"
  >
    <RouterLink to="/" :title="skinMeta.brandName">
      <BrandMark size="lg" />
    </RouterLink>

    <Button
      size="icon"
      class="h-10 w-10 rounded-2xl shadow-sm"
      title="发布新主题"
      aria-label="发布新主题"
      @click="ns.newPostOpen = true"
    >
      <PenSquare class="h-4 w-4" />
    </Button>

    <nav class="flex-1 flex flex-col items-center gap-1.5 pt-2">
      <button
        type="button"
        title="搜索"
        class="relative flex flex-col items-center justify-center w-13 h-12 rounded-xl text-[11px] font-medium text-muted-foreground hover:bg-accent/70 hover:text-foreground transition-colors cursor-pointer"
        @click="ns.openSearch()"
      >
        <Search class="h-4 w-4 mb-0.5" />
        <span>搜索</span>
      </button>
      <RouterLink
        v-for="item in navItems"
        :key="item.name"
        :to="item.to"
        :title="item.label"
        class="relative flex flex-col items-center justify-center w-13 h-12 rounded-xl text-[11px] font-medium transition-colors"
        :class="
          route.name === item.name
            ? 'bg-primary/15 text-primary'
            : 'text-muted-foreground hover:bg-accent/70 hover:text-foreground'
        "
      >
        <component :is="item.icon" class="h-4 w-4 mb-0.5" />
        <span>{{ item.label }}</span>
        <span
          v-if="item.name === 'notifications' && ns.unreadCount > 0"
          class="absolute right-2 top-1.5 h-2 w-2 rounded-full bg-rose-500"
        />
      </RouterLink>
      <RouterLink
        v-if="ns.account.uid"
        :to="`/user/${ns.account.uid}`"
        title="我的主页（主题与评论）"
        class="relative flex flex-col items-center justify-center w-13 h-12 rounded-xl text-[11px] font-medium transition-colors"
        :class="
          route.name === 'user' && Number(route.params.uid) === ns.account.uid
            ? 'bg-primary/15 text-primary'
            : 'text-muted-foreground hover:bg-accent/70 hover:text-foreground'
        "
      >
        <User class="h-4 w-4 mb-0.5" />
        <span>主页</span>
      </RouterLink>
    </nav>

    <ThemeToggle />
  </aside>
</template>
