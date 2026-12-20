<script setup lang="ts">
import { computed } from 'vue'
import { PenSquare } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import BrandMark from './BrandMark.vue'
import ThemeToggle from './ThemeToggle.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const skinMeta = computed(() => getSkinMeta(prefs.skin))
</script>

<template>
  <header class="md:hidden sticky top-0 z-30 mobile-topbar-shell px-2.5">
    <div class="glass-bar flex h-11 items-center justify-between rounded-2xl px-2.5">
      <RouterLink to="/" class="flex items-center gap-2 min-w-0">
        <BrandMark size="sm" />
        <span class="text-sm font-semibold tracking-tight truncate">{{ skinMeta.brandName }}</span>
      </RouterLink>

      <div class="flex items-center gap-1">
        <RouterLink
          v-if="ns.account.uid"
          :to="`/user/${ns.account.uid}`"
          class="inline-flex h-8 w-8 items-center justify-center rounded-lg hover:bg-accent/70 transition-colors"
          title="我的主页（主题与评论）"
          aria-label="我的主页"
        >
          <AvatarImg
            :src="ns.account.avatar"
            :name="ns.account.username || 'Me'"
            class="h-6 w-6 rounded-md text-[10px]"
          />
        </RouterLink>
        <ThemeToggle />
        <Button
          size="sm"
          class="h-8 rounded-lg px-2.5 text-xs"
          aria-label="发布新主题"
          @click="ns.newPostOpen = true"
        >
          <PenSquare class="h-3.5 w-3.5" />
          <span class="hidden min-[380px]:inline">{{ prefs.skin === 'default' ? '发帖' : '新建' }}</span>
        </Button>
      </div>
    </div>
  </header>
</template>
