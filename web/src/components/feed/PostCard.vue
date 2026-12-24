<script setup lang="ts">
import { computed, onMounted, onUnmounted } from 'vue'
import { useRouter } from 'vue-router'
import { Eye, FileText, Lock, MessageSquare, Pin, Sparkles } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import { ensureReadHistoryLoaded, getLastReadPage } from '@/composables/useReadTracker'
import { prefetchPost } from '@/lib/viewCache'
import { formatRelativeTime } from '@/lib/utils'
import { usePreferencesStore } from '@/stores/preferences'
import type { PostSummary } from '@/types/feed'

const props = defineProps<{
  post: PostSummary
}>()

const router = useRouter()
const prefs = usePreferencesStore()
const lastReadPage = computed(() => getLastReadPage(props.post.id))
let hoverTimer: number | null = null

onMounted(() => ensureReadHistoryLoaded())

function jumpLastRead(event: MouseEvent) {
  if (lastReadPage.value <= 1) return
  event.preventDefault()
  event.stopPropagation()
  void router.push({ path: `/post/${props.post.id}`, query: { page: String(lastReadPage.value) } })
}

function onMouseEnter() {
  if (hoverTimer !== null) window.clearTimeout(hoverTimer)
  hoverTimer = window.setTimeout(() => {
    prefetchPost(props.post.id)
    hoverTimer = null
  }, 130)
}

function onMouseLeave() {
  if (hoverTimer !== null) {
    window.clearTimeout(hoverTimer)
    hoverTimer = null
  }
}

function onTouchStart() {
  prefetchPost(props.post.id)
}

function rankLabel(rank?: number): string {
  if (!rank || rank <= 0) return ''
  return rank === 255 ? '私有' : `Lv.${rank}`
}

function rankTitle(rank?: number): string {
  if (!rank || rank <= 0) return ''
  return rank === 255 ? '私有主题（仅作者可见）' : `需要 Lv.${rank} 及以上阅读权限`
}

onUnmounted(onMouseLeave)
</script>

