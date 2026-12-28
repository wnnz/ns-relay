<script setup lang="ts">
import { Award, Coins, FileText, MessageSquare } from 'lucide-vue-next'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import Badge from '@/components/ui/Badge.vue'
import MarkdownBody from '@/components/post/MarkdownBody.vue'
import type { UserActivityTab } from '@/components/user/UserActivityPanel.vue'
import type { UserProfile } from '@/types/account'

defineProps<{
  profile: UserProfile
  formattedJoinedAt: string
  activeTab: UserActivityTab
}>()

const emit = defineEmits<{
  'update:activeTab': [tab: UserActivityTab]
}>()
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-4">
    <div class="flex items-center gap-3">
      <AvatarImg
        :src="profile.avatar"
        :name="profile.username"
        class="h-14 w-14 rounded-xl text-lg ring-2 ring-border"
      />
      <div class="space-y-1 min-w-0">
        <div class="flex flex-wrap items-center gap-2">
          <h1 class="text-base sm:text-lg font-semibold truncate">{{ profile.username }}</h1>
          <Badge variant="default">Lv.{{ profile.rank }}</Badge>
        </div>
        <p v-if="profile.bio" class="text-xs text-muted-foreground">{{ profile.bio }}</p>
        <p v-if="formattedJoinedAt" class="text-[11px] font-mono text-muted-foreground">
          加入时间：{{ formattedJoinedAt }}
        </p>
      </div>
    </div>

    <div class="grid grid-cols-2 sm:grid-cols-4 gap-3">
      <div class="glass-panel rounded-xl p-3 text-center">
        <Award class="h-4 w-4 mx-auto text-sky-500 mb-1" />
        <p class="font-mono text-base font-semibold">{{ profile.rank }}</p>
        <p class="text-[11px] text-muted-foreground">等级</p>
      </div>
      <div class="glass-panel rounded-xl p-3 text-center">
        <Coins class="h-4 w-4 mx-auto text-amber-500 mb-1" />
        <p class="font-mono text-base font-semibold">{{ profile.coin }}</p>
        <p class="text-[11px] text-muted-foreground">鸡腿</p>
      </div>
      <button
        type="button"
        class="glass-panel rounded-xl p-3 text-center transition-colors cursor-pointer"
        :class="activeTab === 'posts' ? 'ring-1 ring-primary/55 bg-primary/8' : 'hover:bg-accent/45'"
        @click="emit('update:activeTab', 'posts')"
      >
        <FileText class="h-4 w-4 mx-auto text-indigo-500 mb-1" />
        <p class="font-mono text-base font-semibold">{{ profile.postCount }}</p>
        <p class="text-[11px] text-muted-foreground">主题</p>
      </button>
      <button
        type="button"
        class="glass-panel rounded-xl p-3 text-center transition-colors cursor-pointer"
        :class="activeTab === 'comments' ? 'ring-1 ring-primary/55 bg-primary/8' : 'hover:bg-accent/45'"
        @click="emit('update:activeTab', 'comments')"
      >
        <MessageSquare class="h-4 w-4 mx-auto text-emerald-500 mb-1" />
        <p class="font-mono text-base font-semibold">{{ profile.commentCount }}</p>
        <p class="text-[11px] text-muted-foreground">回复</p>
      </button>
    </div>

    <div v-if="profile.readme" class="glass-panel rounded-xl p-4 max-h-56 overflow-y-auto">
      <MarkdownBody :markdown="profile.readme" />
    </div>
  </section>
</template>
