<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ChevronLeft, ChevronRight, Lock, RefreshCw } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import SegmentedTabs from '@/components/ui/SegmentedTabs.vue'
import { accountApi } from '@/api/account'
import { useNsAccountStore } from '@/stores/nsAccount'
import type { UserCommentItem, UserDiscussionItem } from '@/types/account'
import { ApiRequestError } from '@/types/api'

export type UserActivityTab = 'posts' | 'comments'

const props = defineProps<{
  uid: number
  tab: UserActivityTab
  postCount: number
  commentCount: number
}>()

const emit = defineEmits<{
  'update:tab': [value: UserActivityTab]
}>()

const ns = useNsAccountStore()
const loading = ref(false)
const error = ref('')
const errorCode = ref('')
const postPage = ref(1)
const commentPage = ref(1)
const postHasMore = ref(false)
const commentHasMore = ref(false)
const posts = ref<UserDiscussionItem[]>([])
const comments = ref<UserCommentItem[]>([])
const postsLoaded = ref(false)
const commentsLoaded = ref(false)
let reqSeq = 0

const tabItems = computed(() => [
  { value: 'posts' as UserActivityTab, label: `主题帖 (${props.postCount})` },
  { value: 'comments' as UserActivityTab, label: `评论回复 (${props.commentCount})` },
])

const currentPage = computed(() => (props.tab === 'posts' ? postPage.value : commentPage.value))
const totalPages = computed(() => {
  const total = props.tab === 'posts' ? props.postCount : props.commentCount
  return Math.max(1, Math.ceil(total / 15))
})
const hasMore = computed(() => {
  const apiMore = props.tab === 'posts' ? postHasMore.value : commentHasMore.value
  return apiMore || currentPage.value < totalPages.value
})