<template>
  <!-- Codex Desktop: crisp bulleted report line with inline code badge -->
  <RouterLink
    v-if="prefs.skin === 'codex'"
    :to="`/post/${post.id}`"
    class="group flex items-start gap-2.5 rounded-lg px-2 py-1.5 transition-colors hover:bg-secondary/65 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
    @mouseenter="onMouseEnter"
    @mouseleave="onMouseLeave"
    @touchstart.passive="onTouchStart"
  >
    <span class="mt-[8px] shrink-0 flex items-center justify-center w-3">
      <Pin v-if="post.isPinned" class="h-3 w-3 text-amber-500" aria-label="置顶" />
      <Sparkles v-else-if="post.isFeatured" class="h-3 w-3 text-primary" aria-label="精华" />
      <span v-else class="h-1.5 w-1.5 rounded-full bg-foreground/80" />
    </span>

    <div class="min-w-0 flex-1 flex flex-wrap items-baseline justify-between gap-x-3 gap-y-0.5">
      <div class="min-w-0 flex-1">
        <span
          class="text-[13.5px] leading-relaxed group-hover:text-link transition-colors"
          :class="lastReadPage > 0 ? 'text-muted-foreground' : 'text-foreground'"
        >
          {{ post.title }}
        </span>
        <code class="ml-2 inline-flex items-center rounded-md border border-border bg-secondary px-1.5 py-0 font-mono text-[11px] text-muted-foreground">
          {{ post.categoryName }} #{{ post.id }}
        </code>
        <code
          v-if="post.rank && post.rank > 0"
          :title="rankTitle(post.rank)"
          class="ml-1.5 inline-flex items-center gap-0.5 rounded-md border border-amber-500/35 bg-amber-500/10 px-1.5 py-0 font-mono text-[11px] text-amber-700 dark:text-amber-300"
        >
          <Lock class="h-2.5 w-2.5" />
          <span>{{ rankLabel(post.rank) }}</span>
        </code>
      </div>
      <div class="flex items-center gap-2 shrink-0 text-[11.5px] text-muted-foreground">
        <span class="truncate max-w-[110px]">{{ post.author }}</span>
        <span class="opacity-50">·</span>
        <span>{{ formatRelativeTime(post.publishedAt) }}</span>
        <span v-if="post.replies > 0" class="font-mono text-[11px] text-foreground/75">
          {{ post.replies }}/{{ post.replies }}
        </span>
      </div>
    </div>
  </RouterLink>

  <!-- Antigravity 2.0: open Markdown-report bullet item on pure white canvas -->
  <RouterLink
    v-else-if="prefs.skin === 'antigravity'"
    :to="`/post/${post.id}`"
    class="group flex items-start gap-2.5 rounded-lg px-2 py-2 transition-colors hover:bg-canvas/90 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
    @mouseenter="onMouseEnter"
    @mouseleave="onMouseLeave"
    @touchstart.passive="onTouchStart"
  >
    <span class="mt-[7px] shrink-0 flex items-center justify-center w-3">
      <Pin v-if="post.isPinned" class="h-3 w-3 text-amber-500" aria-label="置顶" />
      <Sparkles v-else-if="post.isFeatured" class="h-3 w-3 text-primary" aria-label="精华" />
      <span v-else class="h-1.5 w-1.5 rounded-full bg-foreground/65" />
    </span>

    <div class="min-w-0 flex-1 space-y-0.5">
      <div class="flex items-baseline justify-between gap-3">
        <h3
          class="text-[14px] font-medium leading-relaxed group-hover:text-primary transition-colors line-clamp-2"
          :class="lastReadPage > 0 ? 'text-muted-foreground' : 'text-foreground'"
        >
          {{ post.title }}
        </h3>
        <span
          v-if="post.replies > 0"
          class="shrink-0 font-mono text-[11px] font-medium text-emerald-700 dark:text-emerald-400"
        >
          +{{ post.replies }}
        </span>
      </div>
      <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11.5px] text-muted-foreground">
        <span class="inline-flex items-center gap-1 rounded-md bg-secondary/85 px-1.5 py-0 text-[10.5px] font-mono text-foreground/80">
          <FileText class="h-2.5 w-2.5 opacity-70" />
          {{ post.categoryName }}
        </span>
        <span
          v-if="post.rank && post.rank > 0"
          :title="rankTitle(post.rank)"
          class="inline-flex items-center gap-0.5 rounded-md bg-amber-500/12 px-1.5 py-0 text-[10.5px] font-mono font-medium text-amber-700 dark:text-amber-300"
        >
          <Lock class="h-2.5 w-2.5" />
          <span>{{ rankLabel(post.rank) }}</span>
        </span>
        <span class="font-mono text-[11px] opacity-75">#{{ post.id }}</span>
        <span class="truncate max-w-[140px]">{{ post.author }}</span>
        <span class="opacity-50">·</span>
        <span>{{ formatRelativeTime(post.publishedAt) }}</span>
      </div>
    </div>
  </RouterLink>

  <!-- Default NSRelay glassmorphism forum card -->
  <RouterLink
    v-else
    :to="`/post/${post.id}`"
    class="group flex items-center gap-2.5 sm:gap-3 px-3 py-2 sm:px-3.5 sm:py-2.5 transition-colors hover:bg-background/55 dark:hover:bg-white/[0.04] focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
    @mouseenter="onMouseEnter"
    @mouseleave="onMouseLeave"
    @touchstart.passive="onTouchStart"
  >
    <AvatarImg
      :src="post.authorAvatar"
      :name="post.author"
      class="h-8 w-8 sm:h-9 sm:w-9 rounded-xl text-xs"
    />

    <div class="min-w-0 flex-1 space-y-0.5">
      <div class="flex items-center gap-1.5 min-w-0">
        <Pin v-if="post.isPinned" class="h-3 w-3 shrink-0 text-amber-500" aria-label="置顶" />
        <Sparkles v-if="post.isFeatured" class="h-3 w-3 shrink-0 text-emerald-500" aria-label="精华" />
        <h3
          class="text-[13.5px] sm:text-[14.5px] font-medium leading-snug group-hover:text-primary transition-colors line-clamp-1 sm:line-clamp-2"
          :class="lastReadPage > 0 ? 'text-foreground/62' : 'text-foreground'"
        >
          {{ post.title }}
        </h3>
        <Badge
          v-if="post.rank && post.rank > 0"
          variant="warning"
          class="shrink-0 text-[10px] leading-tight px-1.5 py-0"
          :title="rankTitle(post.rank)"
        >
          <Lock class="h-2.5 w-2.5" />
          {{ rankLabel(post.rank) }}
        </Badge>
        <Badge
          v-if="post.isReadOnly"
          variant="outline"
          class="shrink-0 text-[10px] leading-tight px-1.5 py-0"
          title="只读主题"
        >
          只读
        </Badge>
      </div>

      <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11px] text-muted-foreground">
        <Badge variant="default" class="text-[10px] leading-tight px-1.5 py-0">
          {{ post.categoryName }}
        </Badge>
        <span class="truncate max-w-[120px] sm:max-w-[160px] font-medium text-foreground/75">
          {{ post.author }}
        </span>
        <span class="opacity-50">·</span>
        <span>{{ formatRelativeTime(post.publishedAt) }}</span>
        <span v-if="post.views > 0" class="hidden sm:inline-flex items-center gap-0.5 font-mono">
          <Eye class="h-3 w-3 opacity-70" />
          {{ post.views }}
        </span>
        <button
          v-if="lastReadPage > 1"
          type="button"
          class="inline-flex items-center rounded-md bg-primary/10 px-1.5 py-0 font-mono text-[10px] text-primary hover:bg-primary/18 transition-colors cursor-pointer"
          :title="`跳转至上次阅读的第 ${lastReadPage} 页`"
          @click="jumpLastRead"
        >
          读至 P{{ lastReadPage }}
        </button>
        <span
          v-if="post.source === 'rss'"
          class="font-mono text-[10px] uppercase text-amber-600 dark:text-amber-400"
        >
          RSS
        </span>
      </div>
    </div>

    <div
      v-if="post.replies > 0"
      class="shrink-0 inline-flex h-5 items-center gap-1 rounded-md bg-secondary/80 px-1.5 font-mono text-[11px] font-medium text-muted-foreground group-hover:bg-primary/14 group-hover:text-primary transition-colors"
    >
      <MessageSquare class="h-3 w-3" />
      <span>{{ post.replies }}</span>
    </div>
  </RouterLink>
</template>
