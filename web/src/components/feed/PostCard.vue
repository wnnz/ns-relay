<script setup lang="ts">
import { onUnmounted } from 'vue'
import { Eye, FileText, MessageSquare, Pin, Sparkles } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import { prefetchPost } from '@/lib/viewCache'
import { formatRelativeTime } from '@/lib/utils'
import { usePreferencesStore } from '@/stores/preferences'
import type { PostSummary } from '@/types/feed'

const props = defineProps<{
  post: PostSummary
}>()

const prefs = usePreferencesStore()
let hoverTimer: number | null = null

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

onUnmounted(onMouseLeave)
</script>

<template>
  <!-- Antigravity 2.0: clean minimalist conversation / task row -->
  <RouterLink
    v-if="prefs.skin === 'antigravity'"
    :to="`/post/${post.id}`"
    class="group flex items-start gap-3 px-4 py-3 transition-colors hover:bg-canvas/80 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-inset focus-visible:ring-ring"
    @mouseenter="onMouseEnter"
    @mouseleave="onMouseLeave"
    @touchstart.passive="onTouchStart"
  >
    <span class="mt-0.5 shrink-0 text-muted-foreground">
      <Pin v-if="post.isPinned" class="h-3.5 w-3.5 text-amber-500" aria-label="置顶" />
      <Sparkles v-else-if="post.isFeatured" class="h-3.5 w-3.5 text-primary" aria-label="精华" />
      <FileText v-else class="h-3.5 w-3.5 opacity-75" />
    </span>

    <div class="min-w-0 flex-1 space-y-1">
      <h3 class="text-[14px] font-medium leading-snug text-foreground group-hover:text-primary transition-colors line-clamp-2">
        {{ post.title }}
      </h3>
      <div class="flex flex-wrap items-center gap-x-2 gap-y-0.5 text-[11.5px] text-muted-foreground">
        <span class="rounded-md bg-secondary px-1.5 py-0 text-[10.5px] font-medium text-secondary-foreground">
          {{ post.categoryName }}
        </span>
        <span class="font-mono text-[11px] opacity-80">#{{ post.id }}</span>
        <span class="truncate max-w-[140px]">{{ post.author }}</span>
        <span class="opacity-50">·</span>
        <span>{{ formatRelativeTime(post.publishedAt) }}</span>
      </div>
    </div>

    <span
      v-if="post.replies > 0"
      class="shrink-0 mt-0.5 rounded-md bg-emerald-500/10 px-1.5 py-0.5 font-mono text-[11px] font-medium text-emerald-700 dark:text-emerald-400"
    >
      +{{ post.replies }}
    </span>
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
          class="text-[13.5px] sm:text-[14.5px] font-medium leading-snug text-foreground group-hover:text-primary transition-colors line-clamp-1 sm:line-clamp-2"
        >
          {{ post.title }}
        </h3>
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
