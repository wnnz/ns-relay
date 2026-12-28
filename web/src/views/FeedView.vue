<script setup lang="ts">
import { computed, onActivated, onDeactivated, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Compass, PenSquare, RefreshCw, Rss, Search } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import PaginationBar from '@/components/ui/PaginationBar.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import StateCard from '@/components/ui/StateCard.vue'
import CategoryPills from '@/components/feed/CategoryPills.vue'
import MutedNoticeBar from '@/components/feed/MutedNoticeBar.vue'
import PostListCard from '@/components/feed/PostListCard.vue'
import AntigravityFeedPromptBar from '@/components/feed/AntigravityFeedPromptBar.vue'
import WorkspaceFeedIntro from '@/components/feed/WorkspaceFeedIntro.vue'
import PostListSkeleton from '@/components/feed/PostListSkeleton.vue'
import UpstreamBanner from '@/components/feed/UpstreamBanner.vue'
import { useFeed } from '@/composables/useFeed'
import { useMuteFilter } from '@/composables/useMuteFilter'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore, type FeedSource } from '@/stores/preferences'
import { getSkinMeta, isWorkspaceSkin } from '@/lib/skins'

defineOptions({ name: 'FeedView' })

const route = useRoute()
const router = useRouter()
const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const { loading, refreshing, error, feed, load } = useFeed()
const isActive = ref(true)

const activeCategory = ref(String(route.query.category || 'all'))
const currentPage = ref(Math.max(1, Number(route.query.page || 1)))

watch(
  () => [route.name, route.query.category, route.query.page] as const,
  ([name, cat, p]) => {
    if (name !== 'feed') return
    activeCategory.value = String(cat || 'all')
    currentPage.value = Math.max(1, Number(p || 1))
  },
  { immediate: true },
)

const categoryTitle = computed(
  () => ns.categories.find((c) => c.slug === activeCategory.value)?.name ?? '广场',
)
const feedItems = computed(() => feed.value.items)
const { showMuted, filteredItems, mutedCount } = useMuteFilter(feedItems, activeCategory)

const emptyDescription = computed(() =>
  activeCategory.value === 'inside' && !ns.account.bound
    ? '「内版」仅对已登录且等级达标的 NodeSeek 会员开放，请先导入有效浏览器 Cookie。'
    : '在 RSS 模式下仅包含公开实时流，你可以切至「智能 / 网页」源或返回「广场」查看全部内容。',
)

watch(
  [categoryTitle, () => prefs.skin, () => route.name],
  ([title, skin, name]) => {
    if (!isActive.value || name !== 'feed') return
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
    :class="isWorkspaceSkin(prefs.skin) ? 'flex-1 flex flex-col gap-3' : 'space-y-3'"
  >
    <WorkspaceFeedIntro
      v-if="isWorkspaceSkin(prefs.skin)"
      :skin="prefs.skin"
      :category="activeCategory"
      :category-title="categoryTitle"
      :source="feed.source"
      :item-count="filteredItems.length"
      :current-page="currentPage"
    />

    <div
      v-else
      class="sticky top-0 z-30 -mx-2.5 px-2.5 -mt-2 pt-[max(0.5rem,env(safe-area-inset-top,0px))] pb-2 mb-1 md:mx-0 md:px-0 md:-mt-3 md:pt-3 md:rounded-b-2xl flex flex-col gap-2 glass-feed-sticky"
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
            class="md:hidden"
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

    <StateCard v-else-if="error" variant="error" :title="error">
      <template #actions>
        <Button size="sm" @click="load(activeCategory, currentPage)">重试</Button>
        <Button size="sm" variant="secondary" @click="setSource('rss')">切至官方 RSS</Button>
      </template>
    </StateCard>

    <StateCard
      v-else-if="feed.items.length === 0"
      title="当前板块暂无可显示的帖子"
      :description="emptyDescription"
    >
      <template #actions>
        <Button v-if="activeCategory === 'inside' && !ns.account.bound" size="sm" @click="ns.cookieModalOpen = true">
          导入 Cookie
        </Button>
        <Button v-else-if="prefs.feedSource === 'rss'" size="sm" @click="setSource('auto')">
          切换至智能源
        </Button>
        <Button v-if="activeCategory !== 'all'" size="sm" variant="secondary" @click="selectCategory('all')">
          返回广场
        </Button>
      </template>
    </StateCard>

    <div v-else class="space-y-3">
      <MutedNoticeBar
        :muted-count="mutedCount"
        :show-muted="showMuted"
        item-unit="帖子"
        @toggle="showMuted = !showMuted"
      />

      <PaginationBar
        v-if="feed.source === 'web' && currentPage > 1"
        :current-page="currentPage"
        :has-more="feed.hasMore"
        :disabled="loading || refreshing"
        @go="goPage"
      />

      <PostListCard :items="filteredItems" />

      <PaginationBar
        v-if="feed.source === 'web'"
        :current-page="currentPage"
        :has-more="feed.hasMore"
        :disabled="loading || refreshing"
        @go="goPage"
      />
    </div>

    <AntigravityFeedPromptBar
      v-if="isActive && isWorkspaceSkin(prefs.skin)"
      :category="activeCategory"
      :category-title="categoryTitle"
      :refreshing="refreshing"
      @refresh="load(activeCategory, currentPage, { force: true })"
    />
  </div>
</template>
