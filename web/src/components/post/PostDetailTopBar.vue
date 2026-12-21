<script setup lang="ts">
import { ArrowLeft, Bookmark, BookmarkCheck, ExternalLink, Pencil, Share } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import PageHeader from '@/components/ui/PageHeader.vue'
import { usePreferencesStore } from '@/stores/preferences'
import type { PostDetail } from '@/types/feed'

defineProps<{
  detail: PostDetail | null
  collecting: boolean
  canEdit?: boolean
}>()

const emit = defineEmits<{
  back: []
  'toggle-bookmark': []
  edit: []
}>()

const prefs = usePreferencesStore()
</script>

<template>
  <!-- Codex 1:1 compact header actions teleported into the 42px center bar -->
  <Teleport v-if="prefs.skin === 'codex'" defer to="#ag-topbar-slot">
    <div v-if="detail" class="flex items-center gap-0.5 text-xs text-muted-foreground">
      <button
        v-if="canEdit"
        type="button"
        class="inline-flex h-7 items-center gap-1 rounded-lg px-2 hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
        title="编辑主题"
        @click="emit('edit')"
      >
        <Pencil class="h-3.5 w-3.5" />
        <span class="hidden xl:inline">编辑</span>
      </button>
      <button
        type="button"
        class="inline-flex h-7 items-center gap-1 rounded-lg px-2 hover:bg-secondary transition-colors cursor-pointer"
        :class="detail.bookmarked ? 'text-primary font-medium' : 'text-muted-foreground hover:text-foreground'"
        :disabled="collecting"
        :title="detail.bookmarked ? '取消收藏' : '收藏主题'"
        @click="emit('toggle-bookmark')"
      >
        <BookmarkCheck v-if="detail.bookmarked" class="h-3.5 w-3.5" />
        <Bookmark v-else class="h-3.5 w-3.5" />
      </button>
      <a
        :href="detail.url"
        target="_blank"
        rel="noopener noreferrer"
        class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors"
        title="在原站打开"
      >
        <Share class="h-3.5 w-3.5" />
      </a>
    </div>
  </Teleport>

  <!-- Antigravity 2.0 teleported topbar -->
  <Teleport v-else-if="prefs.skin === 'antigravity'" defer to="#ag-topbar-slot">
    <div class="flex items-center justify-between gap-2 pb-2 border-b border-border/50 text-xs text-muted-foreground">
      <button
        type="button"
        class="inline-flex items-center gap-1 rounded-lg px-2 py-1 hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
        @click="emit('back')"
      >
        <ArrowLeft class="h-3.5 w-3.5" />
        <span>返回会话</span>
      </button>
      <div v-if="detail" class="flex items-center gap-1">
        <button
          v-if="canEdit"
          type="button"
          class="inline-flex items-center gap-1 rounded-lg px-2 py-1 text-muted-foreground hover:bg-secondary hover:text-foreground focus-visible:outline-none focus-visible:ring-1 focus-visible:ring-ring transition-colors cursor-pointer"
          @click="emit('edit')"
        >
          <Pencil class="h-3.5 w-3.5" />
          <span>编辑</span>
        </button>
        <button
          type="button"
          class="inline-flex items-center gap-1 rounded-lg px-2 py-1 hover:bg-secondary transition-colors cursor-pointer"
          :class="detail.bookmarked ? 'text-primary font-medium' : 'text-muted-foreground hover:text-foreground'"
          :disabled="collecting"
          @click="emit('toggle-bookmark')"
        >
          <BookmarkCheck v-if="detail.bookmarked" class="h-3.5 w-3.5" />
          <Bookmark v-else class="h-3.5 w-3.5" />
          <span>{{ detail.bookmarked ? '已收藏' : '收藏' }}</span>
        </button>
        <a
          :href="detail.url"
          target="_blank"
          rel="noopener noreferrer"
          class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground"
          title="在 NodeSeek 原站打开"
        >
          <ExternalLink class="h-3.5 w-3.5" />
        </a>
      </div>
    </div>
  </Teleport>

  <PageHeader v-else back-button sticky @back="emit('back')">
    <template v-if="detail" #actions>
      <Button
        v-if="canEdit"
        size="sm"
        variant="secondary"
        @click="emit('edit')"
      >
        <Pencil class="h-3.5 w-3.5" />
        <span>编辑</span>
      </Button>
      <Button
        size="sm"
        :variant="detail.bookmarked ? 'default' : 'secondary'"
        :disabled="collecting"
        @click="emit('toggle-bookmark')"
      >
        <BookmarkCheck v-if="detail.bookmarked" class="h-3.5 w-3.5" />
        <Bookmark v-else class="h-3.5 w-3.5" />
        <span>{{ detail.bookmarked ? '已收藏' : '收藏' }}</span>
      </Button>
      <a
        :href="detail.url"
        target="_blank"
        rel="noopener noreferrer"
        class="inline-flex h-8 w-8 items-center justify-center rounded-lg text-muted-foreground hover:bg-accent hover:text-foreground"
        title="在 NodeSeek 原站打开"
        aria-label="在 NodeSeek 原站打开"
      >
        <ExternalLink class="h-4 w-4" />
      </a>
    </template>
  </PageHeader>
</template>
