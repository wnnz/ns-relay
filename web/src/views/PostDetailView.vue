<script setup lang="ts">
import { computed, nextTick, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import {
  Bookmark,
  BookmarkCheck,
  ChevronLeft,
  ChevronRight,
  ExternalLink,
  MessageSquare,
  UserCheck,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import GlassSelect from '@/components/ui/GlassSelect.vue'
import MarkdownBody from '@/components/post/MarkdownBody.vue'
import CommentCard from '@/components/post/CommentCard.vue'
import ReplyComposer from '@/components/post/ReplyComposer.vue'
import ReadingProgress from '@/components/post/ReadingProgress.vue'
import UpstreamBanner from '@/components/feed/UpstreamBanner.vue'
import { usePostDetail } from '@/composables/usePostDetail'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { useToastStore } from '@/stores/toast'
import { getSkinMeta } from '@/lib/skins'
import { feedApi } from '@/api/feed'
import { formatRelativeTime } from '@/lib/utils'
import type { CommentItem } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

const route = useRoute()
const router = useRouter()
const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const toast = useToastStore()
const { loading, error, detail, load } = usePostDetail()
const collecting = ref(false)
const opOnly = ref(false)
const composerRef = ref<{ quoteFloor: (author: string, floor: number) => void } | null>(null)

const postId = computed(() => Number(route.params.id))
const currentPage = computed(() => Math.max(1, Number(route.query.page || 1)))

const visibleComments = computed(() => {
  const list = detail.value?.comments ?? []
  return opOnly.value ? list.filter((c) => c.isOp) : list
})

const pageOptions = computed(() => {
  const total = detail.value?.totalPages ?? 1
  return Array.from({ length: total }, (_, i) => ({ value: i + 1, label: `${i + 1} / ${total}` }))
})

watch(
  [postId, currentPage],
  async () => {
    if (postId.value > 0) {
      await load(postId.value, currentPage.value)
      if (route.hash) {
        await nextTick()
        document.querySelector(route.hash)?.scrollIntoView({ behavior: 'smooth', block: 'center' })
      }
    }
  },
  { immediate: true },
)

watch(
  [() => detail.value?.title, () => prefs.skin],
  ([title, skin]) => {
    if (title) document.title = `${title} · ${getSkinMeta(skin).tabSuffix}`
  },
  { immediate: true },
)

watch(
  () => route.hash,
  async (hash) => {
    if (!hash) return
    await nextTick()
    document.querySelector(hash)?.scrollIntoView({ behavior: 'smooth', block: 'center' })
  },
)

function goPage(next: number) {
  void router.push({ path: `/post/${postId.value}`, query: next > 1 ? { page: String(next) } : {} })
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function onQuoteReply(comment: CommentItem) {
  composerRef.value?.quoteFloor(comment.author, comment.floor)
}

usePullRefreshHandler(() => load(postId.value, currentPage.value))

async function toggleBookmark() {
  if (!detail.value) return
  if (!ns.account.bound) {
    toast.push('请先绑定 NodeSeek Cookie', { description: '收藏操作直接同步至 NodeSeek 官方收藏夹', variant: 'error' })
    ns.cookieModalOpen = true
    return
  }
  collecting.value = true
  try {
    const add = !detail.value.bookmarked
    const res = await feedApi.collectPost(detail.value.id, {
      add,
      syncNs: true,
      title: detail.value.title,
      category: detail.value.category,
      author: detail.value.author,
      summary: detail.value.title,
    })
    detail.value.bookmarked = res.bookmarked
    toast.push(add ? '已同步至 NodeSeek 官方收藏' : '已从 NodeSeek 官方收藏移除', {
      variant: 'success',
    })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '同步官方收藏失败'
    toast.push('收藏操作失败', { description: msg, variant: 'error' })
  } finally {
    collecting.value = false
  }
}
</script>

<template>
  <div class="space-y-3">
    <ReadingProgress />

    <PageHeader back-button sticky :center-title="detail?.title" @back="router.back()">
      <template v-if="detail" #actions>
        <Button
          size="sm"
          :variant="detail.bookmarked ? 'default' : 'secondary'"
          :disabled="collecting"
          @click="toggleBookmark"
        >
          <BookmarkCheck v-if="detail.bookmarked" class="h-3.5 w-3.5" />
          <Bookmark v-else class="h-3.5 w-3.5" />
          <span>{{ detail.bookmarked ? '已收藏' : '收藏' }}</span>
        </Button>
        <a
          :href="detail.url"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex h-8 w-8 items-center justify-center rounded-lg text-muted-foreground hover:bg-accent hover:text-foreground"
          title="在 NodeSeek 原站打开"
          aria-label="在 NodeSeek 原站打开"
        >
          <ExternalLink class="h-4 w-4" />
        </a>
      </template>
    </PageHeader>

    <div v-if="loading && !detail" class="glass-card rounded-2xl p-5 animate-pulse space-y-3">
      <div class="h-6 w-3/4 rounded-lg bg-muted" />
      <div class="h-4 w-1/3 rounded-lg bg-muted/80" />
      <div class="h-32 w-full rounded-2xl bg-muted/60" />
    </div>

    <div v-else-if="error" class="glass-card rounded-2xl p-8 text-center space-y-3">
      <p class="text-sm text-destructive">{{ error }}</p>
      <Button size="sm" @click="load(postId, currentPage)">重新加载</Button>
    </div>

    <template v-else-if="detail">
      <UpstreamBanner :notice="detail.notice" />

      <article class="glass-card rounded-2xl p-4 sm:p-5 space-y-3">
        <header :class="detail.contentHtml ? 'space-y-2 pb-2.5 border-b border-border/70' : 'space-y-2'">
          <div class="flex flex-wrap items-center gap-2">
            <Badge variant="default" class="text-[11px] px-2 py-0">{{ detail.categoryName }}</Badge>
            <span class="font-mono text-xs text-muted-foreground">#{{ detail.id }}</span>
            <span v-if="detail.publishedAt" class="text-xs text-muted-foreground ml-auto">
              {{ formatRelativeTime(detail.publishedAt) }}
            </span>
          </div>
          <h1 class="text-base sm:text-lg font-semibold leading-snug tracking-tight">
            {{ detail.title }}
          </h1>
          <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
            <div class="flex items-center gap-2">
              <RouterLink
                v-if="detail.authorUid"
                :to="`/user/${detail.authorUid}`"
                class="font-medium text-foreground hover:text-primary"
              >
                {{ detail.author }}
              </RouterLink>
              <span v-else-if="detail.author" class="font-medium text-foreground">{{ detail.author }}</span>
              <span v-if="detail.views > 0">· {{ detail.views }} 浏览</span>
              <span v-if="detail.replies > 0">· {{ detail.replies }} 回复</span>
            </div>
            <button
              v-if="detail.page > 1 && !detail.contentHtml"
              type="button"
              class="text-xs font-medium text-primary hover:underline cursor-pointer"
              @click="goPage(1)"
            >
              回到第 1 页查看主楼
            </button>
          </div>
        </header>

        <MarkdownBody v-if="detail.contentHtml" :html="detail.contentHtml" />
      </article>

      <section class="space-y-2">
        <div class="flex flex-wrap items-center justify-between gap-2 px-1">
          <div class="flex items-center gap-2">
            <h2 class="text-xs sm:text-sm font-semibold flex items-center gap-1.5">
              <MessageSquare class="h-3.5 w-3.5 text-primary" />
              楼层讨论（{{ visibleComments.length }}）
            </h2>
            <button
              type="button"
              class="inline-flex items-center gap-1 rounded-lg px-2.5 py-0.5 text-[11px] font-medium transition-colors cursor-pointer"
              :class="opOnly ? 'bg-primary text-primary-foreground' : 'glass-pill text-muted-foreground hover:text-foreground'"
              @click="opOnly = !opOnly"
            >
              <UserCheck class="h-3 w-3" />
              只看楼主
            </button>
          </div>

          <div v-if="detail.totalPages > 1" class="flex items-center gap-1">
            <Button size="icon" variant="ghost" class="h-7 w-7" :disabled="currentPage <= 1" aria-label="上一页" @click="goPage(currentPage - 1)">
              <ChevronLeft class="h-3.5 w-3.5" />
            </Button>
            <GlassSelect
              :model-value="currentPage"
              :options="pageOptions"
              size="xs"
              aria-label="选择页码"
              class="w-auto min-w-[4.75rem] font-mono"
              @update:model-value="goPage"
            />
            <Button size="icon" variant="ghost" class="h-7 w-7" :disabled="currentPage >= detail.totalPages" aria-label="下一页" @click="goPage(currentPage + 1)">
              <ChevronRight class="h-3.5 w-3.5" />
            </Button>
          </div>
        </div>

        <div v-if="visibleComments.length === 0" class="glass-panel rounded-2xl p-4 text-center text-xs text-muted-foreground">
          {{ opOnly ? '本页暂无楼主回复。' : '本页暂无楼层回复，欢迎抢沙发。' }}
        </div>
        <div v-else class="glass-card rounded-2xl divide-y divide-border/55 overflow-hidden">
          <CommentCard v-for="c in visibleComments" :key="c.id" :comment="c" @reply="onQuoteReply" />
        </div>

        <div v-if="detail.totalPages > 1" class="flex items-center justify-between pt-1">
          <Button size="sm" variant="secondary" :disabled="currentPage <= 1" @click="goPage(currentPage - 1)">
            <ChevronLeft class="h-4 w-4" />
            上一页
          </Button>
          <Button size="sm" variant="secondary" :disabled="currentPage >= detail.totalPages" @click="goPage(currentPage + 1)">
            下一页
            <ChevronRight class="h-4 w-4" />
          </Button>
        </div>
      </section>

      <ReplyComposer ref="composerRef" :post-id="detail.id" @submitted="load(postId, currentPage)" />
    </template>
  </div>
</template>
