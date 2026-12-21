<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import { Compass, Moon, Palette, PenSquare, Search, Settings, ShieldCheck, Bell, Bookmark, User } from 'lucide-vue-next'
import GlassDialog from '@/components/ui/GlassDialog.vue'
import Input from '@/components/ui/Input.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useTheme } from '@/composables/useTheme'
import { SKINS } from '@/lib/skins'

const router = useRouter()
const ns = useNsAccountStore()
const { prefs, cycleTheme } = useTheme()
const query = ref('')

watch(
  () => ns.commandPaletteOpen,
  (open) => {
    if (open) query.value = ''
  },
)

interface CommandAction {
  id: string
  label: string
  hint: string
  icon: unknown
  run: () => void
}

const actions = computed<CommandAction[]>(() => {
  const base: CommandAction[] = [
    { id: 'new-post', label: '发布新主题', hint: '快捷键 N', icon: PenSquare, run: () => (ns.newPostOpen = true) },
    { id: 'search', label: '前往站内搜索页面', hint: '快捷键 /', icon: Search, run: () => void router.push('/search') },
    { id: 'notifs', label: '查看消息通知', hint: '/notifications', icon: Bell, run: () => void router.push('/notifications') },
    { id: 'library', label: '收藏与阅读足迹', hint: '/library', icon: Bookmark, run: () => void router.push('/library') },
    { id: 'settings', label: '偏好、自动签到与蹲鸡监控', hint: '/settings', icon: Settings, run: () => void router.push('/settings') },
    { id: 'cookie', label: '导入 / 更新 NodeSeek Cookie', hint: '会话绑定', icon: ShieldCheck, run: () => (ns.cookieModalOpen = true) },
    { id: 'theme', label: '切换深浅外观主题', hint: '系统/浅色/深色', icon: Moon, run: () => cycleTheme() },
  ]
  const catActions: CommandAction[] = ns.categories.map((c) => ({
    id: `cat-${c.slug}`,
    label: `进入「${c.name}」板块`,
    hint: c.slug,
    icon: Compass,
    run: () => void router.push({ path: '/', query: c.slug === 'all' ? {} : { category: c.slug } }),
  }))
  const skinActions: CommandAction[] = prefs.canUseDisguiseSkin
    ? SKINS.map((s) => ({
        id: `skin-${s.id}`,
        label: `切换皮肤：${s.name}`,
        hint: s.shortName,
        icon: Palette,
        run: () => prefs.setSkin(s.id),
      }))
    : []
  const profileActions: CommandAction[] = ns.account.uid
    ? [
        {
          id: 'my-space',
          label: '我的主页（主题帖与评论）',
          hint: `/user/${ns.account.uid}`,
          icon: User,
          run: () => void router.push(`/user/${ns.account.uid}`),
        },
      ]
    : []
  const all = [...profileActions, ...base, ...skinActions, ...catActions]
  const q = query.value.trim().toLowerCase()
  if (!q) return all
  return all.filter((a) => a.label.toLowerCase().includes(q) || a.hint.toLowerCase().includes(q))
})

function execute(action: CommandAction) {
  ns.commandPaletteOpen = false
  action.run()
}

function submitDirectSearch() {
  const q = query.value.trim()
  if (!q) return
  ns.commandPaletteOpen = false
  void router.push({ path: '/search', query: { q } })
}
</script>

<template>
  <GlassDialog
    :open="ns.commandPaletteOpen"
    title="快捷命令面板"
    description="输入关键词快速跳转板块、执行操作或直接站内搜索（快捷键 Ctrl / Cmd + K）"
    class="max-w-lg"
    @update:open="ns.commandPaletteOpen = $event"
  >
    <div class="space-y-3">
      <Input
        v-model="query"
        name="ns-cmd-query"
        no-autofill
        placeholder="输入板块名、操作或按回车直接搜索帖子..."
        @keydown.enter.prevent="actions.length > 0 ? execute(actions[0]) : submitDirectSearch()"
      />

      <div class="max-h-72 overflow-y-auto space-y-1 pr-0.5">
        <button
          v-for="item in actions"
          :key="item.id"
          type="button"
          class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-left text-xs font-medium text-foreground hover:bg-accent cursor-pointer transition-colors"
          @click="execute(item)"
        >
          <span class="flex items-center gap-2 min-w-0">
            <component :is="item.icon" class="h-3.5 w-3.5 text-primary shrink-0" />
            <span class="truncate">{{ item.label }}</span>
          </span>
          <span class="font-mono text-[10px] text-muted-foreground shrink-0">{{ item.hint }}</span>
        </button>

        <button
          v-if="query.trim()"
          type="button"
          class="flex w-full items-center justify-between gap-2 rounded-xl px-3 py-2 text-left text-xs font-medium text-primary bg-primary/10 hover:bg-primary/15 cursor-pointer"
          @click="submitDirectSearch"
        >
          <span class="flex items-center gap-2 truncate">
            <Search class="h-3.5 w-3.5 shrink-0" />
            直接搜索 “{{ query.trim() }}”
          </span>
          <span class="font-mono text-[10px]">Enter</span>
        </button>
      </div>
    </div>
  </GlassDialog>
</template>
