<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  DialogClose,
  DialogContent,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogRoot,
  DialogTitle,
} from 'reka-ui'
import { Eye, MessageSquare, Search, X } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import UpstreamBanner from '@/components/feed/UpstreamBanner.vue'
import SearchRecentList from './SearchRecentList.vue'
import { feedApi } from '@/api/feed'
import { seedPostSummaries } from '@/lib/viewCache'
import { useSearchHistory, type RecentSearchItem } from '@/composables/useSearchHistory'
import { useNsAccountStore } from '@/stores/nsAccount'
import { formatRelativeTime } from '@/lib/utils'
import type { FeedResult } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

const router = useRouter()
const ns = useNsAccountStore()
const history = useSearchHistory()

const inputEl = ref<HTMLInputElement | null>(null)
const keyword = ref('')
const category = ref('all')
const loading = ref(false)
const searched = ref(false)
const error = ref('')
const result = ref<FeedResult | null>(null)

const categoryTags = computed(() =>
  ns.categories.map((c) => ({ slug: c.slug, name: c.slug === 'all' ? '全部板块' : c.name })),
)

const activeCategoryName = computed(
  () => categoryTags.value.find((c) => c.slug === category.value)?.name ?? '全部板块',
)

watch(
  () => ns.searchModalOpen,
  async (open) => {
    if (!open) return
    category.value = ns.searchCategory || 'all'
    if (ns.searchQuery.trim()) {
      keyword.value = ns.searchQuery
      ns.searchQuery = ''
      void runSearch()
    }
    await nextTick()
    inputEl.value?.focus()
    inputEl.value?.select()
  },
)

async function runSearch() {
  const q = keyword.value.trim()
  if (!q) return
  history.add(q, category.value, activeCategoryName.value)
  loading.value = true
  searched.value = true
  error.value = ''
  try {
    result.value = await feedApi.search(q, 1, category.value)
    seedPostSummaries(result.value.items)
  } catch (err) {
    error.value = err instanceof ApiRequestError ? err.message : '搜索失败'
  } finally {
    loading.value = false
  }
}

function selectCategory(slug: string) {
  category.value = slug
  ns.searchCategory = slug
  if (keyword.value.trim() && searched.value) void runSearch()
}

function applyRecent(item: RecentSearchItem) {
  keyword.value = item.keyword
  category.value = item.category || 'all'
  ns.searchCategory = category.value
  void runSearch()
}

function clearInput() {
  keyword.value = ''
  searched.value = false
  result.value = null
  error.value = ''
  inputEl.value?.focus()
}

function openPost(postId: number) {
  ns.searchModalOpen = false
  void router.push(`/post/${postId}`)
}
</script>

