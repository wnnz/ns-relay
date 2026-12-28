<script setup lang="ts">
import { onActivated, onMounted, watch } from 'vue'
import { Bookmark, Clock, KeyRound, RefreshCw, Trash2 } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import PaginationBar from '@/components/ui/PaginationBar.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import StateCard from '@/components/ui/StateCard.vue'
import BookmarkListCard from '@/components/library/BookmarkListCard.vue'
import HistoryListCard from '@/components/library/HistoryListCard.vue'
import { useLibrary } from '@/composables/useLibrary'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'

defineOptions({ name: 'LibraryView' })

const {
  ns,
  tab,
  page,
  hasMore,
  loadingBookmarks,
  bookmarkError,
  bookmarks,
  history,
  tabItems,
  loadBookmarks,
  loadHistory,
  removeBookmark,
  clearHistory,
} = useLibrary()

watch(
  () => ns.account.bound,
  (bound) => {
    if (bound) void loadBookmarks(1)
  },
)

onMounted(() => {
  void loadBookmarks(1)
  void loadHistory()
})

onActivated(() => {
  void loadBookmarks(page.value)
  void loadHistory()
})

usePullRefreshHandler(() => Promise.all([loadBookmarks(page.value, true), loadHistory(true)]))
</script>

<template>
  <div class="w-full space-y-3">
    <PageHeader
      :title="tab === 'bookmarks' ? '官方收藏' : '阅读足迹'"
      :icon="tab === 'bookmarks' ? Bookmark : Clock"
      :tone="tab === 'bookmarks' ? 'amber' : 'blue'"
    >
      <template #actions>
        <SegmentedTabs v-model="tab" :items="tabItems" aria-label="收藏与足迹切换" />

        <Button
          v-if="tab === 'bookmarks' && ns.account.bound"
          size="sm"
          variant="ghost"
          :disabled="loadingBookmarks"
          title="同步收藏"
          @click="loadBookmarks(page, true)"
        >
          <RefreshCw class="h-3.5 w-3.5" :class="loadingBookmarks ? 'animate-spin' : ''" />
          <span class="hidden sm:inline">同步</span>
        </Button>
        <Button
          v-else-if="tab === 'history' && history.length > 0"
          size="sm"
          variant="ghost"
          class="text-destructive"
          title="清空足迹"
          @click="clearHistory"
        >
          <Trash2 class="h-3.5 w-3.5" />
          <span class="hidden sm:inline">清空</span>
        </Button>
      </template>
    </PageHeader>

    <div v-if="tab === 'bookmarks'" class="space-y-3">
      <StateCard v-if="!ns.account.bound" title="绑定 NodeSeek Cookie 后即可实时同步官方收藏夹">
        <template #actions>
          <Button size="sm" @click="ns.cookieModalOpen = true">
            <KeyRound class="h-4 w-4" />
            立即导入会话
          </Button>
        </template>
      </StateCard>

      <StateCard v-else-if="loadingBookmarks" variant="loading" title="正在从 NodeSeek 同步官方收藏列表..." />

      <StateCard v-else-if="bookmarkError" variant="error" :title="bookmarkError">
        <template #actions>
          <Button size="sm" variant="secondary" @click="loadBookmarks(page)">重试同步</Button>
        </template>
      </StateCard>

      <StateCard
        v-else-if="bookmarks.length === 0"
        variant="loading"
        title="你的 NodeSeek 官方收藏夹为空，在帖子页点击「收藏」将直接同步至 NodeSeek 官方。"
      />

      <template v-else>
        <BookmarkListCard :items="bookmarks" @remove="removeBookmark" />
        <PaginationBar
          :current-page="page"
          :has-more="hasMore"
          :disabled="loadingBookmarks"
          @go="loadBookmarks"
        />
      </template>
    </div>

    <div v-else class="space-y-3">
      <StateCard v-if="history.length === 0" variant="loading" title="暂无阅读记录。" />
      <HistoryListCard v-else :items="history" />
    </div>
  </div>
</template>
