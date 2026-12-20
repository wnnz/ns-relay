<script setup lang="ts">
import Badge from '@/components/ui/Badge.vue'
import MarkdownBody from './MarkdownBody.vue'
import { formatRelativeTime } from '@/lib/utils'
import type { PostDetail } from '@/types/feed'

defineProps<{
  detail: PostDetail
  bodyLoading: boolean
}>()

const emit = defineEmits<{
  'go-first-page': []
}>()
</script>

<template>
  <article class="glass-card rounded-2xl p-4 sm:p-5 space-y-3">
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
