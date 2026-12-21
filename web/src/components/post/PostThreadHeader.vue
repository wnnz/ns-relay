<script setup lang="ts">
import Badge from '@/components/ui/Badge.vue'
import MarkdownBody from './MarkdownBody.vue'
import { formatRelativeTime } from '@/lib/utils'
import { usePreferencesStore } from '@/stores/preferences'
import type { PostDetail } from '@/types/feed'

defineProps<{
  detail: PostDetail
  bodyLoading: boolean
}>()

const emit = defineEmits<{
  'go-first-page': []
}>()

const prefs = usePreferencesStore()
</script>

<template>
  <!-- Antigravity 2.0: right-aligned user prompt bubble (title already shown in top breadcrumb bar) -->
  <article v-if="prefs.skin === 'antigravity'" class="flex flex-col items-end space-y-1.5 pt-2">
    <div
      v-if="bodyLoading || detail.contentHtml || detail.page === 1"
      class="w-fit has-[.nsk-magic-tabs]:w-full has-[pre]:w-full min-w-0 max-w-[92%] sm:max-w-[84%] rounded-2xl bg-primary/12 dark:bg-primary/18 px-4 py-3 text-foreground space-y-2"
    >
      <div v-if="bodyLoading" class="space-y-2 animate-pulse pt-0.5 min-w-[220px]">
        <div class="h-3.5 w-full rounded-md bg-background/60" />
        <div class="h-3.5 w-4/5 rounded-md bg-background/50" />
      </div>
      <MarkdownBody v-else-if="detail.contentHtml" :html="detail.contentHtml" />
      <p v-else class="text-[13.5px] leading-snug text-muted-foreground">（无正文内容）</p>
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
      <span>{{ detail.categoryName }}</span>
      <span class="font-mono opacity-80">#{{ detail.id }}</span>
      <span v-if="detail.publishedAt">· {{ formatRelativeTime(detail.publishedAt) }}</span>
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
  </article>
</template>