<template>
  <DialogRoot :open="ns.searchModalOpen" @update:open="ns.searchModalOpen = $event">
    <DialogPortal>
      <DialogOverlay class="glass-scrim fixed inset-0 z-50 transition-opacity" />
      <DialogContent
        class="glass-overlay fixed z-50 left-1/2 top-[6vh] sm:top-[9vh] w-[calc(100%-1.5rem)] max-w-2xl -translate-x-1/2 rounded-2xl overflow-hidden focus:outline-none flex flex-col max-h-[84dvh]"
      >
        <DialogTitle class="sr-only">站内搜索</DialogTitle>
        <DialogDescription class="sr-only">按板块标签与关键词搜索 NodeSeek 帖子</DialogDescription>

        <div class="border-b border-border/60 p-3 space-y-2.5">
          <form class="flex items-center gap-2" @submit.prevent="runSearch">
            <GlassIconBadge :icon="Search" tone="blue" size="sm" />
            <div class="relative flex-1 min-w-0">
              <input
                ref="inputEl"
                v-model="keyword"
                type="text"
                name="ns-floating-search"
                autocomplete="off"
                data-1p-ignore="true"
                data-lpignore="true"
                :placeholder="`在「${activeCategoryName}」中搜索标题、关键词或作者...`"
                class="h-9 w-full bg-transparent pl-1 pr-7 text-sm text-foreground placeholder:text-muted-foreground/80 focus:outline-none"
              />
              <button
                v-if="keyword"
                type="button"
                aria-label="清空关键词"
                class="absolute right-0.5 top-1/2 -translate-y-1/2 inline-flex h-6 w-6 items-center justify-center rounded-md text-muted-foreground hover:bg-accent hover:text-foreground cursor-pointer"
                @click="clearInput"
              >
                <X class="h-3.5 w-3.5" />
              </button>
            </div>
            <Button type="submit" size="sm" class="shrink-0" :disabled="loading || !keyword.trim()">
              {{ loading ? '搜索中' : '搜索' }}
            </Button>
            <DialogClose
              class="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-muted-foreground hover:bg-accent hover:text-foreground cursor-pointer"
              aria-label="关闭搜索"
            >
              <X class="h-4 w-4" />
            </DialogClose>
          </form>

          <div class="flex flex-wrap items-center gap-1.5" role="tablist" aria-label="搜索板块标签">
            <button
              v-for="tag in categoryTags"
              :key="tag.slug"
              type="button"
              role="tab"
              :aria-selected="category === tag.slug"
              class="rounded-md px-2.5 py-1 text-xs font-medium transition-all cursor-pointer"
              :class="
                category === tag.slug
                  ? 'bg-primary text-primary-foreground shadow-xs'
                  : 'glass-pill text-muted-foreground hover:text-foreground hover:border-primary/35'
              "
              @click="selectCategory(tag.slug)"
            >
              {{ tag.name }}
            </button>
          </div>
        </div>

        <div class="overflow-y-auto p-3 space-y-2.5 flex-1">
          <UpstreamBanner :notice="result?.notice" />

          <div v-if="loading" class="space-y-2 py-2">
            <div v-for="n in 4" :key="n" class="h-12 rounded-xl bg-muted/65 animate-pulse" />
          </div>

          <div v-else-if="error" class="rounded-xl p-5 text-center text-sm text-destructive">
            {{ error }}
          </div>

          <div
            v-else-if="searched && result && result.items.length === 0"
            class="rounded-xl p-6 text-center space-y-2.5"
          >
            <p class="text-sm text-muted-foreground">
              在「{{ activeCategoryName }}」中未找到与 “{{ keyword }}” 匹配的帖子。
            </p>
            <Button v-if="category !== 'all'" size="sm" variant="secondary" @click="selectCategory('all')">
              改为在全部板块搜索
            </Button>
          </div>

          <div
            v-else-if="result && result.items.length > 0"
            class="divide-y divide-border/50 rounded-xl border border-border/55 bg-background/45 overflow-hidden"
          >
            <button
              v-for="item in result.items"
              :key="item.id"
              type="button"
              class="w-full text-left px-3.5 py-2.5 hover:bg-accent/65 transition-colors cursor-pointer space-y-1"
              @click="openPost(item.id)"
            >
              <p class="text-[13.5px] font-medium text-foreground line-clamp-1">{{ item.title }}</p>
              <div class="flex flex-wrap items-center gap-2 text-[11px] text-muted-foreground">
                <Badge variant="default" class="text-[10px] px-1.5 py-0">{{ item.categoryName }}</Badge>
                <span>{{ item.author }}</span>
                <span v-if="item.publishedAt">· {{ formatRelativeTime(item.publishedAt) }}</span>
                <span class="ml-auto inline-flex items-center gap-2">
                  <span v-if="item.views > 0" class="inline-flex items-center gap-0.5">
                    <Eye class="h-3 w-3" />{{ item.views }}
                  </span>
                  <span v-if="item.replies > 0" class="inline-flex items-center gap-0.5">
                    <MessageSquare class="h-3 w-3" />{{ item.replies }}
                  </span>
                </span>
              </div>
            </button>
          </div>

          <div v-else class="space-y-3 py-1">
            <SearchRecentList
              :items="history.items.value"
              @select="applyRecent"
              @remove="history.remove($event.keyword, $event.category)"
              @clear="history.clear()"
            />
            <div class="py-3 text-center text-xs text-muted-foreground space-y-1">
              <p class="font-medium text-foreground/85">
                快捷悬浮搜索（按 <kbd class="px-1.5 py-0.5 rounded-md bg-muted font-mono text-[11px]">/</kbd> 随时唤起）
              </p>
              <p>点选上方板块标签即可精准筛选，回车立即搜索，自动记住最近搜索词与板块。</p>
            </div>
          </div>
        </div>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
