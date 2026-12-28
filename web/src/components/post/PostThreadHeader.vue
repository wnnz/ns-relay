<script setup lang="ts">
import { Bookmark, Drumstick, Loader2, Lock, ThumbsDown, ThumbsUp } from 'lucide-vue-next'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import Badge from '@/components/ui/Badge.vue'
import MarkdownBody from './MarkdownBody.vue'
import { formatRelativeTime } from '@/lib/time'
import { isWorkspaceSkin } from '@/lib/skins'
import { usePreferencesStore } from '@/stores/preferences'
import type { CommentBusyAction } from '@/composables/useCommentActions'
import type { CommentReactionAction, PostDetail } from '@/types/feed'

defineProps<{
  detail: PostDetail
  bodyLoading: boolean
  pendingOpAction?: CommentBusyAction | null
}>()

const emit = defineEmits<{
  'go-first-page': []
  'react-op': [action: CommentReactionAction]
}>()

const prefs = usePreferencesStore()
</script>

<template>
  <!-- Workspace Disguise Skins (Codex & Antigravity): right-aligned user prompt bubble -->
  <article v-if="isWorkspaceSkin(prefs.skin)" class="flex flex-col items-end space-y-2 pt-1">
    <p
      v-if="prefs.skin === 'codex' && detail.publishedAt"
      class="w-full text-center text-[11.5px] text-muted-foreground/80 pb-1 select-none"
    >
      {{ formatRelativeTime(detail.publishedAt) }}
    </p>

    <div
      v-if="bodyLoading || detail.contentHtml || detail.page === 1"
      class="w-fit has-[.nsk-magic-tabs]:w-full has-[pre]:w-full min-w-0 max-w-[92%] sm:max-w-[84%] rounded-2xl px-4 py-3 space-y-2"
      :class="
        prefs.skin === 'codex'
          ? 'codex-user-bubble'
          : 'bg-primary/12 dark:bg-primary/18 text-foreground'
      "
    >
      <div v-if="bodyLoading" class="space-y-2 animate-pulse pt-0.5 min-w-[220px]">
        <div class="h-3.5 w-full rounded-md bg-background/40" />
        <div class="h-3.5 w-4/5 rounded-md bg-background/30" />
      </div>
      <MarkdownBody v-else-if="detail.contentHtml" :html="detail.contentHtml" />
      <p v-else class="text-[13.5px] leading-snug opacity-80">（无正文内容）</p>
    </div>

    <div class="flex flex-wrap items-center justify-end gap-2 px-1 text-[11px] text-muted-foreground">
      <RouterLink
        v-if="detail.authorUid"
        :to="`/user/${detail.authorUid}`"
        class="hover:text-foreground transition-colors"
      >
        {{ detail.author }}
      </RouterLink>
      <span v-else-if="detail.author">{{ detail.author }}</span>
      <span class="opacity-50">·</span>
      <RouterLink
        :to="detail.category && detail.category !== 'all' ? { path: '/', query: { category: detail.category } } : '/'"
        class="hover:text-foreground transition-colors"
      >
        {{ detail.categoryName }}
      </RouterLink>
      <span class="font-mono opacity-80">#{{ detail.id }}</span>
      <span
        v-if="detail.rank && detail.rank > 0"
        :title="detail.rank === 255 ? '私有主题（仅作者可见）' : `阅读权限要求：Lv.${detail.rank} 及以上`"
        class="inline-flex items-center gap-0.5 rounded-md bg-amber-500/12 px-1.5 py-0 font-mono text-[10.5px] font-medium text-amber-700 dark:text-amber-300"
      >
        <Lock class="h-2.5 w-2.5" />
        {{ detail.rank === 255 ? '私有' : `Lv.${detail.rank}` }}
      </span>
      <span v-if="detail.isReadOnly" class="rounded-md border border-border px-1.5 py-0 text-[10.5px]">只读</span>
      <span v-if="detail.publishedAt && prefs.skin !== 'codex'">
        · {{ formatRelativeTime(detail.publishedAt) }}
      </span>
      <template v-if="detail.opCommentId">
        <button
          type="button"
          class="inline-flex h-5 items-center gap-0.5 rounded-md px-1 hover:bg-secondary cursor-pointer disabled:cursor-default"
          :class="detail.upvoted ? 'text-primary font-medium' : ''"
          :disabled="Boolean(pendingOpAction) || Boolean(detail.upvoted)"
          title="点赞主楼"
          @click="emit('react-op', 'upvote')"
        >
          <Loader2 v-if="pendingOpAction === 'upvote'" class="h-3 w-3 animate-spin" />
          <ThumbsUp v-else class="h-3 w-3" />
          <span class="font-mono">{{ detail.upvoteCount ?? 0 }}</span>
        </button>
        <button
          type="button"
          class="inline-flex h-5 items-center gap-0.5 rounded-md px-1 hover:bg-secondary cursor-pointer disabled:cursor-default"
          :class="detail.liked ? 'text-amber-600 dark:text-amber-400 font-medium' : ''"
          :disabled="Boolean(pendingOpAction) || Boolean(detail.liked)"
          title="给主楼投喂鸡腿"
          @click="emit('react-op', 'like')"
        >
          <Loader2 v-if="pendingOpAction === 'like'" class="h-3 w-3 animate-spin" />
          <Drumstick v-else class="h-3 w-3" />
          <span class="font-mono">{{ detail.likeCount ?? 0 }}</span>
        </button>
        <button
          type="button"
          class="inline-flex h-5 items-center gap-0.5 rounded-md px-1 hover:bg-secondary cursor-pointer disabled:cursor-default"
          :class="detail.disliked ? 'text-rose-600 dark:text-rose-400 font-medium' : ''"
          :disabled="Boolean(pendingOpAction) || Boolean(detail.disliked)"
          title="点踩主楼"
          @click="emit('react-op', 'dislike')"
        >
          <Loader2 v-if="pendingOpAction === 'dislike'" class="h-3 w-3 animate-spin" />
          <ThumbsDown v-else class="h-3 w-3" />
          <span class="font-mono">{{ detail.dislikeCount ?? 0 }}</span>
        </button>
      </template>
      <button
        v-if="detail.page > 1 && !detail.contentHtml && !bodyLoading"
        type="button"
        class="font-medium text-link hover:text-link-hover hover:underline cursor-pointer"
        @click="emit('go-first-page')"
      >
        回到第 1 页查看主楼
      </button>
    </div>
  </article>

  <!-- Default NSRelay glassmorphism thread card -->
  <article v-else class="glass-card rounded-2xl p-4 sm:p-5 space-y-3">
    <header :class="detail.contentHtml || bodyLoading ? 'space-y-2 pb-2.5 border-b border-border/70' : 'space-y-2'">
      <div class="flex flex-wrap items-center gap-2">
        <RouterLink
          :to="detail.category && detail.category !== 'all' ? { path: '/', query: { category: detail.category } } : '/'"
          :title="`查看「${detail.categoryName}」板块更多主题`"
        >
          <Badge variant="default" class="text-[11px] px-2 py-0 hover:brightness-110 transition-[filter] cursor-pointer">
            {{ detail.categoryName }}
          </Badge>
        </RouterLink>
        <Badge
          v-if="detail.rank && detail.rank > 0"
          variant="warning"
          class="text-[11px] px-1.5 py-0"
          :title="detail.rank === 255 ? '私有主题（仅作者可见）' : `阅读权限要求：Lv.${detail.rank} 及以上`"
        >
          <Lock class="h-3 w-3" />
          {{ detail.rank === 255 ? '私有' : `阅读权限 Lv.${detail.rank}+` }}
        </Badge>
        <Badge v-if="detail.isReadOnly" variant="outline" class="text-[11px] px-1.5 py-0">
          只读
        </Badge>
        <span class="font-mono text-xs text-muted-foreground">#{{ detail.id }}</span>
        <span v-if="detail.publishedAt" class="text-xs text-muted-foreground ml-auto">
          {{ formatRelativeTime(detail.publishedAt) }}
        </span>
      </div>
      <h1 class="text-base sm:text-lg font-semibold leading-snug tracking-tight">
        {{ detail.title }}
      </h1>
      <div class="flex flex-wrap items-center justify-between gap-2 text-xs text-muted-foreground">
        <div class="flex flex-wrap items-center gap-2">
          <RouterLink
            v-if="detail.authorUid"
            :to="`/user/${detail.authorUid}`"
            class="inline-flex items-center gap-1.5 font-medium text-foreground hover:text-primary transition-colors"
          >
            <AvatarImg :src="detail.authorAvatar" :name="detail.author || 'U'" class="h-5 w-5 rounded-md text-[10px]" />
            <span>{{ detail.author }}</span>
          </RouterLink>
          <span v-else-if="detail.author" class="inline-flex items-center gap-1.5 font-medium text-foreground">
            <AvatarImg :src="detail.authorAvatar" :name="detail.author" class="h-5 w-5 rounded-md text-[10px]" />
            <span>{{ detail.author }}</span>
          </span>
          <span v-if="detail.views > 0">· {{ detail.views }} 浏览</span>
          <span v-if="detail.replies > 0">· {{ detail.replies }} 回复</span>
          <span v-if="detail.collectionCount && detail.collectionCount > 0" class="inline-flex items-center gap-0.5">
            · <Bookmark class="h-3 w-3 opacity-75" /> {{ detail.collectionCount }} 收藏
          </span>
        </div>
        <button
          v-if="detail.page > 1 && !detail.contentHtml && !bodyLoading"
          type="button"
          class="text-xs font-medium text-link hover:text-link-hover hover:underline cursor-pointer"
          @click="emit('go-first-page')"
        >
          回到第 1 页查看主楼
        </button>
      </div>
    </header>

    <div v-if="bodyLoading" class="space-y-2.5 animate-pulse pt-1">
      <div class="h-4 w-full rounded-md bg-muted/75" />
      <div class="h-4 w-5/6 rounded-md bg-muted/65" />
      <div class="h-4 w-2/3 rounded-md bg-muted/55" />
    </div>
    <MarkdownBody v-else-if="detail.contentHtml" :html="detail.contentHtml" />

    <footer
      v-if="detail.opCommentId && !bodyLoading"
      class="flex flex-wrap items-center justify-end gap-2 pt-2 border-t border-border/55 text-xs text-muted-foreground select-none"
    >
      <button
        type="button"
        class="inline-flex h-7 items-center gap-1 rounded-lg px-2 transition-colors cursor-pointer disabled:cursor-default"
        :class="
          detail.upvoted
            ? 'bg-primary/12 text-primary font-medium'
            : 'glass-pill hover:text-foreground'
        "
        :disabled="Boolean(pendingOpAction) || Boolean(detail.upvoted)"
        :title="detail.upvoted ? '已点赞主楼' : '点赞主楼（免费，为作者增加星尘）'"
        @click="emit('react-op', 'upvote')"
      >
        <Loader2 v-if="pendingOpAction === 'upvote'" class="h-3.5 w-3.5 animate-spin" />
        <ThumbsUp v-else class="h-3.5 w-3.5" />
        <span class="font-mono">{{ detail.upvoteCount ?? 0 }}</span>
      </button>

      <button
        type="button"
        class="inline-flex h-7 items-center gap-1 rounded-lg px-2 transition-colors cursor-pointer disabled:cursor-default"
        :class="
          detail.liked
            ? 'bg-amber-500/14 text-amber-600 dark:text-amber-400 font-medium'
            : 'glass-pill hover:text-amber-600 dark:hover:text-amber-400'
        "
        :disabled="Boolean(pendingOpAction) || Boolean(detail.liked)"
        :title="detail.liked ? '已投喂鸡腿' : '给楼主投喂鸡腿'"
        @click="emit('react-op', 'like')"
      >
        <Loader2 v-if="pendingOpAction === 'like'" class="h-3.5 w-3.5 animate-spin" />
        <Drumstick v-else class="h-3.5 w-3.5" />
        <span class="font-mono">{{ detail.likeCount ?? 0 }}</span>
      </button>

      <button
        type="button"
        class="inline-flex h-7 items-center gap-1 rounded-lg px-2 transition-colors cursor-pointer disabled:cursor-default"
        :class="
          detail.disliked
            ? 'bg-rose-500/14 text-rose-600 dark:text-rose-400 font-medium'
            : 'glass-pill hover:text-rose-600 dark:hover:text-rose-400'
        "
        :disabled="Boolean(pendingOpAction) || Boolean(detail.disliked)"
        :title="detail.disliked ? '已点踩主楼' : '点踩主楼（反对，消耗 2 鸡腿）'"
        @click="emit('react-op', 'dislike')"
      >
        <Loader2 v-if="pendingOpAction === 'dislike'" class="h-3.5 w-3.5 animate-spin" />
        <ThumbsDown v-else class="h-3.5 w-3.5" />
        <span class="font-mono">{{ detail.dislikeCount ?? 0 }}</span>
      </button>
    </footer>
  </article>
</template>
