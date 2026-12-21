<script setup lang="ts">
import { computed, onActivated, onMounted, ref, watch } from 'vue'
import { Bookmark, ChevronLeft, ChevronRight, Clock, KeyRound, Lock, RefreshCw, Trash2 } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import { feedApi } from '@/api/feed'
import { bookmarksCache, historyCache, postCache } from '@/lib/viewCache'
import { formatRelativeTime } from '@/lib/utils'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import type { Bookmark as BookmarkModel, ReadHistoryItem } from '@/types/account'
import { ApiRequestError } from '@/types/api'

defineOptions({ name: 'LibraryView' })

const ns = useNsAccountStore()
const toast = useToastStore()
const tab = ref<'bookmarks' | 'history'>('bookmarks')
const page = ref(1)
const hasMore = ref(false)
const loadingBookmarks = ref(false)
const bookmarkError = ref('')
const bookmarks = ref<BookmarkModel[]>([])
const history = ref<ReadHistoryItem[]>([])

const tabItems = computed(() => [
  {
    value: 'bookmarks' as const,
    label: `官方收藏 (${bookmarks.value.length})`,
    shortLabel: `收藏 (${bookmarks.value.length})`,
    icon: Bookmark,
  },
  {
    value: 'history' as const,
    label: `阅读足迹 (${history.value.length})`,
    shortLabel: `足迹 (${history.value.length})`,
    icon: Clock,
  },
])

async function loadBookmarks(targetPage = page.value, force = false) {
  if (!ns.account.bound) {
    bookmarks.value = []
    hasMore.value = false
    return
  }
  const key = `p:${targetPage}`
  const cached = bookmarksCache.get(key)
  if (cached && !force) {
    bookmarks.value = cached.data.items
    page.value = cached.data.page
    hasMore.value = cached.data.hasMore
    bookmarkError.value = ''
    loadingBookmarks.value = false
    if (cached.fresh) return
  }

  loadingBookmarks.value = !cached
  bookmarkError.value = ''
  try {
    const res = await feedApi.bookmarks(targetPage)
    bookmarksCache.set(key, res)
    bookmarks.value = res.items
    page.value = res.page
    hasMore.value = res.hasMore
  } catch (err) {
    if (!cached) {
      bookmarkError.value = err instanceof ApiRequestError ? err.message : '同步官方收藏失败'
    }
  } finally {
    loadingBookmarks.value = false
  }
}

async function loadHistory(force = false) {
  const cached = historyCache.get('all')
  if (cached && !force) {
    history.value = cached.data
    if (cached.fresh) return
  }
  try {
    const res = await feedApi.history()
    historyCache.set('all', res)
    history.value = res
  } catch {
    if (!cached) history.value = []
  }
}

