<script setup lang="ts">
import { computed, onActivated, onDeactivated, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ChevronLeft, ChevronRight, Compass, PenSquare, RefreshCw, Rss, Search } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import CategoryPills from '@/components/feed/CategoryPills.vue'
import PostCard from '@/components/feed/PostCard.vue'
import AntigravityFeedPromptBar from '@/components/feed/AntigravityFeedPromptBar.vue'
import PostListSkeleton from '@/components/feed/PostListSkeleton.vue'
import UpstreamBanner from '@/components/feed/UpstreamBanner.vue'
import { useFeed } from '@/composables/useFeed'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore, type FeedSource } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

defineOptions({ name: 'FeedView' })

const route = useRoute()
const router = useRouter()
const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const { loading, refreshing, error, feed, load } = useFeed()
const isActive = ref(true)

const activeCategory = computed(() => String(route.query.category || 'all'))
const currentPage = computed(() => Math.max(1, Number(route.query.page || 1)))
const categoryTitle = computed(
  () => ns.categories.find((c) => c.slug === activeCategory.value)?.name ?? '广场',
)
const showMuted = ref(false)

const filteredItems = computed(() => {
  if (showMuted.value || ns.muteRules.length === 0) return feed.value.items
  return feed.value.items.filter((post) => {
    const titleLower = post.title.toLowerCase()
    const authorLower = post.author.toLowerCase()
    for (const rule of ns.muteRules) {
      const p = rule.pattern.toLowerCase()
      if (rule.kind === 'keyword' && titleLower.includes(p)) return false
      if (rule.kind === 'author' && authorLower === p) return false
      if (rule.kind === 'category' && activeCategory.value === 'all' && post.category === p) return false
    }
    return true
  })
})

const mutedCount = computed(() => Math.max(0, feed.value.items.length - filteredItems.value.length))

watch(
  [categoryTitle, () => prefs.skin],
  ([title, skin]) => {
    if (!isActive.value || route.name !== 'feed') return
    document.title = `${title} · ${getSkinMeta(skin).tabSuffix}`
  },
  { immediate: true },
)

watch(
  [activeCategory, currentPage, () => prefs.feedSource],
  () => {
    if (!isActive.value || route.name !== 'feed') return
    void load(activeCategory.value, currentPage.value)
  },
  { immediate: true },
)

onActivated(() => {
  isActive.value = true
  document.title = `${categoryTitle.value} · ${getSkinMeta(prefs.skin).tabSuffix}`
  void load(activeCategory.value, currentPage.value)
})

onDeactivated(() => {
  isActive.value = false
})

function selectCategory(slug: string) {
  void router.push({ path: '/', query: slug === 'all' ? {} : { category: slug } })
}

