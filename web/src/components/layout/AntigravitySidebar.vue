<script setup lang="ts">
import {
  Blocks,
  ChevronDown,
  Clock,
  Folder,
  ListFilter,
  Plus,
  Settings,
  SlidersHorizontal,
} from 'lucide-vue-next'
import { useShellNav } from '@/composables/useShellNav'

const { route, ns, activeCategory, breadcrumbTitle, selectCategory } = useShellNav()

const BOARD_SUBS: Record<string, string> = {
  all: '综合实时动态',
  daily: '社区日常闲聊',
  tech: '技术开发运维',
  info: '优惠情报速递',
  review: '产品线路测评',
  trade: '交易闲置转让',
  carpool: '合租拼车信息',
  promotion: '商家推广活动',
  life: '生活摸鱼闲聊',
  dev: '工程开发交流',
  'photo-share': '贴图分享记录',
  photo: '贴图分享记录',
  expose: '曝光避坑提醒',
  inside: '社区内版专区',
  sandbox: '沙盒测试区',
}

function boardLabel(slug: string, name: string): string {
  const sub = BOARD_SUBS[slug]
  return sub ? `${name} · ${sub}` : name
}
</script>

<template>
  <aside
    class="hidden lg:flex w-[270px] shrink-0 flex-col h-full bg-canvas px-3 pb-3 pt-0.5 select-none"
  >
    <button
      type="button"
      class="flex h-9 w-full items-center gap-2.5 rounded-lg bg-secondary px-3 text-[13.5px] font-normal text-foreground hover:bg-accent transition-colors cursor-pointer mb-1"
      @click="ns.newPostOpen = true"
    >
      <Plus class="h-4 w-4 shrink-0 text-foreground/80" />
      <span>新建会话</span>
    </button>

    <nav class="space-y-0.5 pb-3">
      <RouterLink
        to="/"
        class="flex h-9 items-center gap-2.5 rounded-lg px-2.5 text-[13.5px] text-foreground/90 hover:bg-secondary/65 transition-colors"
      >
        <Clock class="h-4 w-4 shrink-0 text-muted-foreground" />
        <span class="truncate">自动化</span>
      </RouterLink>
      <RouterLink
        to="/notifications"
        class="flex h-9 items-center justify-between gap-2 rounded-lg px-2.5 text-[13.5px] transition-colors"
        :class="
          route.name === 'notifications'
            ? 'bg-secondary text-foreground'
            : 'text-foreground/90 hover:bg-secondary/65'
        "
      >
        <span class="flex items-center gap-2.5 min-w-0">
          <Blocks class="h-4 w-4 shrink-0 text-muted-foreground" />
          <span class="truncate">插件</span>
        </span>
        <span
          v-if="ns.unreadCount > 0"
          class="rounded-md bg-primary/14 px-1.5 py-0 text-[11px] font-medium text-primary"
        >
          {{ ns.unreadCount > 99 ? '99+' : ns.unreadCount }}
        </span>
      </RouterLink>
      <RouterLink
        to="/library"
        class="flex h-9 items-center gap-2.5 rounded-lg px-2.5 text-[13.5px] transition-colors"
        :class="
          route.name === 'library'
            ? 'bg-secondary text-foreground'
            : 'text-foreground/90 hover:bg-secondary/65'
        "
      >
        <SlidersHorizontal class="h-4 w-4 shrink-0 text-muted-foreground" />
        <span class="truncate">Powertools</span>
      </RouterLink>
    </nav>

    <!-- 进行中 (当前活跃上下文卡片，还原原版比例) -->
    <div class="pb-3.5 space-y-1.5">
      <div class="flex items-center justify-between px-2 text-[12px] text-muted-foreground">
        <span class="inline-flex items-center gap-1">
          <span>进行中</span>
          <ChevronDown class="h-3.5 w-3.5 opacity-75" />
        </span>
        <span class="text-[11.5px]">1</span>
      </div>
      <div class="rounded-lg bg-secondary/95 px-3 py-2 space-y-1">
        <p class="text-[13.5px] font-medium text-foreground truncate leading-snug">
          {{ breadcrumbTitle }}
        </p>
        <div class="flex items-center justify-between text-[11.5px] text-muted-foreground">
          <span class="inline-flex items-center gap-1.5 truncate">
            <Folder class="h-3 w-3 opacity-75 shrink-0" />
            <span>NSRelay</span>
          </span>
          <span class="shrink-0">Lv.{{ ns.account.rank ?? 0 }}</span>
        </div>
      </div>
    </div>

    <div class="flex-1 min-h-0 overflow-y-auto no-scrollbar border-t border-border pt-3">
      <div class="flex items-center justify-between px-2 pb-1.5 text-[12px] text-muted-foreground">
        <span>项目</span>
        <ListFilter class="h-3.5 w-3.5 opacity-70" />
      </div>

      <p class="flex h-8 items-center gap-2 px-2 text-[13.5px] text-muted-foreground">
        <Folder class="h-4 w-4 shrink-0 opacity-80" />
        <span>NSRelay</span>
      </p>

      <div class="space-y-0.5 pl-3.5 pt-0.5">
        <button
          v-for="cat in ns.categories"
          :key="cat.slug"
          type="button"
          class="flex h-[33px] w-full items-center justify-between gap-2 rounded-lg px-2.5 text-[13.5px] font-normal transition-colors cursor-pointer"
          :class="
            activeCategory === cat.slug
              ? 'bg-secondary border border-border text-foreground'
              : 'text-foreground/90 hover:bg-secondary/65'
          "
          @click="selectCategory(cat.slug)"
        >
          <span class="truncate">{{ boardLabel(cat.slug, cat.name) }}</span>
          <span class="text-[12px] text-muted-foreground/85 shrink-0">
            {{ activeCategory === cat.slug ? 'now' : cat.slug }}
          </span>
        </button>
      </div>
    </div>

    <div class="pt-2 border-t border-border">
      <RouterLink
        to="/settings"
        class="flex h-9 items-center gap-2.5 rounded-lg px-2.5 text-[13.5px] transition-colors"
        :class="
          route.name === 'settings'
            ? 'bg-secondary text-foreground'
            : 'text-foreground/85 hover:bg-secondary/65'
        "
      >
        <Settings class="h-4 w-4 shrink-0 text-muted-foreground" />
        <span>设置</span>
      </RouterLink>
    </div>
  </aside>
</template>
