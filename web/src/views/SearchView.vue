<script setup lang="ts">
import { computed, nextTick, onActivated, onDeactivated, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { RefreshCw, Rss, Search } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import PaginationBar from '@/components/ui/PaginationBar.vue'
import StateCard from '@/components/ui/StateCard.vue'
import MutedNoticeBar from '@/components/feed/MutedNoticeBar.vue'
import PostListCard from '@/components/feed/PostListCard.vue'
import PostListSkeleton from '@/components/feed/PostListSkeleton.vue'
import UpstreamBanner from '@/components/feed/UpstreamBanner.vue'
import SearchFilterBox from '@/components/search/SearchFilterBox.vue'
import SearchIdlePanel from '@/components/search/SearchIdlePanel.vue'
import { useMuteFilter } from '@/composables/useMuteFilter'
import { useSearchPage } from '@/composables/useSearchPage'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

defineOptions({ name: 'SearchView' })

const route = useRoute()
const prefs = usePreferencesStore()
const isActive = ref(true)

const {
  ns,
  history,
  activeQuery,
  activeCategory,
  activeCategoryName,
  currentPage,
  draftKeyword,
  loading,
  refreshing,
  error,
  result,
  loadSearch,
  submitForm,
  clearSearch,
  selectCategory,
  applyRecent,
  goPage,
} = useSearchPage()

const searchItems = computed(() => result.value.items)
const { showMuted, filteredItems, mutedCount } = useMuteFilter(searchItems, activeCategory)

const emptyResultTitle = computed(() =>
  currentPage.value > 1
    ? `第 ${currentPage.value} 页没有更多匹配结果`
    : `在「${activeCategoryName.value}」中未找到与 “${activeQuery.value}” 匹配的帖子`,
)

function focusInputIfEmpty() {
  if (activeQuery.value) return
  void nextTick(() => {
    const el = document.getElementById('ns-page-search-input') as HTMLInputElement | null
    el?.focus()
  })
}

watch(
  [activeQuery, () => prefs.skin, () => route.name],
  ([q, skin, name]) => {
    if (!isActive.value || name !== 'search') return
    const label = q ? `搜索：${q}` : '站内搜索'
    document.title = `${label} · ${getSkinMeta(skin).tabSuffix}`
  },
  { immediate: true },
)

watch(
  [activeQuery, activeCategory, currentPage],
  () => {
    if (!isActive.value || route.name !== 'search') return
    void loadSearch()
  },
  { immediate: true },
)

onMounted(() => focusInputIfEmpty())

onActivated(() => {
  isActive.value = true
  const label = activeQuery.value ? `搜索：${activeQuery.value}` : '站内搜索'
  document.title = `${label} · ${getSkinMeta(prefs.skin).tabSuffix}`
  if (activeQuery.value) {
    void loadSearch()
  } else {
    focusInputIfEmpty()
  }
})

onDeactivated(() => {
  isActive.value = false
})

usePullRefreshHandler(() => loadSearch({ force: true }))
</script>

<template>
  <div class="w-full space-y-3">
    <PageHeader title="站内搜索" :icon="Search" tone="blue">
      <template v-if="activeQuery" #title-extra>
        <Badge variant="outline" class="hidden min-[380px]:inline-flex font-mono text-[10px] uppercase">
          <Rss v-if="result.source === 'rss'" class="h-3 w-3 text-amber-500" />
          {{ result.source }}
        </Badge>
      </template>

      <template v-if="activeQuery" #actions>
        <Button
          variant="ghost"
          size="icon"
          :disabled="loading || refreshing"
          title="刷新搜索结果"
          aria-label="刷新搜索结果"
          @click="loadSearch({ force: true })"
        >
          <RefreshCw class="h-3.5 w-3.5" :class="loading || refreshing ? 'animate-spin' : ''" />
        </Button>
      </template>
    </PageHeader>

    <SearchFilterBox
      v-model:keyword="draftKeyword"
      :categories="ns.categories"
      :active-category="activeCategory"
      :active-category-name="activeCategoryName"
      :busy="loading || refreshing"
      @submit="submitForm"
      @clear="clearSearch"
      @select-category="selectCategory"
    />

    <SearchIdlePanel
      v-if="!activeQuery"
      :items="history.items.value"
      @select="applyRecent"
      @remove="history.remove($event.keyword, $event.category)"
      @clear="history.clear()"
    />

    <template v-else>
      <UpstreamBanner :notice="result.notice" />

      <PostListSkeleton v-if="loading" />

      <StateCard v-else-if="error" variant="error" :title="error">
        <template #actions>
          <Button size="sm" @click="loadSearch({ force: true })">重试搜索</Button>
        </template>
      </StateCard>

      <StateCard v-else-if="result.items.length === 0" :title="emptyResultTitle">
        <template #actions>
          <Button v-if="currentPage > 1" size="sm" variant="secondary" @click="goPage(currentPage - 1)">
            返回上一页
          </Button>
          <Button v-if="activeCategory !== 'all'" size="sm" variant="secondary" @click="selectCategory('all')">
            改为在全部板块搜索
          </Button>
        </template>
      </StateCard>

      <div v-else class="space-y-3">
        <MutedNoticeBar
          :muted-count="mutedCount"
          :show-muted="showMuted"
          item-unit="结果"
          @toggle="showMuted = !showMuted"
        />

        <PaginationBar
          v-if="currentPage > 1"
          :current-page="currentPage"
          :has-more="result.hasMore"
          :disabled="loading || refreshing"
          @go="goPage"
        />

        <PostListCard :items="filteredItems" />

        <PaginationBar
          :current-page="currentPage"
          :has-more="result.hasMore"
          :disabled="loading || refreshing"
          @go="goPage"
        />
      </div>
    </template>
  </div>
</template>