function goPage(next: number) {
  const query: Record<string, string> = {}
  if (activeCategory.value !== 'all') query.category = activeCategory.value
  if (next > 1) query.page = String(next)
  void router.push({ path: '/', query })
  document.getElementById('ag-scroll-pane')?.scrollTo({ top: 0, behavior: 'smooth' })
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function setSource(src: FeedSource) {
  prefs.feedSource = src
}

usePullRefreshHandler(() => load(activeCategory.value, currentPage.value, { force: true }))

const sourceTabs: Array<{ value: FeedSource; label: string }> = [
  { value: 'auto', label: '智能' },
  { value: 'web', label: '网页' },
  { value: 'rss', label: 'RSS' },
]
</script>

<template>
  <div
    class="w-full"
    :class="prefs.skin === 'antigravity' ? 'flex-1 flex flex-col gap-3' : 'space-y-3'"
  >
    <!-- Antigravity 2.0: user prompt bubble + AI thinking header -->
    <div v-if="prefs.skin === 'antigravity'" class="space-y-3 pt-1">
      <div class="flex justify-end">
        <div class="rounded-2xl bg-primary/12 dark:bg-primary/18 px-4 py-2 text-[13.5px] font-medium text-foreground">
          查看「{{ categoryTitle }}」最新主题列表
        </div>
      </div>
      <div class="flex items-center justify-between gap-2 px-1 text-[12px] text-muted-foreground">
        <span class="inline-flex items-center gap-1">
          <span>已同步 {{ filteredItems.length }} 条上下文</span>
          <span class="opacity-55">·</span>
          <span class="font-mono uppercase text-[11px]">{{ feed.source }}</span>
          <ChevronRight class="h-3 w-3 opacity-60" />
        </span>
        <span class="font-mono text-[11px] opacity-75">第 {{ currentPage }} 页</span>
      </div>
    </div>

    <div
      v-else
      class="sticky top-0 z-30 -mx-2.5 px-2.5 -mt-2 pt-[max(0.5rem,env(safe-area-inset-top,0px))] pb-2 md:mx-0 md:px-0 md:-mt-3 md:pt-3 md:rounded-b-2xl space-y-2 glass-feed-sticky"
    >
      <PageHeader :title="categoryTitle" :icon="Compass" tone="blue">
        <template #title-extra>
          <Badge variant="outline" class="hidden min-[375px]:inline-flex shrink-0 font-mono text-[10px] uppercase">
            <Rss v-if="feed.source === 'rss'" class="h-3 w-3 text-amber-500" />
            {{ feed.source }}
          </Badge>
        </template>

        <template #actions>
          <SegmentedTabs
            :model-value="prefs.feedSource"
            :items="sourceTabs"
            aria-label="数据源切换"
            @update:model-value="setSource"
          />

          <Button
            variant="ghost"
            size="icon"
            class="hidden md:inline-flex"
            :title="`在「${categoryTitle}」中搜索`"
            :aria-label="`在${categoryTitle}中搜索`"
            @click="router.push({ path: '/search', query: activeCategory !== 'all' ? { category: activeCategory } : undefined })"
          >
            <Search class="h-3.5 w-3.5" />
          </Button>

          <Button
            variant="ghost"
            size="icon"
            :disabled="refreshing"
            title="刷新列表"
            aria-label="刷新列表"
            @click="load(activeCategory, currentPage, { force: true })"
          >
            <RefreshCw class="h-3.5 w-3.5" :class="refreshing ? 'animate-spin' : ''" />
          </Button>

          <Button
            size="icon"
            class="md:hidden h-8 w-8 rounded-lg"
            title="发布新主题"
            aria-label="发布新主题"
            @click="ns.newPostOpen = true"
          >
            <PenSquare class="h-3.5 w-3.5" />
          </Button>
        </template>
      </PageHeader>

      <CategoryPills
        class="lg:hidden"
        :categories="ns.categories"
        :active="activeCategory"
        @select="selectCategory"
      />
    </div>

    <UpstreamBanner :notice="feed.notice" />

    <PostListSkeleton v-if="loading && feed.items.length === 0" />

    <div v-else-if="error" class="glass-card rounded-2xl p-8 text-center space-y-3">
      <p class="text-sm text-destructive">{{ error }}</p>
      <div class="flex justify-center gap-2">
        <Button size="sm" @click="load(activeCategory, currentPage)">重试</Button>
        <Button size="sm" variant="secondary" @click="setSource('rss')">切至官方 RSS</Button>
      </div>
    </div>

    <div v-else-if="feed.items.length === 0" class="glass-card rounded-2xl p-8 text-center space-y-3">
      <p class="text-sm font-medium">当前板块暂无可显示的帖子</p>
      <p class="text-xs text-muted-foreground">
        在 RSS 模式下仅包含全站最新实时流，你可以切回「广场」查看全部最新内容。
      </p>
      <Button v-if="activeCategory !== 'all'" size="sm" variant="secondary" @click="selectCategory('all')">
        返回广场
      </Button>
    </div>

    <div v-else class="space-y-2.5">
      <div
        v-if="mutedCount > 0 || showMuted"
        class="flex items-center justify-between px-1 text-[11px] text-muted-foreground"
      >
        <span>{{ showMuted ? '当前已显示全部被屏蔽内容' : `内容净化已隐藏本页 ${mutedCount} 条帖子` }}</span>
        <button
          type="button"
          class="text-primary hover:underline cursor-pointer"
          @click="showMuted = !showMuted"
        >
          {{ showMuted ? '恢复隐藏' : '临时查看' }}
        </button>
      </div>

      <div
        :class="
          prefs.skin === 'antigravity'
            ? 'space-y-0.5'
            : 'glass-card rounded-2xl divide-y divide-border/55 overflow-hidden'
        "
      >
        <PostCard v-for="item in filteredItems" :key="item.id" :post="item" />
      </div>

      <div
        v-if="feed.source === 'web' && (currentPage > 1 || feed.hasMore)"
        class="flex items-center justify-between pt-0.5"
      >
        <Button
          size="sm"
          variant="secondary"
          :disabled="currentPage <= 1"
          @click="goPage(currentPage - 1)"
        >
          <ChevronLeft class="h-4 w-4" />
          上一页
        </Button>
        <span class="font-mono text-xs text-muted-foreground">第 {{ currentPage }} 页</span>
        <Button
          size="sm"
          variant="secondary"
          :disabled="!feed.hasMore"
          @click="goPage(currentPage + 1)"
        >
          下一页
          <ChevronRight class="h-4 w-4" />
        </Button>
      </div>
    </div>

    <AntigravityFeedPromptBar
      v-if="isActive && prefs.skin === 'antigravity'"
      :category="activeCategory"
      :category-title="categoryTitle"
      :refreshing="refreshing"
      @refresh="load(activeCategory, currentPage, { force: true })"
    />
  </div>
</template>
