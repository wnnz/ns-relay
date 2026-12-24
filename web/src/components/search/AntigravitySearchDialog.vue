<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import {
  DialogContent,
  DialogDescription,
  DialogOverlay,
  DialogPortal,
  DialogRoot,
  DialogTitle,
} from 'reka-ui'
import { ChevronDown, Folder, ListFilter, Loader2, Lock, MessageSquare, Search, X } from 'lucide-vue-next'
import UpstreamBanner from '@/components/feed/UpstreamBanner.vue'
import { useSearchOverlay } from '@/composables/useSearchOverlay'
import { formatRelativeTime } from '@/lib/utils'

const {
  ns,
  history,
  inputEl,
  keyword,
  category,
  loading,
  searched,
  error,
  result,
  recentPosts,
  categoryTags,
  activeCategoryName,
  runSearch,
  selectCategory,
  applyRecent,
  clearInput,
  openPost,
} = useSearchOverlay()

const showFilters = ref(false)
watch(() => ns.searchModalOpen, (open) => {
  if (open) showFilters.value = false
})

const scopeLabel = computed(() => (category.value === 'all' ? '会话' : activeCategoryName.value))

const displayPosts = computed(() => {
  if (searched.value) return result.value?.items ?? []
  const q = keyword.value.trim().toLowerCase()
  return recentPosts.value.filter((item) => {
    if (category.value !== 'all' && item.category !== category.value) return false
    if (!q) return true
    return item.title.toLowerCase().includes(q) || item.author.toLowerCase().includes(q)
  })
})

function pickCategory(slug: string) {
  showFilters.value = false
  selectCategory(slug)
}
</script>

