<script setup lang="ts">
import {
  ArrowDownCircle,
  ChevronDown,
  CircleDot,
  Clock,
  Coins,
  Compass,
  FileDiff,
  LayoutGrid,
  Search,
  Sparkles,
  SquarePen,
  User,
} from 'lucide-vue-next'
import { CODEX_BOARD_TITLES } from '@/lib/skins'
import { useShellNav } from '@/composables/useShellNav'

const { route, ns, activeCategory, selectCategory, openSearch } = useShellNav()

function taskLabel(slug: string, fallback: string): string {
  return CODEX_BOARD_TITLES[slug] ?? fallback
}
</script>

<template>
  <aside
    class="codex-sidebar-surface hidden lg:flex w-[238px] shrink-0 flex-col h-full border-r border-border select-none"
  >
    <!-- Codex Brand Header -->
    <div class="flex h-[42px] shrink-0 items-center justify-between px-3.5">
      <RouterLink
        to="/"
        class="inline-flex items-center gap-1 text-[14px] font-semibold tracking-tight text-foreground hover:opacity-85 transition-opacity"
      >
        <span>Codex</span>
        <ChevronDown class="h-3.5 w-3.5 text-muted-foreground" />
      </RouterLink>

      <button
        type="button"
        class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
        title="搜索工作区 (/)"
        @click="openSearch"
      >
        <Search class="h-3.5 w-3.5" />
      </button>
    </div>

    <!-- Primary 7 Codex Nav Items -->
    <nav class="px-2 pb-2.5 space-y-0.5 text-[13px]">
      <button
        type="button"
        class="flex h-[31px] w-full items-center gap-2.5 rounded-lg px-2.5 text-foreground/90 hover:bg-secondary/75 transition-colors cursor-pointer"
        @click="ns.newPostOpen = true"
      >
        <SquarePen class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">新聊天</span>
      </button>

      <RouterLink
        to="/"
        class="flex h-[31px] items-center gap-2.5 rounded-lg px-2.5 transition-colors"
        :class="
          route.name === 'feed' && activeCategory === 'all'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/90 hover:bg-secondary/75'
        "
      >
        <Clock class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">自动化</span>
      </RouterLink>

      <RouterLink
        to="/library"
        class="flex h-[31px] items-center gap-2.5 rounded-lg px-2.5 transition-colors"
        :class="
          route.name === 'library'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/90 hover:bg-secondary/75'
        "
      >
        <Compass class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">资料空间</span>
      </RouterLink>

      <RouterLink
        to="/search"
        class="flex h-[31px] items-center gap-2.5 rounded-lg px-2.5 transition-colors"
        :class="
          route.name === 'search'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/90 hover:bg-secondary/75'
        "
      >
        <FileDiff class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">代码审查</span>
      </RouterLink>

      <RouterLink
        to="/notifications"
        class="flex h-[31px] items-center justify-between gap-2 rounded-lg px-2.5 transition-colors"
        :class="
          route.name === 'notifications'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/90 hover:bg-secondary/75'
        "
      >
        <span class="flex items-center gap-2.5 min-w-0">
          <CircleDot class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
          <span class="truncate">插件</span>
        </span>
        <span
          v-if="ns.unreadCount > 0"
          class="rounded-md bg-primary/18 px-1.5 py-0 font-mono text-[10.5px] font-semibold text-primary"
        >
          {{ ns.unreadCount > 99 ? '99+' : ns.unreadCount }}
        </span>
      </RouterLink>

      <RouterLink
        to="/settings"
        class="flex h-[31px] items-center gap-2.5 rounded-lg px-2.5 transition-colors"
        :class="
          route.name === 'settings'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/90 hover:bg-secondary/75'
        "
      >
        <Coins class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">技能</span>
      </RouterLink>

      <button
        type="button"
        class="flex h-[31px] w-full items-center gap-2.5 rounded-lg px-2.5 text-foreground/85 hover:bg-secondary/75 transition-colors cursor-pointer"
        @click="ns.commandPaletteOpen = true"
      >
        <LayoutGrid class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">更多</span>
      </button>
    </nav>

    <!-- Ungrouped Flat Project List -->
    <div class="flex-1 min-h-0 overflow-y-auto ag-thin-scroll px-2 pt-2 pb-3 space-y-1">
      <div class="px-2.5 pb-0.5 text-[11.5px] font-medium text-muted-foreground">项目</div>

      <div class="space-y-0.5">
        <button
          v-for="cat in ns.categories"
          :key="cat.slug"
          type="button"
          class="flex h-[31px] w-full items-center rounded-lg px-2.5 text-left text-[12.5px] transition-colors cursor-pointer"
          :class="
            route.name === 'feed' && activeCategory === cat.slug
              ? 'bg-secondary font-medium text-foreground'
              : 'text-foreground/85 hover:bg-secondary/65'
          "
          @click="selectCategory(cat.slug)"
        >
          <span class="truncate">{{ taskLabel(cat.slug, cat.name) }}</span>
        </button>
      </div>
    </div>

    <!-- Bottom Account & Status Controls -->
    <div class="flex h-[46px] shrink-0 items-center justify-between border-t border-border/70 px-3">
      <RouterLink
        to="/settings"
        class="inline-flex items-center gap-2 min-w-0 text-[12.5px] text-muted-foreground hover:text-foreground transition-colors"
      >
        <User class="h-3.5 w-3.5 shrink-0" />
        <span class="truncate">{{ ns.account.username || 'Workspace' }}</span>
      </RouterLink>

      <div class="flex items-center gap-1.5 shrink-0">
        <button
          type="button"
          class="inline-flex h-7 w-7 items-center justify-center rounded-xl border border-border bg-secondary/70 text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
          :title="ns.account.bound ? `鸡腿 ${ns.account.coin ?? 0} · Lv.${ns.account.rank ?? 0}` : '导入会话凭证'"
          @click="ns.account.bound ? (ns.commandPaletteOpen = true) : (ns.cookieModalOpen = true)"
        >
          <Sparkles class="h-3.5 w-3.5" />
        </button>
        <RouterLink
          to="/settings"
          class="inline-flex h-7 w-7 items-center justify-center rounded-xl bg-foreground text-background hover:opacity-90 transition-opacity"
          title="工作区配置与签到"
        >
          <ArrowDownCircle class="h-3.5 w-3.5" />
        </RouterLink>
      </div>
    </div>
  </aside>
</template>
