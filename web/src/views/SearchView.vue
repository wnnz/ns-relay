<script setup lang="ts">
import { computed, nextTick, onActivated, onDeactivated, onMounted, ref, watch } from 'vue'
import { useRoute } from 'vue-router'
import { ChevronLeft, ChevronRight, Loader2, RefreshCw, Rss, Search, X } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import Input from '@/components/ui/Input.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import CategoryPills from '@/components/feed/CategoryPills.vue'
import PostCard from '@/components/feed/PostCard.vue'
import PostListSkeleton from '@/components/feed/PostListSkeleton.vue'
import UpstreamBanner from '@/components/feed/UpstreamBanner.vue'
import SearchRecentList from '@/components/search/SearchRecentList.vue'
import { useSearchPage } from '@/composables/useSearchPage'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta, isWorkspaceSkin } from '@/lib/skins'

defineOptions({ name: 'SearchView' })

const route = useRoute()
const prefs = usePreferencesStore()
const isActive = ref(true)
const showMuted = ref(false)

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

const filteredItems = computed(() => {
  if (showMuted.value || ns.muteRules.length === 0) return result.value.items
  return result.value.items.filter((post) => {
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

const mutedCount = computed(() => Math.max(0, result.value.items.length - filteredItems.value.length))

function focusInputIfEmpty() {
  if (activeQuery.value) return
  void nextTick(() => {
    const el = document.getElementById('ns-page-search-input') as HTMLInputElement | null
    el?.focus()
  })
}

watch(
  [activeQuery, () => prefs.skin],
  ([q, skin]) => {
    if (!isActive.value || route.name !== 'search') return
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

    <section class="glass-card rounded-2xl p-3.5 space-y-2.5">
      <form class="flex items-center gap-2" @submit.prevent="submitForm">
        <div class="relative flex-1 min-w-0">
          <Input
            id="ns-page-search-input"
            v-model="draftKeyword"
            name="ns-page-search"
            no-autofill
            class="h-9 pr-8"
            :placeholder="`在「${activeCategoryName}」中搜索标题、关键词或作者...`"
          />
          <button
            v-if="draftKeyword"
            type="button"
            aria-label="清空关键词"
            class="absolute right-1.5 top-1/2 -translate-y-1/2 inline-flex h-6 w-6 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground cursor-pointer"
            @click="clearSearch"
          >
            <X class="h-3.5 w-3.5" />
          </button>
        </div>
        <Button type="submit" size="md" class="h-9 shrink-0" :disabled="!draftKeyword.trim() || loading || refreshing">
          <Loader2 v-if="loading || refreshing" class="h-3.5 w-3.5 animate-spin" />
          <Search v-else class="h-3.5 w-3.5" />
          {{ loading || refreshing ? '搜索中...' : '搜索' }}
        </Button>
      </form>

      <CategoryPills
        :categories="ns.categories"
        :active="activeCategory"
        @select="selectCategory"
      />
    </section>

    <div v-if="!activeQuery" class="glass-card rounded-2xl p-4 sm:p-5 space-y-3">
      <SearchRecentList
        v-if="history.items.value.length > 0"
        :items="history.items.value"
        @select="applyRecent"
        @remove="history.remove($event.keyword, $event.category)"
        @clear="history.clear()"
      />
      <div v-else class="py-4 text-center space-y-1.5">
        <p class="text-sm font-medium text-foreground">输入关键词并按回车即可检索主题</p>
        <p class="text-xs text-muted-foreground">
          支持按上方板块筛选并翻页浏览全部匹配结果（快捷键 <kbd class="px-1.5 py-0.5 rounded-md bg-muted font-mono text-[11px]">/</kbd> 快速直达）。
        </p>
      </div>
    </div>

    <template v-else>
      <UpstreamBanner :notice="result.notice" />

      <PostListSkeleton v-if="loading" />

      <div v-else-if="error" class="glass-card rounded-2xl p-8 text-center space-y-3">
        <p class="text-sm text-destructive">{{ error }}</p>
        <Button size="sm" @click="loadSearch({ force: true })">重试搜索</Button>
      </div>

      <div v-else-if="result.items.length === 0" class="glass-card rounded-2xl p-8 text-center space-y-3">
        <p class="text-sm font-medium">
          {{ currentPage > 1 ? `第 ${currentPage} 页没有更多匹配结果` : `在「${activeCategoryName}」中未找到与 “${activeQuery}” 匹配的帖子` }}
        </p>
        <div class="flex justify-center gap-2">
          <Button v-if="currentPage > 1" size="sm" variant="secondary" @click="goPage(currentPage - 1)">
            返回上一页
          </Button>
          <Button v-if="activeCategory !== 'all'" size="sm" variant="secondary" @click="selectCategory('all')">
            改为在全部板块搜索
          </Button>
        </div>
      </div>

      <div v-else class="space-y-2.5 transition-opacity" :class="refreshing ? 'opacity-60 pointer-events-none' : ''">
        <div
          v-if="mutedCount > 0 || showMuted"
          class="flex items-center justify-between px-1 text-[11px] text-muted-foreground"
        >
          <span>{{ showMuted ? '当前已显示全部被屏蔽内容' : `内容净化已隐藏本页 ${mutedCount} 条结果` }}</span>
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
            isWorkspaceSkin(prefs.skin)
              ? 'space-y-0.5'
              : 'glass-card rounded-2xl divide-y divide-border/55 overflow-hidden'
          "
        >
          <PostCard v-for="item in filteredItems" :key="item.id" :post="item" />
        </div>

        <div
          v-if="currentPage > 1 || result.hasMore"
          class="flex items-center justify-between pt-0.5"
        >
          <Button
            size="sm"
            variant="secondary"
            :disabled="currentPage <= 1 || loading || refreshing"
            @click="goPage(currentPage - 1)"
          >
            <ChevronLeft class="h-4 w-4" />
            上一页
          </Button>
          <span class="font-mono text-xs text-muted-foreground">第 {{ currentPage }} 页</span>
          <Button
            size="sm"
            variant="secondary"
            :disabled="!result.hasMore || loading || refreshing"
            @click="goPage(currentPage + 1)"
          >
            下一页
            <ChevronRight class="h-4 w-4" />
          </Button>
        </div>
      </div>
    </template>
  </div>
</template>
