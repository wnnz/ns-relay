<script setup lang="ts">
import { Blocks, Clock, Folder, ListFilter, Plus, Settings, SlidersHorizontal } from 'lucide-vue-next'
import { useShellNav } from '@/composables/useShellNav'

const { route, ns, activeCategory, selectCategory } = useShellNav()
</script>

<template>
  <aside
    class="hidden lg:flex w-[244px] shrink-0 flex-col h-full bg-canvas px-2.5 pb-2.5 pt-0.5 select-none"
  >
    <button
      type="button"
      class="flex h-8 w-full items-center gap-2 rounded-lg bg-secondary px-2.5 text-[13px] font-normal text-foreground hover:bg-accent transition-colors cursor-pointer mb-1.5"
      @click="ns.newPostOpen = true"
    >
      <Plus class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
      <span>新建会话</span>
    </button>

    <nav class="space-y-0.5 pb-2.5">
      <RouterLink
        to="/"
        class="flex h-7 items-center gap-2 rounded-lg px-2 text-[13px] transition-colors"
        :class="
          route.name === 'feed' && (!activeCategory || activeCategory === 'all')
            ? 'bg-secondary text-foreground'
            : 'text-foreground/85 hover:bg-secondary/65'
        "
      >
        <Clock class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">自动化</span>
      </RouterLink>
      <RouterLink
        to="/notifications"
        class="flex h-7 items-center justify-between gap-2 rounded-lg px-2 text-[13px] transition-colors"
        :class="
          route.name === 'notifications'
            ? 'bg-secondary text-foreground'
            : 'text-foreground/85 hover:bg-secondary/65'
        "
      >
        <span class="flex items-center gap-2 min-w-0">
          <Blocks class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
          <span class="truncate">插件</span>
        </span>
        <span
          v-if="ns.unreadCount > 0"
          class="rounded-md bg-primary/14 px-1.5 py-0 text-[10.5px] font-medium text-primary"
        >
          {{ ns.unreadCount > 99 ? '99+' : ns.unreadCount }}
        </span>
      </RouterLink>
      <RouterLink
        to="/library"
        class="flex h-7 items-center gap-2 rounded-lg px-2 text-[13px] transition-colors"
        :class="
          route.name === 'library'
            ? 'bg-secondary text-foreground'
            : 'text-foreground/85 hover:bg-secondary/65'
        "
      >
        <SlidersHorizontal class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">Powertools</span>
      </RouterLink>
    </nav>

    <div class="flex-1 min-h-0 overflow-y-auto no-scrollbar border-t border-border/60 pt-2">
      <div class="flex items-center justify-between px-2 pb-1 text-[11px] text-muted-foreground">
        <span>项目</span>
        <ListFilter class="h-3 w-3 opacity-65" />
      </div>

      <p class="flex h-7 items-center gap-2 px-2 text-[12.5px] text-muted-foreground">
        <Folder class="h-3.5 w-3.5 shrink-0 opacity-80" />
        <span>NSRelay</span>
      </p>

      <div class="space-y-[1px] pl-3.5">
        <button
          v-for="cat in ns.categories"
          :key="cat.slug"
          type="button"
          class="flex h-[29px] w-full items-center justify-between gap-2 rounded-lg px-2.5 text-[13px] font-normal transition-colors cursor-pointer"
          :class="
            activeCategory === cat.slug
              ? 'bg-secondary border border-border/60 text-foreground'
              : 'text-foreground/85 hover:bg-secondary/65'
          "
          @click="selectCategory(cat.slug)"
        >
          <span class="truncate">{{ cat.name }}</span>
          <span class="text-[11.5px] text-muted-foreground/80 shrink-0">
            {{ activeCategory === cat.slug ? 'now' : cat.slug }}
          </span>
        </button>
      </div>
    </div>

    <div class="pt-2 border-t border-border/60">
      <RouterLink
        to="/settings"
        class="flex h-7 items-center gap-2 rounded-lg px-2 text-[12.5px] transition-colors"
        :class="
          route.name === 'settings'
            ? 'bg-secondary text-foreground'
            : 'text-muted-foreground hover:bg-secondary/65 hover:text-foreground'
        "
      >
        <Settings class="h-3.5 w-3.5 shrink-0" />
        <span>设置</span>
      </RouterLink>
    </div>
  </aside>
</template>
