import { ref, type Ref } from 'vue'
import { feedApi } from '@/api/feed'
import { postCache } from '@/lib/viewCache'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import type { CommentItem, CommentReactionAction, PostDetail } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

export type CommentBusyAction = CommentReactionAction | 'pin'
export type CommentConfirmAction = 'like' | 'dislike' | 'pin' | 'unpin'

export interface PendingPaidReaction {
  comment: CommentItem
  action: CommentConfirmAction
}

export function useCommentActions(
  detail: Ref<PostDetail | null>,
  currentPage: Ref<number>,
  onReload?: () => void,
) {
  const ns = useNsAccountStore()
  const toast = useToastStore()

  const pendingCommentId = ref<number | null>(null)
  const pendingAction = ref<CommentBusyAction | null>(null)
  const confirmTarget = ref<PendingPaidReaction | null>(null)
  const editingComment = ref<CommentItem | null>(null)
  const editCommentOpen = ref(false)

  function canEditComment(comment: CommentItem): boolean {
    if (!detail.value || detail.value.source !== 'web' || !ns.account.bound || !comment.commentId) {
      return false
    }
    if (comment.isMe) return true
    if (ns.account.uid && comment.authorUid) return ns.account.uid === comment.authorUid
    return Boolean(ns.account.username && comment.author && ns.account.username === comment.author)
  }

  function canPinComment(comment: CommentItem): boolean {
    if (
      !detail.value ||
      detail.value.source !== 'web' ||
      !ns.account.bound ||
      !comment.commentId ||
      comment.floor <= 0
    ) {
      return false
    }
    if (ns.account.uid && detail.value.authorUid) {
      return ns.account.uid === detail.value.authorUid
    }
    return Boolean(
      ns.account.username && detail.value.author && ns.account.username === detail.value.author,
    )
  }

  function pendingActionFor(comment: CommentItem): CommentBusyAction | null {
    if (!comment.commentId || pendingCommentId.value !== comment.commentId) return null
    return pendingAction.value
  }

  function openEditComment(comment: CommentItem) {
    if (!canEditComment(comment)) return
    editingComment.value = comment
    editCommentOpen.value = true
  }

  async function executeReaction(comment: CommentItem, action: CommentReactionAction) {
    if (!detail.value || !comment.commentId || pendingCommentId.value !== null) return
    pendingCommentId.value = comment.commentId
    pendingAction.value = action
    try {
      const res = await feedApi.reactComment(detail.value.id, comment.commentId, action)
      if (action === 'upvote') {
        comment.upvoted = true
        comment.upvoteCount = res.current >= 0 ? res.current : (comment.upvoteCount ?? 0) + 1
      } else if (action === 'like') {
        comment.liked = true
        comment.likeCount = res.current >= 0 ? res.current : (comment.likeCount ?? 0) + 1
      } else {
        comment.disliked = true
        comment.dislikeCount = res.current >= 0 ? res.current : (comment.dislikeCount ?? 0) + 1
      }
      if (comment.floor === 0) {
        detail.value.upvoted = comment.upvoted
        detail.value.upvoteCount = comment.upvoteCount
        detail.value.liked = comment.liked
        detail.value.likeCount = comment.likeCount
        detail.value.disliked = comment.disliked
        detail.value.dislikeCount = comment.dislikeCount
      }
      if (res.coin && res.coin > 0) {
        ns.account.coin = res.coin
      }
      postCache.set(`${detail.value.id}:${currentPage.value}`, {
        ...detail.value,
        comments: detail.value.comments.map((c) => ({ ...c })),
      })
      const titles: Record<CommentReactionAction, string> = {
        upvote: '已点赞该回复',
        like: '已投喂鸡腿',
        dislike: '已提交反对',
      }
      toast.push(titles[action], {
        description: res.message || undefined,
        variant: 'success',
      })
    } catch (err) {
      const msg = err instanceof ApiRequestError ? err.message : '操作未成功'
      toast.push('互动操作失败', { description: msg, variant: 'error' })
    } finally {
      pendingCommentId.value = null
      pendingAction.value = null
    }
  }

  async function executePin(comment: CommentItem, nextPinned: boolean) {
    if (!detail.value || !comment.commentId || pendingCommentId.value !== null) return
    pendingCommentId.value = comment.commentId
    pendingAction.value = 'pin'
    try {
      const res = await feedApi.pinComment(detail.value.id, comment.commentId, nextPinned)
      for (const item of detail.value.comments) {
        if (item.commentId === comment.commentId) {
          item.isPinned = res.pinned
        }
      }
      postCache.invalidatePrefix(`${detail.value.id}:`)
      toast.push(res.pinned ? '已置顶该回复' : '已取消置顶该回复', { variant: 'success' })
      onReload?.()
    } catch (err) {
      const msg = err instanceof ApiRequestError ? err.message : '置顶操作未成功'
      toast.push(nextPinned ? '置顶回复失败' : '取消置顶失败', { description: msg, variant: 'error' })
    } finally {
      pendingCommentId.value = null
      pendingAction.value = null
    }
  }

  function ensureBoundAndValid(comment: CommentItem): boolean {
    if (!ns.account.bound) {
      toast.push('请先绑定 NodeSeek Cookie', {
        description: '绑定有效会话后即可进行楼层互动与置顶管理',
        variant: 'error',
      })
      ns.cookieModalOpen = true
      return false
    }
    if (!comment.commentId) {
      toast.push('当前数据源暂不支持楼层互动', {
        description: '请切换至网页模式并刷新帖子以加载完整楼层信息',
        variant: 'error',
      })
      return false
    }
    return true
  }

  function requestReaction(comment: CommentItem, action: CommentReactionAction) {
    if (!ensureBoundAndValid(comment)) return
    if (action === 'upvote') {
      void executeReaction(comment, 'upvote')
      return
    }
    confirmTarget.value = { comment, action }
  }

  function requestPinComment(comment: CommentItem) {
    if (!ensureBoundAndValid(comment) || !canPinComment(comment)) return
    confirmTarget.value = {
      comment,
      action: comment.isPinned ? 'unpin' : 'pin',
    }
  }

  async function confirmPaidReaction() {
    const target = confirmTarget.value
    if (!target) return
    confirmTarget.value = null
    if (target.action === 'pin' || target.action === 'unpin') {
      await executePin(target.comment, target.action === 'pin')
      return
    }
    await executeReaction(target.comment, target.action)
  }

  function requestOpReaction(action: CommentReactionAction) {
    if (!detail.value) return
    const opTarget: CommentItem = {
      id: 'op-0',
      commentId: detail.value.opCommentId,
      floor: 0,
      author: detail.value.author,
      authorUid: detail.value.authorUid,
      contentHtml: '',
      createdAt: detail.value.publishedAt,
      upvoteCount: detail.value.upvoteCount,
      likeCount: detail.value.likeCount,
      dislikeCount: detail.value.dislikeCount,
      upvoted: detail.value.upvoted,
      liked: detail.value.liked,
      disliked: detail.value.disliked,
    }
    requestReaction(opTarget, action)
  }

  function pendingOpAction(): CommentBusyAction | null {
    if (!detail.value?.opCommentId || pendingCommentId.value !== detail.value.opCommentId) return null
    return pendingAction.value
  }

  return {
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
  }
}