async function removeBookmark(id: number) {
  try {
    await feedApi.removeBookmark(id)
    bookmarks.value = bookmarks.value.filter((item) => item.postId !== id)
    bookmarksCache.clear()
    postCache.invalidatePrefix(`${id}:`)
    toast.push('已从 NodeSeek 官方收藏中移除', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '移除失败'
    toast.push('取消收藏失败', { description: msg, variant: 'error' })
  }
}

async function clearHistory() {
  await feedApi.clearHistory()
  history.value = []
  historyCache.clear()
  toast.push('已清空阅读足迹')
}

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

    <div v-if="tab === 'bookmarks'" class="space-y-2.5">
      <div v-if="!ns.account.bound" class="glass-card rounded-2xl p-8 text-center space-y-3">
        <p class="text-sm font-medium">绑定 NodeSeek Cookie 后即可实时同步官方收藏夹</p>
        <Button size="sm" @click="ns.cookieModalOpen = true">
          <KeyRound class="h-4 w-4" />
          立即导入会话
        </Button>
      </div>

      <div v-else-if="loadingBookmarks" class="glass-card rounded-2xl p-8 text-center text-xs text-muted-foreground">
        正在从 NodeSeek 同步官方收藏列表...
      </div>

      <div v-else-if="bookmarkError" class="glass-card rounded-2xl p-8 text-center space-y-3">
        <p class="text-sm text-destructive">{{ bookmarkError }}</p>
        <Button size="sm" variant="secondary" @click="loadBookmarks(page)">重试同步</Button>
      </div>

      <div v-else-if="bookmarks.length === 0" class="glass-card rounded-2xl p-8 text-center text-xs text-muted-foreground">
        你的 NodeSeek 官方收藏夹为空，在帖子页点击「收藏」将直接同步至 NodeSeek 官方。
      </div>

      <template v-else>
        <div class="glass-card rounded-2xl divide-y divide-border/55 overflow-hidden">
          <div
            v-for="item in bookmarks"
            :key="item.postId"
            class="px-4 py-3 flex items-center justify-between gap-3 hover:bg-accent/35 transition-colors"
          >
            <RouterLink :to="`/post/${item.postId}`" class="min-w-0 flex-1 space-y-1">
              <div class="flex items-center gap-2 min-w-0">
                <p class="text-sm font-medium text-foreground line-clamp-1 hover:text-primary">
                  {{ item.title }}
                </p>
                <Badge v-if="item.rank && item.rank > 0" variant="warning" class="text-[10px] px-1.5 py-0 shrink-0">
                  <Lock class="h-2.5 w-2.5" />
                  {{ item.rank === 255 ? '私有' : `Lv.${item.rank}` }}
                </Badge>
              </div>
              <div class="flex items-center gap-2 text-xs text-muted-foreground">
                <span class="font-mono text-[11px]">#{{ item.postId }}</span>
                <Badge v-if="item.category" variant="outline" class="text-[10px] px-1.5 py-0">{{ item.category }}</Badge>
                <span v-if="item.author">{{ item.author }}</span>
                <span v-if="item.createdAt">· {{ formatRelativeTime(item.createdAt) }}</span>
              </div>
            </RouterLink>
            <Button
              size="icon"
              variant="ghost"
              class="h-8 w-8 shrink-0"
              title="从官方收藏移除"
              aria-label="取消官方收藏"
              @click="removeBookmark(item.postId)"
            >
              <Trash2 class="h-4 w-4 text-muted-foreground hover:text-destructive" />
            </Button>
          </div>
        </div>

        <div v-if="page > 1 || hasMore" class="flex items-center justify-between pt-0.5">
          <Button size="sm" variant="secondary" :disabled="page <= 1" @click="loadBookmarks(page - 1)">
            <ChevronLeft class="h-4 w-4" />
            上一页
          </Button>
          <span class="font-mono text-xs text-muted-foreground">第 {{ page }} 页</span>
          <Button size="sm" variant="secondary" :disabled="!hasMore" @click="loadBookmarks(page + 1)">
            下一页
            <ChevronRight class="h-4 w-4" />
          </Button>
        </div>
      </template>
    </div>

    <div v-else class="space-y-2.5">
      <div v-if="history.length === 0" class="glass-card rounded-2xl p-8 text-center text-xs text-muted-foreground">
        暂无阅读记录。
      </div>
      <div v-else class="glass-card rounded-2xl divide-y divide-border/55 overflow-hidden">
        <RouterLink
          v-for="item in history"
          :key="item.postId"
          :to="`/post/${item.postId}?page=${item.lastPage}`"
          class="block px-4 py-3 hover:bg-accent/35 transition-colors space-y-1"
        >
          <p class="text-sm font-medium text-foreground line-clamp-1">{{ item.title }}</p>
          <p class="text-xs text-muted-foreground">
            上次阅读至第 {{ item.lastPage }} 页 · {{ formatRelativeTime(item.readAt) }}
          </p>
        </RouterLink>
      </div>
    </div>
  </div>
</template>
