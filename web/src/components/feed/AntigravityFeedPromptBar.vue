<script setup lang="ts">
import { ref } from 'vue'
import { ArrowRight, Plus, RefreshCw, Sparkles } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore, type FeedSource } from '@/stores/preferences'

const props = defineProps<{
  category: string
  categoryTitle: string
  refreshing: boolean
}>()

const emit = defineEmits<{
  refresh: []
}>()

const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const query = ref('')

const sources: Array<{ value: FeedSource; label: string }> = [
  { value: 'auto', label: '智能' },
  { value: 'web', label: '网页' },
  { value: 'rss', label: 'RSS' },
]

function submitSearch() {
  const q = query.value.trim()
  if (!q) {
    ns.openSearch({ category: props.category })
    return
  }
  query.value = ''
  ns.openSearch({ category: props.category, query: q })
}
</script>

<template>
  <div class="mt-auto sticky bottom-0 z-20 bg-background/95 pt-2 pb-2">
    <form
      class="ns-reply-box rounded-2xl border border-border bg-background px-4 pt-3 pb-2.5 space-y-2"
      @submit.prevent="submitSearch"
    >
    <input
      v-model="query"
      type="text"
      name="ag-feed-prompt"
      autocomplete="off"
      data-1p-ignore="true"
      data-lpignore="true"
      :placeholder="`输入消息检索「${categoryTitle}」，按 Enter 搜索或点击 + 新建会话...`"
      class="h-8 w-full bg-transparent text-[13.5px] text-foreground placeholder:text-muted-foreground/75 focus:outline-none"
    />

    <div class="flex flex-wrap items-center justify-between gap-2 pt-0.5">
      <div class="flex flex-wrap items-center gap-1.5 text-[11.5px] text-muted-foreground">
        <Button
          type="button"
          size="icon"
          variant="ghost"
          class="h-7 w-7 text-muted-foreground hover:text-foreground"
          title="发布新主题"
          @click="ns.newPostOpen = true"
        >
          <Plus class="h-4 w-4" />
        </Button>
        <span class="inline-flex items-center gap-1 text-foreground/80">
          <Sparkles class="h-3 w-3 text-muted-foreground" />
          <span>Antigravity</span>
        </span>
        <div class="inline-flex items-center gap-0.5 pl-1">
          <button
            v-for="src in sources"
            :key="src.value"
            type="button"
            class="rounded-md px-1.5 py-0.5 text-[11px] transition-colors cursor-pointer"
            :class="
              prefs.feedSource === src.value
                ? 'bg-secondary font-medium text-foreground'
                : 'text-muted-foreground hover:text-foreground'
            "
            @click="prefs.feedSource = src.value"
          >
            {{ src.label }}
          </button>
        </div>
      </div>

      <div class="flex items-center gap-1 shrink-0">
        <Button
          type="button"
          size="icon"
          variant="ghost"
          class="h-7 w-7 text-muted-foreground"
          :disabled="refreshing"
          title="刷新当前列表"
          @click="emit('refresh')"
        >
          <RefreshCw class="h-3.5 w-3.5" :class="refreshing ? 'animate-spin' : ''" />
        </Button>
        <Button
          type="submit"
          size="icon"
          class="h-8 w-8 rounded-xl"
          title="搜索主题"
          aria-label="搜索主题"
        >
          <ArrowRight class="h-4 w-4" />
        </Button>
      </div>
    </div>
    </form>
  </div>
</template>
