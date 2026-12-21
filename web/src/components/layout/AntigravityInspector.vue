<script setup lang="ts">
import { useRoute } from 'vue-router'
import {
  BookOpen,
  ChevronRight,
  FileSearch,
  FileText,
  MessageSquarePlus,
  MoreVertical,
  Pin,
  Puzzle,
  TerminalSquare,
} from 'lucide-vue-next'
import AntigravityStatusSections from './AntigravityStatusSections.vue'
import { useNsAccountStore } from '@/stores/nsAccount'

const route = useRoute()
const ns = useNsAccountStore()
</script>

<template>
  <aside
    class="ag-floating-card hidden xl:flex w-[304px] shrink-0 flex-col absolute top-3 right-3.5 z-10 max-h-[calc(100%-1.5rem)] overflow-y-auto no-scrollbar rounded-2xl border border-border bg-background divide-y divide-border text-xs select-none"
  >
    <!-- 概览 -->
    <section class="px-3.5 py-2.5 space-y-0.5">
      <div class="flex items-center justify-between px-1 pb-1 text-[12px] text-muted-foreground">
        <span>概览</span>
        <span class="inline-flex items-center gap-2 opacity-65">
          <Pin class="h-3.5 w-3.5" />
          <MoreVertical class="h-3.5 w-3.5" />
        </span>
      </div>
      <RouterLink
        to="/"
        class="flex h-[33px] items-center gap-2.5 rounded-lg px-1.5 text-[13.5px] text-foreground/90 hover:bg-secondary/75 transition-colors"
      >
        <FileSearch class="h-4 w-4 text-muted-foreground" />
        <span>审查</span>
      </RouterLink>
      <RouterLink
        to="/search"
        class="flex h-[33px] items-center gap-2.5 rounded-lg px-1.5 text-[13.5px] transition-colors"
        :class="
          route.name === 'search'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/90 hover:bg-secondary/75'
        "
      >
        <FileText class="h-4 w-4 text-muted-foreground" />
        <span>文件</span>
      </RouterLink>
      <button
        type="button"
        class="flex h-[33px] w-full items-center gap-2.5 rounded-lg px-1.5 text-[13.5px] text-foreground/90 hover:bg-secondary/75 transition-colors cursor-pointer"
        @click="ns.commandPaletteOpen = true"
      >
        <TerminalSquare class="h-4 w-4 text-muted-foreground" />
        <span>终端</span>
      </button>
      <RouterLink
        to="/settings"
        class="flex h-[33px] items-center justify-between gap-2 rounded-lg px-1.5 text-[13.5px] text-foreground/90 hover:bg-secondary/75 transition-colors"
      >
        <span class="flex items-center gap-2.5">
          <Puzzle class="h-4 w-4 text-muted-foreground" />
          <span>插件</span>
        </span>
        <ChevronRight class="h-3.5 w-3.5 text-muted-foreground/75" />
      </RouterLink>
    </section>

    <!-- 子智能体 -->
    <section class="px-3.5 py-2.5">
      <button
        type="button"
        class="flex w-full items-center gap-2 px-1 text-[12px] text-muted-foreground hover:text-foreground transition-colors cursor-pointer"
        title="快速发布新主题"
        @click="ns.newPostOpen = true"
      >
        <span>子智能体</span>
        <span class="inline-flex h-[18px] min-w-[18px] items-center justify-center rounded-md bg-muted px-1.5 text-[11px]">
          1
        </span>
      </button>
    </section>

    <!-- 侧边对话 (消息通知 / 收藏与足迹) -->
    <section class="px-3.5 py-2.5 space-y-0.5">
      <div class="flex items-center gap-2 px-1 pb-1 text-[12px] text-muted-foreground">
        <span>侧边对话</span>
        <span class="inline-flex h-[18px] min-w-[18px] items-center justify-center rounded-md bg-muted px-1.5 text-[11px]">
          2
        </span>
      </div>
      <RouterLink
        to="/notifications"
        class="flex h-[32px] items-center justify-between gap-2 rounded-lg px-1.5 text-[13.5px] transition-colors"
        :class="
          route.name === 'notifications'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/90 hover:bg-secondary/75'
        "
      >
        <span class="flex items-center gap-2.5 min-w-0">
          <MessageSquarePlus class="h-4 w-4 shrink-0 text-muted-foreground" />
          <span class="truncate">消息通知</span>
        </span>
        <span
          v-if="ns.unreadCount > 0"
          class="rounded-md bg-primary/14 px-1.5 py-0 text-[11px] font-semibold text-primary shrink-0"
        >
          {{ ns.unreadCount > 99 ? '99+' : ns.unreadCount }}
        </span>
      </RouterLink>
      <RouterLink
        to="/library"
        class="flex h-[32px] items-center gap-2.5 rounded-lg px-1.5 text-[13.5px] transition-colors"
        :class="
          route.name === 'library'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/90 hover:bg-secondary/75'
        "
      >
        <MessageSquarePlus class="h-4 w-4 shrink-0 text-muted-foreground" />
        <span class="truncate">收藏与足迹</span>
      </RouterLink>
    </section>

    <!-- 后台任务 -->
    <section class="px-3.5 py-2.5">
      <RouterLink
        to="/settings"
        class="flex items-center gap-2 px-1 text-[12px] text-muted-foreground hover:text-foreground transition-colors"
      >
        <span>后台任务</span>
        <span class="inline-flex h-[18px] min-w-[18px] items-center justify-center rounded-md bg-muted px-1.5 text-[11px]">
          {{ ns.autoCheckin.config.enabled ? 1 : 0 }}
        </span>
      </RouterLink>
    </section>

    <!-- 产物 -->
    <section class="px-3.5 py-2.5 space-y-0.5">
      <div class="flex items-center gap-2 px-1 pb-1 text-[12px] text-muted-foreground">
        <span>产物</span>
        <span class="inline-flex h-[18px] min-w-[18px] items-center justify-center rounded-md bg-muted px-1.5 text-[11px]">
          2
        </span>
      </div>
      <RouterLink
        to="/"
        class="flex h-[32px] items-center gap-2.5 rounded-lg px-1.5 text-[13.5px] text-foreground/90 hover:bg-secondary/75 transition-colors"
      >
        <BookOpen class="h-4 w-4 shrink-0 text-muted-foreground" />
        <span class="truncate">Walkthrough</span>
      </RouterLink>
      <RouterLink
        to="/settings"
        class="flex h-[32px] items-center gap-2.5 rounded-lg px-1.5 text-[13.5px] text-foreground/90 hover:bg-secondary/75 transition-colors"
      >
        <FileText class="h-4 w-4 shrink-0 text-muted-foreground" />
        <span class="truncate">Implementation Plan</span>
      </RouterLink>
    </section>

    <AntigravityStatusSections />
  </aside>
</template>
