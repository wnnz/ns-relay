<script setup lang="ts">
import { useRoute } from 'vue-router'
import { Bell, Bookmark, Compass, Search, Settings } from 'lucide-vue-next'
import { useNsAccountStore } from '@/stores/nsAccount'

const route = useRoute()
const ns = useNsAccountStore()

const items = [
  { to: '/', name: 'feed', label: '广场', icon: Compass },
  { to: '', name: 'search', label: '搜索', icon: Search, action: () => ns.openSearch() },
  { to: '/notifications', name: 'notifications', label: '通知', icon: Bell },
  { to: '/library', name: 'library', label: '收藏', icon: Bookmark },
  { to: '/settings', name: 'settings', label: '我的', icon: Settings },
]
</script>

<template>
  <nav
    class="md:hidden fixed inset-x-0 bottom-0 z-40 px-3 pt-1 safe-bottom pointer-events-none"
    aria-label="移动端主导航"
  >
    <div
      class="glass-bar pointer-events-auto mx-auto grid max-w-md grid-cols-5 items-center rounded-2xl p-1"
    >
      <template v-for="item in items" :key="item.name">
        <button
          v-if="item.action"
          type="button"
          class="relative flex min-h-[44px] flex-col items-center justify-center gap-0.5 rounded-xl text-[11px] font-medium transition-colors cursor-pointer"
          :class="
            ns.searchModalOpen
              ? 'bg-primary/14 text-primary'
              : 'text-muted-foreground hover:text-foreground'
          "
          @click="item.action()"
        >
          <component :is="item.icon" class="h-4 w-4" />
          <span class="leading-none">{{ item.label }}</span>
        </button>

        <RouterLink
          v-else
          :to="item.to"
          class="relative flex min-h-[44px] flex-col items-center justify-center gap-0.5 rounded-xl text-[11px] font-medium transition-colors"
          :class="
            route.name === item.name
              ? 'bg-primary/14 text-primary'
              : 'text-muted-foreground hover:text-foreground'
          "
        >
          <component :is="item.icon" class="h-4 w-4" />
          <span class="leading-none">{{ item.label }}</span>
          <span
            v-if="item.name === 'notifications' && ns.unreadCount > 0"
            class="absolute right-3 top-1.5 h-2 w-2 rounded-full bg-rose-500"
          />
        </RouterLink>
      </template>
    </div>
  </nav>
</template>