function formatShortTime(raw?: string): string {
  if (!raw) return ''
  const d = new Date(raw)
  if (Number.isNaN(d.getTime())) return raw
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())} ${pad(d.getHours())}:${pad(d.getMinutes())}`
}

async function fetchTab(force = false) {
  if (!props.uid) return
  if (!force && props.tab === 'posts' && postsLoaded.value) return
  if (!force && props.tab === 'comments' && commentsLoaded.value) return

  const seq = ++reqSeq
  loading.value = true
  error.value = ''
  errorCode.value = ''
  try {
    if (props.tab === 'posts') {
      const res = await accountApi.userPosts(props.uid, postPage.value)
      if (seq !== reqSeq) return
      posts.value = res.items
      postHasMore.value = res.hasMore
      postsLoaded.value = true
    } else {
      const res = await accountApi.userComments(props.uid, commentPage.value)
      if (seq !== reqSeq) return
      comments.value = res.items
      commentHasMore.value = res.hasMore
      commentsLoaded.value = true
    }
  } catch (err) {
    if (seq !== reqSeq) return
    error.value = err instanceof ApiRequestError ? err.message : '获取动态列表失败'
    errorCode.value = err instanceof ApiRequestError ? err.code : ''
  } finally {
    if (seq === reqSeq) loading.value = false
  }
}

function selectTab(next: UserActivityTab) {
  emit('update:tab', next)
}

function changePage(next: number) {
  if (next < 1) return
  if (props.tab === 'posts') {
    postPage.value = next
    postsLoaded.value = false
  } else {
    commentPage.value = next
    commentsLoaded.value = false
  }
  void fetchTab(true)
}

function reload() {
  postsLoaded.value = false
  commentsLoaded.value = false
  void fetchTab(true)
}

watch(
  () => props.uid,
  () => {
    postPage.value = 1
    commentPage.value = 1
    posts.value = []
    comments.value = []
    postsLoaded.value = false
    commentsLoaded.value = false
    void fetchTab(true)
  },
  { immediate: true },
)

watch(
  () => props.tab,
  () => void fetchTab(false),
)

defineExpose({ reload })
</script>

<template>
  <section class="space-y-2.5">
    <div class="flex items-center justify-between gap-2">
      <SegmentedTabs
        :model-value="tab"
        :items="tabItems"
        aria-label="用户主题与评论切换"
        @update:model-value="selectTab"
      />
      <Button
        variant="ghost"
        size="icon"
        :disabled="loading"
        title="刷新当前列表"
        aria-label="刷新当前列表"
        @click="fetchTab(true)"
      >
        <RefreshCw class="h-3.5 w-3.5" :class="loading ? 'animate-spin' : ''" />
      </Button>
    </div>

    <div v-if="loading" class="glass-card rounded-2xl p-8 text-center text-xs text-muted-foreground">
      {{ tab === 'posts' ? '正在加载主题帖...' : '正在加载评论记录...' }}
    </div>

    <div v-else-if="error" class="glass-card rounded-2xl p-8 text-center space-y-3">
      <p class="text-sm text-destructive">{{ error }}</p>
      <div class="flex flex-wrap justify-center gap-2">
        <Button
          v-if="!ns.account.bound || errorCode === 'SESSION_EXPIRED' || errorCode === 'NOT_BOUND'"
          size="sm"
          @click="ns.cookieModalOpen = true"
        >
          导入 / 更新 NodeSeek Cookie
        </Button>
        <Button size="sm" variant="secondary" @click="fetchTab(true)">重试</Button>
      </div>
    </div>

    <template v-else-if="tab === 'posts'">
      <div v-if="posts.length === 0" class="glass-card rounded-2xl p-8 text-center space-y-3">
        <p class="text-sm font-medium">暂无可显示的主题帖</p>
        <p class="text-xs text-muted-foreground">该用户尚未发布公开主题，或部分帖子受阅读权限限制。</p>
      </div>

      <div v-else class="glass-card rounded-2xl divide-y divide-border/55 overflow-hidden">
        <RouterLink
          v-for="item in posts"
          :key="item.postId"
          :to="`/post/${item.postId}`"
          class="flex items-center justify-between gap-3 px-3.5 py-2.5 sm:px-4 sm:py-3 hover:bg-accent/35 transition-colors"
        >
          <div class="min-w-0 space-y-1">
            <p class="text-[13.5px] sm:text-[14.5px] font-medium leading-snug text-foreground line-clamp-2">
              {{ item.title }}
            </p>
            <div class="flex flex-wrap items-center gap-1.5 text-[11px] font-mono text-muted-foreground">
              <Badge v-if="item.categoryName" variant="outline">{{ item.categoryName }}</Badge>
              <Badge v-if="item.rank && item.rank > 0" variant="warning">
                <Lock class="h-3 w-3" />
                {{ item.rank === 255 ? '私有' : `Lv.${item.rank}` }}
              </Badge>
              <span>#{{ item.postId }}</span>
              <span v-if="item.createdAt">· {{ formatShortTime(item.createdAt) }}</span>
            </div>
          </div>
          <ChevronRight class="h-4 w-4 text-muted-foreground/60 shrink-0" />
        </RouterLink>
      </div>
    </template>

    <template v-else>
      <div v-if="comments.length === 0" class="glass-card rounded-2xl p-8 text-center space-y-3">
        <p class="text-sm font-medium">暂无可显示的评论回复</p>
        <p class="text-xs text-muted-foreground">该用户近期暂无公开回复记录。</p>
      </div>

      <div v-else class="glass-card rounded-2xl divide-y divide-border/55 overflow-hidden">
        <RouterLink
          v-for="(item, idx) in comments"
          :key="`${item.postId}-${item.floor}-${idx}`"
          :to="{ path: `/post/${item.postId}`, query: item.page > 1 ? { page: String(item.page) } : {}, hash: item.floor > 0 ? `#floor-${item.floor}` : '' }"
          class="block px-3.5 py-2.5 sm:px-4 sm:py-3 space-y-1.5 hover:bg-accent/35 transition-colors"
        >
          <div class="flex items-center justify-between gap-2">
            <p class="text-xs font-medium text-muted-foreground truncate">
              回复于：<span class="text-foreground/90">{{ item.postTitle }}</span>
            </p>
            <div class="flex items-center gap-1 shrink-0">
              <Badge v-if="item.rank && item.rank > 0" variant="warning">
                <Lock class="h-3 w-3" />
                {{ item.rank === 255 ? '私有' : `Lv.${item.rank}` }}
              </Badge>
              <Badge v-if="item.floor > 0" variant="outline" class="font-mono">#{{ item.floor }}楼</Badge>
            </div>
          </div>
          <p class="text-[13px] sm:text-[13.5px] leading-relaxed text-foreground line-clamp-2">
            {{ item.excerpt || '（图片或富文本回复，点击查看原楼层）' }}
          </p>
          <p v-if="item.createdAt" class="text-[11px] font-mono text-muted-foreground">
            {{ formatShortTime(item.createdAt) }}
          </p>
        </RouterLink>
      </div>
    </template>

    <div
      v-if="!loading && !error && (currentPage > 1 || hasMore)"
      class="flex items-center justify-between pt-0.5"
    >
      <Button
        size="sm"
        variant="secondary"
        :disabled="currentPage <= 1"
        @click="changePage(currentPage - 1)"
      >
        <ChevronLeft class="h-4 w-4" />
        上一页
      </Button>
      <span class="font-mono text-xs text-muted-foreground">
        第 {{ currentPage }} / {{ Math.max(currentPage, totalPages) }} 页
      </span>
      <Button
        size="sm"
        variant="secondary"
        :disabled="!hasMore"
        @click="changePage(currentPage + 1)"
      >
        下一页
        <ChevronRight class="h-4 w-4" />
      </Button>
    </div>
  </section>
</template>
