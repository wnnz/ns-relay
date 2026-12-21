<script setup lang="ts">
import { computed } from 'vue'
import { Bell, Globe, Link2, ListTree, PanelRight, Plus } from 'lucide-vue-next'
import { useShellNav } from '@/composables/useShellNav'

const emit = defineEmits<{
  close: []
}>()

const { route, ns, activeCategory, openSearch } = useShellNav()

const contextClipLabel = computed(() => {
  if (route.name === 'post' && route.params.id) {
    return `codex-clipboard-bf0f32ce-${route.params.id}`
  }
  const slug = activeCategory.value || String(route.name || 'main')
  return `codex-clipboard-bf0f32ce-e0e6-${slug}`
})
</script>

<template>
  <aside
    class="codex-sidebar-surface hidden xl:flex w-[264px] shrink-0 flex-col h-full border-l border-border text-xs select-none"
  >
    <!-- 摘要 Header (42px matching center bar) -->
    <div class="flex h-[42px] shrink-0 items-center justify-between border-b border-border px-3.5">
      <span class="text-[13px] font-semibold text-foreground">摘要</span>
      <div class="flex items-center gap-0.5">
        <button
          type="button"
          class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
          title="快捷命令 (Ctrl+K)"
          @click="ns.commandPaletteOpen = true"
        >
          <ListTree class="h-3.5 w-3.5" />
        </button>
        <button
          type="button"
          class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
          title="收起摘要栏"
          @click="emit('close')"
        >
          <PanelRight class="h-3.5 w-3.5" />
        </button>
      </div>
    </div>

    <div class="flex-1 min-h-0 overflow-y-auto ag-thin-scroll divide-y divide-border/75">
      <!-- 输出内容 -->
      <section class="px-3.5 py-3 space-y-1.5">
        <div class="flex items-center justify-between text-[12px] text-muted-foreground">
          <span>输出内容</span>
          <button
            type="button"
            class="inline-flex h-5 w-5 items-center justify-center rounded-md text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            title="新建主题"
            @click="ns.newPostOpen = true"
          >
            <Plus class="h-3.5 w-3.5" />
          </button>
        </div>
        <button
          type="button"
          class="block w-full text-left text-[12.5px] text-muted-foreground/80 hover:text-foreground transition-colors py-0.5 cursor-pointer"
          @click="ns.newPostOpen = true"
        >
          创建输出内容
        </button>
      </section>

      <!-- 来源 -->
      <section class="px-3.5 py-3 space-y-1">
        <div class="flex items-center justify-between pb-1 text-[12px] text-muted-foreground">
          <span>来源</span>
          <button
            type="button"
            class="inline-flex h-5 w-5 items-center justify-center rounded-md text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            title="检索来源"
            @click="openSearch"
          >
            <Plus class="h-3.5 w-3.5" />
          </button>
        </div>

        <RouterLink
          to="/"
          class="flex h-[30px] items-center gap-2 rounded-lg px-1.5 text-[12.5px] text-foreground/90 hover:bg-secondary/75 transition-colors"
          :title="contextClipLabel"
        >
          <span class="inline-flex h-4 items-center rounded-md bg-foreground px-1 font-mono text-[10px] font-bold leading-none text-background shrink-0">
            1.1
          </span>
          <span class="truncate font-mono text-[12px]">{{ contextClipLabel }}</span>
        </RouterLink>

        <RouterLink
          to="/search"
          class="flex h-[30px] items-center gap-2 rounded-lg px-1.5 text-[12.5px] transition-colors"
          :class="
            route.name === 'search'
              ? 'bg-secondary font-medium text-foreground'
              : 'text-foreground/90 hover:bg-secondary/75'
          "
        >
          <Globe class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
          <span class="truncate">网页搜索</span>
        </RouterLink>

        <RouterLink
          v-if="ns.unreadCount > 0"
          to="/notifications"
          class="flex h-[30px] items-center justify-between gap-2 rounded-lg px-1.5 text-[12.5px] text-foreground/90 hover:bg-secondary/75 transition-colors"
        >
          <span class="flex items-center gap-2 min-w-0">
            <Bell class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
            <span class="truncate">待审通知</span>
          </span>
          <span class="rounded-md bg-primary/18 px-1.5 py-0 font-mono text-[10.5px] font-semibold text-primary">
            {{ ns.unreadCount }}
          </span>
        </RouterLink>

        <RouterLink
          to="/library"
          class="flex h-[30px] items-center gap-2 rounded-lg px-1.5 text-[12.5px] text-muted-foreground hover:bg-secondary/75 hover:text-foreground transition-colors"
        >
          <Link2 class="h-3.5 w-3.5 shrink-0 opacity-75" />
          <span class="truncate">查看全部</span>
        </RouterLink>
      </section>
    </div>
  </aside>
</template>