<template>
  <DialogRoot :open="ns.searchModalOpen" @update:open="ns.searchModalOpen = $event">
    <DialogPortal>
      <DialogOverlay class="fixed inset-0 z-50 bg-black/[0.04] dark:bg-black/35" />
      <DialogContent
        class="fixed z-50 left-1/2 top-[9vh] w-[calc(100%-1.5rem)] max-w-[580px] -translate-x-1/2 rounded-2xl border border-border bg-background shadow-2xl overflow-hidden focus:outline-none flex flex-col max-h-[78dvh]"
      >
        <DialogTitle class="sr-only">搜索会话</DialogTitle>
        <DialogDescription class="sr-only">按板块与关键词检索会话与主题</DialogDescription>

        <div class="border-b border-border/70 px-2.5 py-2 space-y-2">
          <form class="flex items-center gap-2" @submit.prevent="runSearch">
            <button
              type="button"
              class="inline-flex h-7 shrink-0 items-center gap-1 rounded-lg bg-secondary px-2.5 text-xs font-medium text-foreground hover:bg-accent transition-colors cursor-pointer"
              title="按板块筛选"
              @click="showFilters = !showFilters"
            >
              <span>{{ scopeLabel }}</span>
              <ChevronDown class="h-3 w-3 opacity-70" />
            </button>

            <input
              ref="inputEl"
              v-model="keyword"
              type="text"
              name="ag-session-search"
              autocomplete="off"
              data-1p-ignore="true"
              data-lpignore="true"
              placeholder="搜索会话..."
              class="h-7 flex-1 min-w-0 bg-transparent text-[13px] text-foreground placeholder:text-muted-foreground/75 focus:outline-none"
            />

            <Loader2 v-if="loading" class="h-3.5 w-3.5 shrink-0 animate-spin text-muted-foreground" />
            <button
              v-else-if="keyword"
              type="button"
              aria-label="清空"
              class="inline-flex h-6 w-6 shrink-0 items-center justify-center rounded-md text-muted-foreground hover:bg-secondary hover:text-foreground cursor-pointer"
              @click="clearInput"
            >
              <X class="h-3.5 w-3.5" />
            </button>

            <button
              type="button"
              class="relative inline-flex h-7 w-7 shrink-0 items-center justify-center rounded-lg transition-colors cursor-pointer"
              :class="showFilters || category !== 'all' ? 'bg-secondary text-foreground' : 'text-muted-foreground hover:bg-secondary/70'"
              title="筛选板块"
              aria-label="筛选板块"
              @click="showFilters = !showFilters"
            >
              <ListFilter class="h-3.5 w-3.5" />
              <span v-if="category !== 'all'" class="absolute right-1 top-1 h-1.5 w-1.5 rounded-full bg-primary" />
            </button>
          </form>

          <div v-if="showFilters" class="flex flex-wrap items-center gap-1 pt-0.5">
            <button
              v-for="tag in categoryTags"
              :key="tag.slug"
              type="button"
              class="rounded-md px-2 py-0.5 text-[11.5px] transition-colors cursor-pointer"
              :class="
                category === tag.slug
                  ? 'bg-foreground text-background font-medium'
                  : 'bg-secondary/70 text-muted-foreground hover:bg-secondary hover:text-foreground'
              "
              @click="pickCategory(tag.slug)"
            >
              {{ tag.slug === 'all' ? '全部' : tag.name }}
            </button>
          </div>
        </div>

        <div class="overflow-y-auto p-1.5 space-y-0.5 flex-1">
          <UpstreamBanner :notice="result?.notice" class="mx-1 my-1" />

          <button
            v-if="keyword.trim() && !searched && !loading"
            type="button"
            class="flex w-full items-center justify-between gap-2 rounded-lg bg-secondary/75 px-2.5 py-2 text-left text-[13px] text-foreground hover:bg-secondary transition-colors cursor-pointer"
            @click="runSearch"
          >
            <span class="flex items-center gap-2 min-w-0">
              <Search class="h-3.5 w-3.5 shrink-0 text-primary" />
              <span class="truncate">搜索 “{{ keyword.trim() }}”</span>
              <span class="inline-flex items-center gap-1 text-xs text-muted-foreground shrink-0">
                <Folder class="h-3 w-3 opacity-70" />
                {{ scopeLabel }}
              </span>
            </span>
            <kbd class="font-mono text-[10.5px] text-muted-foreground shrink-0">Enter</kbd>
          </button>

          <div v-if="loading" class="space-y-1 p-1">
            <div v-for="n in 6" :key="n" class="h-8 rounded-lg bg-muted/70 animate-pulse" />
          </div>

          <p v-else-if="error" class="px-3 py-6 text-center text-xs text-destructive">
            {{ error }}
          </p>

          <template v-else>
            <template v-if="!searched && history.items.value.length > 0">
              <div
                v-for="h in history.items.value"
                :key="`${h.category}:${h.keyword}`"
                class="group flex items-center justify-between gap-2 rounded-lg px-2.5 py-1.5 text-[13px] hover:bg-secondary/75 transition-colors"
              >
                <button
                  type="button"
                  class="flex flex-1 items-center gap-2 min-w-0 text-left cursor-pointer"
                  @click="applyRecent(h)"
                >
                  <Search class="h-3.5 w-3.5 shrink-0 text-muted-foreground/80" />
                  <span class="truncate text-foreground">{{ h.keyword }}</span>
                  <span class="inline-flex items-center gap-1 shrink-0 text-xs text-muted-foreground/80">
                    <Folder class="h-3 w-3 opacity-70" />
                    <span>{{ h.categoryName }}</span>
                  </span>
                </button>
                <button
                  type="button"
                  aria-label="移除"
                  class="inline-flex h-5 w-5 items-center justify-center rounded-md text-muted-foreground opacity-0 group-hover:opacity-100 hover:bg-accent hover:text-foreground transition-opacity cursor-pointer"
                  @click="history.remove(h.keyword, h.category)"
                >
                  <X class="h-3 w-3" />
                </button>
              </div>
            </template>

            <button
              v-for="item in displayPosts"
              :key="item.id"
              type="button"
              class="flex w-full items-center justify-between gap-3 rounded-lg px-2.5 py-2 text-left text-[13px] transition-colors hover:bg-secondary/75 cursor-pointer"
              @click="openPost(item.id)"
            >
              <span class="flex items-center gap-2 min-w-0">
                <MessageSquare class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
                <span class="truncate text-foreground">{{ item.title }}</span>
                <span
                  v-if="item.rank && item.rank > 0"
                  class="inline-flex items-center gap-0.5 shrink-0 rounded-md bg-amber-500/12 px-1 py-0 font-mono text-[10.5px] text-amber-700 dark:text-amber-300"
                >
                  <Lock class="h-2.5 w-2.5" />
                  {{ item.rank === 255 ? '私有' : `Lv.${item.rank}` }}
                </span>
                <span class="hidden sm:inline-flex items-center gap-1 shrink-0 text-xs text-muted-foreground/85">
                  <Folder class="h-3 w-3 opacity-70" />
                  <span>{{ item.categoryName }}</span>
                </span>
              </span>
              <span class="flex items-center gap-2 shrink-0 font-mono text-[11px] text-muted-foreground/80">
                <span v-if="item.replies > 0" class="h-1.5 w-1.5 rounded-full bg-primary" />
                <span>{{ formatRelativeTime(item.publishedAt) }}</span>
              </span>
            </button>

            <p
              v-if="displayPosts.length === 0 && (searched || history.items.value.length === 0)"
              class="px-3 py-8 text-center text-xs text-muted-foreground"
            >
              {{ searched ? `未找到匹配 “${keyword}” 的会话记录。` : '输入关键词后按 Enter 搜索会话' }}
            </p>
          </template>
        </div>
      </DialogContent>
    </DialogPortal>
  </DialogRoot>
</template>
