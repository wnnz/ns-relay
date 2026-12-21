import { ref, type Ref } from 'vue'
import { feedApi } from '@/api/feed'
import { postCache } from '@/lib/viewCache'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import type { CommentItem, CommentReactionAction, PostDetail } from '@/types/feed'
import { ApiRequestError } from '@/types/api'

export interface PendingPaidReaction {
  comment: CommentItem
  action: 'like' | 'dislike'
}

export function useCommentActions(detail: Ref<PostDetail | null>, currentPage: Ref<number>) {
  const ns = useNsAccountStore()
  const toast = useToastStore()

  const pendingCommentId = ref<number | null>(null)
  const pendingAction = ref<CommentReactionAction | null>(null)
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

  function pendingActionFor(comment: CommentItem): CommentReactionAction | null {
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

  function requestReaction(comment: CommentItem, action: CommentReactionAction) {
    if (!ns.account.bound) {
      toast.push('请先绑定 NodeSeek Cookie', {
        description: '绑定有效会话后即可点赞、投喂鸡腿与点踩',
        variant: 'error',
      })
      ns.cookieModalOpen = true
      return
    }
    if (!comment.commentId) {
      toast.push('当前数据源暂不支持楼层互动', {
        description: '请切换至网页模式并刷新帖子以加载完整楼层信息',
        variant: 'error',
      })
      return
    }
    if (action === 'upvote') {
      void executeReaction(comment, 'upvote')
      return
    }
    confirmTarget.value = { comment, action }
  }

  async function confirmPaidReaction() {
    const target = confirmTarget.value
    if (!target) return
    confirmTarget.value = null
    await executeReaction(target.comment, target.action)
  }

  return {
    confirmTarget,
    editingComment,
    editCommentOpen,
    canEditComment,
    pendingActionFor,
    openEditComment,
    requestReaction,
    confirmPaidReaction,
  }
}
