<script setup lang="ts">
import PostCard from '@/components/feed/PostCard.vue'
import { isWorkspaceSkin } from '@/lib/skins'
import { usePreferencesStore } from '@/stores/preferences'
import type { PostSummary } from '@/types/feed'

defineProps<{
  items: PostSummary[]
}>()

const prefs = usePreferencesStore()
</script>

<template>
  <div
    :class="
      isWorkspaceSkin(prefs.skin)
        ? 'space-y-0.5'
        : 'glass-card rounded-2xl divide-y divide-border/55 overflow-hidden'
    "
  >
    <PostCard v-for="item in items" :key="item.id" :post="item" />
  </div>
</template>
