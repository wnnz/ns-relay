<script setup lang="ts">
import { Lock } from 'lucide-vue-next'
import Badge from '@/components/ui/Badge.vue'
import MarkdownBody from './MarkdownBody.vue'
import { formatRelativeTime } from '@/lib/utils'
import { isWorkspaceSkin } from '@/lib/skins'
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
      <span>{{ detail.categoryName }}</span>
      <span class="font-mono opacity-80">#{{ detail.id }}</span>
      <span
        v-if="detail.rank && detail.rank > 0"
        :title="detail.rank === 255 ? '私有主题（仅作者可见）' : `阅读权限要求：Lv.${detail.rank} 及以上`"
        class="inline-flex items-center gap-0.5 rounded-md bg-amber-500/12 px-1.5 py-0 font-mono text-[10.5px] font-medium text-amber-700 dark:text-amber-300"
      >
        <Lock class="h-2.5 w-2.5" />
        {{ detail.rank === 255 ? '私有' : `Lv.${detail.rank}` }}
      </span>
      <span v-if="detail.publishedAt && prefs.skin !== 'codex'">
        · {{ formatRelativeTime(detail.publishedAt) }}
      </span>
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
        <Badge
          v-if="detail.rank && detail.rank > 0"
          variant="warning"
          class="text-[11px] px-1.5 py-0"
          :title="detail.rank === 255 ? '私有主题（仅作者可见）' : `阅读权限要求：Lv.${detail.rank} 及以上`"
        >
          <Lock class="h-3 w-3" />
          {{ detail.rank === 255 ? '私有' : `阅读权限 Lv.${detail.rank}+` }}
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
