<script setup lang="ts">
import { computed, onUnmounted, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import Button from '@/components/ui/Button.vue'
import PostDetailTopBar from '@/components/post/PostDetailTopBar.vue'
import PostThreadHeader from '@/components/post/PostThreadHeader.vue'
import PostCommentsSection from '@/components/post/PostCommentsSection.vue'
import ReactionConfirmDialog from '@/components/post/ReactionConfirmDialog.vue'
import ReplyComposer from '@/components/post/ReplyComposer.vue'
import EditPostModal from '@/components/compose/EditPostModal.vue'
import EditCommentModal from '@/components/compose/EditCommentModal.vue'
import ReadingProgress from '@/components/post/ReadingProgress.vue'
import UpstreamBanner from '@/components/feed/UpstreamBanner.vue'
import { usePostDetail } from '@/composables/usePostDetail'
import { useCommentActions } from '@/composables/useCommentActions'
import { useFloorJump } from '@/composables/useFloorJump'
import { usePullRefreshHandler } from '@/composables/usePullToRefresh'
import { setShellPostTitle } from '@/composables/useShellNav'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { useToastStore } from '@/stores/toast'
import { getSkinMeta, isWorkspaceSkin } from '@/lib/skins'
import { feedApi } from '@/api/feed'
import { bookmarksCache, postCache } from '@/lib/viewCache'
import type { CommentItem } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

const route = useRoute()
const router = useRouter()
const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const toast = useToastStore()
const { loading, bodyLoading, error, detail, load } = usePostDetail()
const collecting = ref(false)
const editModalOpen = ref(false)
const opOnly = ref(false)
const composerRef = ref<{
  quoteFloor: (author: string, floor: number) => void
  quoteComment: (comment: CommentItem) => void
} | null>(null)

const postId = computed(() => Number(route.params.id))
const currentPage = computed(() => Math.max(1, Number(route.query.page || 1)))
const {
  confirmTarget,
  editingComment,
  editCommentOpen,
  canEditComment,
  canPinComment,
  pendingActionFor,
  pendingOpAction,
  openEditComment,
  requestReaction,
  requestOpReaction,
  requestPinComment,
  confirmPaidReaction,
} = useCommentActions(detail, currentPage, () => {
  void load(postId.value, currentPage.value, { force: true })
})
const canEdit = computed(() => {
  if (!detail.value || !ns.account.bound || detail.value.source !== 'web') return false
  if (ns.account.uid && detail.value.authorUid) return ns.account.uid === detail.value.authorUid
  return Boolean(ns.account.username && detail.value.author && ns.account.username === detail.value.author)
})

const visibleComments = computed(() => {
  const list = detail.value?.comments ?? []
  return opOnly.value ? list.filter((c) => c.isOp) : list
})

const { highlightedFloor } = useFloorJump({
  detail,
  loading,
  bodyLoading,
  postId,
  currentPage,
  opOnly,
  load,
})

watch(
  [postId, currentPage],
  async () => {
    if (postId.value > 0) {
      await load(postId.value, currentPage.value)
    }
  },
  { immediate: true },
)

watch(
  [() => detail.value?.title, () => prefs.skin],
  ([title, skin]) => {
    setShellPostTitle(title || '')
    if (title) document.title = `${title} · ${getSkinMeta(skin).tabSuffix}`
  },
  { immediate: true },
)

onUnmounted(() => setShellPostTitle(''))

function goBack() {
  if (window.history.state?.back) {
    router.back()
  } else {
    void router.push('/')
  }
}

function goPage(next: number) {
  void router.push({ path: `/post/${postId.value}`, query: next > 1 ? { page: String(next) } : {} })
  document.getElementById('ag-scroll-pane')?.scrollTo({ top: 0, behavior: 'smooth' })
  window.scrollTo({ top: 0, behavior: 'smooth' })
}

function onQuoteReply(comment: CommentItem) {
  composerRef.value?.quoteComment(comment)
}

function onFloorReply(comment: CommentItem) {
  composerRef.value?.quoteFloor(comment.author, comment.floor)
}

usePullRefreshHandler(() => load(postId.value, currentPage.value, { force: true }))

function onReplySubmitted() {
  postCache.invalidatePrefix(`${postId.value}:`)
  void load(postId.value, currentPage.value, { force: true })
}

function onPostEdited() {
  postCache.invalidatePrefix(`${postId.value}:`)
  void load(postId.value, currentPage.value, { force: true })
}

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
    postCache.set(`${detail.value.id}:${currentPage.value}`, { ...detail.value })
    bookmarksCache.clear()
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
  <div
    class="w-full"
    :class="isWorkspaceSkin(prefs.skin) ? 'flex-1 flex flex-col gap-4' : 'space-y-3'"
  >
    <PostDetailTopBar
      :detail="detail"
      :collecting="collecting"
      :can-edit="canEdit"
      @back="goBack"
      @toggle-bookmark="toggleBookmark"
      @edit="editModalOpen = true"
    />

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

      <PostThreadHeader
        :detail="detail"
        :body-loading="bodyLoading"
        :pending-op-action="pendingOpAction()"
        @go-first-page="goPage(1)"
        @react-op="requestOpReaction"
      />

      <PostCommentsSection
        v-model:op-only="opOnly"
        :comments="visibleComments"
        :total-pages="detail.totalPages"
        :current-page="currentPage"
        :highlighted-floor="highlightedFloor"
        :can-edit-comment="canEditComment"
        :can-pin-comment="canPinComment"
        :pending-action-for="pendingActionFor"
        @go-page="goPage"
        @quote="onQuoteReply"
        @reply="onFloorReply"
        @pin="requestPinComment"
        @edit="openEditComment"
        @react="requestReaction"
      />

      <ReplyComposer
        ref="composerRef"
        :post-id="detail.id"
        :read-only="detail.isReadOnly"
        @submitted="onReplySubmitted"
      />
    </template>

    <EditPostModal
      :open="editModalOpen"
      :detail="detail"
      @update:open="editModalOpen = $event"
      @saved="onPostEdited"
    />

    <EditCommentModal
      :open="editCommentOpen"
      :post-id="postId"
      :page="currentPage"
      :comment="editingComment"
      @update:open="editCommentOpen = $event"
      @saved="onPostEdited"
    />

    <ReactionConfirmDialog
      :target="confirmTarget"
      @cancel="confirmTarget = null"
      @confirm="confirmPaidReaction"
    />

    <ReadingProgress />
  </div>
</template>
