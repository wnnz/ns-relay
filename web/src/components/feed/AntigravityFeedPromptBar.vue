<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ArrowRight, ArrowUp, AudioLines, ChevronDown, Mic, Plus, RefreshCw, Sparkles } from 'lucide-vue-next'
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

const router = useRouter()
const ns = useNsAccountStore()
const prefs = usePreferencesStore()
const query = ref('')

const sources: Array<{ value: FeedSource; label: string }> = [
  { value: 'auto', label: '智能' },
  { value: 'web', label: '网页' },
  { value: 'rss', label: 'RSS' },
]

const currentSourceLabel = computed(
  () => sources.find((s) => s.value === prefs.feedSource)?.label ?? '智能',
)

function cycleFeedSource() {
  const idx = sources.findIndex((s) => s.value === prefs.feedSource)
  const next = sources[(idx + 1) % sources.length]
  if (next) prefs.feedSource = next.value
}

function submitSearch() {
  const q = query.value.trim()
  const catQuery = props.category && props.category !== 'all' ? { category: props.category } : {}
  if (!q) {
    void router.push({ path: '/search', query: catQuery })
    return
  }
  query.value = ''
  void router.push({ path: '/search', query: { q, ...catQuery } })
}
</script>

<template>
  <Teleport defer to="#ag-composer-slot">
    <!-- Codex 1:1 Bottom Composer ("和 Codex 一起工作") -->
    <form
      v-if="prefs.skin === 'codex'"
      class="codex-composer-surface px-4 pt-3 pb-2.5 space-y-2.5"
      @submit.prevent="submitSearch"
    >
      <input
        v-model="query"
        type="text"
        name="codex-feed-prompt"
        autocomplete="off"
        data-1p-ignore="true"
        data-lpignore="true"
        placeholder="和 Codex 一起工作"
        class="h-6 w-full bg-transparent text-[13.5px] leading-6 text-foreground placeholder:text-muted-foreground/75 focus:outline-none"
      />

      <div class="flex items-center justify-between gap-2">
        <div class="flex items-center gap-2 text-[12px]">
          <button
            type="button"
            class="inline-flex h-6 w-6 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer -ml-1"
            title="新建聊天 / 发布新主题"
            @click="ns.newPostOpen = true"
          >
            <Plus class="h-4 w-4" />
          </button>

          <button
            type="button"
            class="codex-access-text inline-flex items-center gap-1 rounded-md px-1 py-0.5 font-medium hover:opacity-85 transition-opacity cursor-pointer"
            :title="`数据源：${currentSourceLabel}（点击切换 智能/网页/RSS）`"
            @click="cycleFeedSource"
          >
            <span>完全访问</span>
            <span v-if="prefs.feedSource !== 'auto'" class="font-mono text-[10.5px] uppercase opacity-80">
              · {{ prefs.feedSource }}
            </span>
          </button>
        </div>

        <div class="flex items-center gap-2 shrink-0 text-[12px] text-muted-foreground">
          <button
            type="button"
            class="hidden sm:inline-flex items-center gap-1 rounded-md px-1.5 py-0.5 hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            :title="`当前板块：${categoryTitle}`"
            @click="ns.commandPaletteOpen = true"
          >
            <span>GPT-5.3 Astra 高</span>
            <ChevronDown class="h-3.5 w-3.5 opacity-70" />
          </button>

          <button
            type="button"
            class="inline-flex h-7 w-7 items-center justify-center rounded-lg text-muted-foreground hover:bg-secondary hover:text-foreground transition-colors cursor-pointer"
            :disabled="refreshing"
            title="刷新当前列表"
            @click="emit('refresh')"
          >
            <RefreshCw v-if="refreshing" class="h-3.5 w-3.5 animate-spin" />
            <Mic v-else class="h-3.5 w-3.5" />
          </button>

          <button
            type="submit"
            class="codex-send-btn inline-flex h-7 w-7 items-center justify-center rounded-xl hover:opacity-90 transition-opacity cursor-pointer"
            title="检索工作区"
            aria-label="检索工作区"
          >
            <ArrowUp v-if="query.trim()" class="h-3.5 w-3.5" />
            <AudioLines v-else class="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </form>

    <!-- Antigravity 2.0 Bottom Prompt Bar -->
    <form
      v-else
      class="ns-reply-box rounded-2xl border border-border bg-background px-3.5 pt-2.5 pb-2 space-y-1.5"
      @submit.prevent="submitSearch"
    >
      <input
        v-model="query"
        type="text"
        name="ag-feed-prompt"
        autocomplete="off"
        data-1p-ignore="true"
        data-lpignore="true"
        :placeholder="`输入消息，检索「${categoryTitle}」或点击 + 新建会话`"
        class="h-6 w-full bg-transparent text-[13.5px] leading-6 text-foreground placeholder:text-muted-foreground/75 focus:outline-none"
      />

      <div class="flex flex-wrap items-center justify-between gap-2">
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
          <span class="inline-flex items-center gap-1">
            <Sparkles class="h-3.5 w-3.5 text-primary" />
            <span class="font-medium text-foreground">Antigravity</span>
            <span class="text-muted-foreground">{{ categoryTitle }}</span>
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
          <button
            type="submit"
            class="inline-flex h-7 w-7 items-center justify-center rounded-xl transition-colors cursor-pointer"
            :class="query.trim() ? 'bg-primary text-primary-foreground' : 'bg-foreground text-background hover:opacity-90'"
            title="搜索主题"
            aria-label="搜索主题"
          >
            <ArrowRight class="h-3.5 w-3.5" />
          </button>
        </div>
      </div>
    </form>
  </Teleport>
</template>
