<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'
import {
  Blocks,
  BookOpen,
  CalendarCheck2,
  ChevronRight,
  FileSearch,
  FileText,
  KeyRound,
  MessageSquareText,
  Pin,
  Settings2,
  Terminal,
} from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

const route = useRoute()
const ns = useNsAccountStore()
const toast = useToastStore()
const checkingIn = ref(false)

const autoTime = computed(() => {
  const c = ns.autoCheckin.config
  if (!c.enabled) return ''
  return `${String(c.hour).padStart(2, '0')}:${String(c.minute).padStart(2, '0')}`
})

async function doCheckin(random: boolean) {
  checkingIn.value = true
  try {
    const res = await ns.checkin(random)
    toast.push(res.success ? '每日签到完成' : '签到提示', {
      description: res.message,
      variant: res.success ? 'success' : 'default',
    })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '签到请求失败'
    toast.push('签到失败', { description: msg, variant: 'error' })
  } finally {
    checkingIn.value = false
  }
}
</script>

<template>
  <aside
    class="hidden xl:flex w-[264px] shrink-0 flex-col sticky top-[3.25rem] self-start max-h-[calc(100dvh-4rem)] overflow-y-auto no-scrollbar m-2.5 rounded-xl border border-border bg-canvas/75 p-3 space-y-3.5 text-xs"
  >
    <!-- 概览 -->
    <section class="space-y-1">
      <div class="flex items-center justify-between px-1 pb-0.5 text-[11px] font-medium text-muted-foreground">
        <span>概览</span>
        <Pin class="h-3 w-3 opacity-65" />
      </div>
      <RouterLink
        to="/"
        class="flex h-7 items-center gap-2 rounded-lg px-2 text-foreground/85 hover:bg-secondary transition-colors"
      >
        <FileSearch class="h-3.5 w-3.5 text-muted-foreground" />
        <span>审查</span>
      </RouterLink>
      <button
        type="button"
        class="flex h-7 w-full items-center gap-2 rounded-lg px-2 text-foreground/85 hover:bg-secondary transition-colors cursor-pointer"
        @click="ns.openSearch()"
      >
        <FileText class="h-3.5 w-3.5 text-muted-foreground" />
        <span>文件</span>
      </button>
      <button
        type="button"
        class="flex h-7 w-full items-center gap-2 rounded-lg px-2 text-foreground/85 hover:bg-secondary transition-colors cursor-pointer"
        @click="ns.commandPaletteOpen = true"
      >
        <Terminal class="h-3.5 w-3.5 text-muted-foreground" />
        <span>终端</span>
      </button>
      <RouterLink
        to="/settings"
        class="flex h-7 items-center justify-between gap-2 rounded-lg px-2 text-foreground/85 hover:bg-secondary transition-colors"
      >
        <span class="flex items-center gap-2">
          <Blocks class="h-3.5 w-3.5 text-muted-foreground" />
          <span>插件</span>
        </span>
        <ChevronRight class="h-3 w-3 opacity-65 text-muted-foreground" />
      </RouterLink>
    </section>

    <!-- 侧边对话 (消息通知 / 收藏与足迹) -->
    <section class="border-t border-border/70 pt-2.5 space-y-1">
      <div class="flex items-center gap-1.5 px-1 pb-0.5 text-[11px] text-muted-foreground">
        <span>侧边对话</span>
        <span class="font-mono text-[10px] opacity-75">2</span>
      </div>
      <RouterLink
        to="/notifications"
        class="flex h-7 items-center justify-between gap-2 rounded-lg px-2 transition-colors"
        :class="
          route.name === 'notifications'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/85 hover:bg-secondary'
        "
      >
        <span class="flex items-center gap-2 min-w-0">
          <MessageSquareText class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
          <span class="truncate">消息通知</span>
        </span>
        <span
          v-if="ns.unreadCount > 0"
          class="rounded-md bg-primary/14 px-1.5 py-0 font-mono text-[10px] font-semibold text-primary shrink-0"
        >
          {{ ns.unreadCount > 99 ? '99+' : ns.unreadCount }}
        </span>
      </RouterLink>
      <RouterLink
        to="/library"
        class="flex h-7 items-center gap-2 rounded-lg px-2 transition-colors"
        :class="
          route.name === 'library'
            ? 'bg-secondary font-medium text-foreground'
            : 'text-foreground/85 hover:bg-secondary'
        "
      >
        <MessageSquareText class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">收藏与足迹</span>
      </RouterLink>
    </section>

    <!-- 产物 -->
    <section class="border-t border-border/70 pt-2.5 space-y-1">
      <div class="flex items-center gap-1.5 px-1 pb-0.5 text-[11px] text-muted-foreground">
        <span>产物</span>
        <span class="font-mono text-[10px] opacity-75">2</span>
      </div>
      <RouterLink
        to="/"
        class="flex h-7 items-center gap-2 rounded-lg px-2 text-foreground/85 hover:bg-secondary transition-colors"
      >
        <BookOpen class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">Feed Walkthrough</span>
      </RouterLink>
      <RouterLink
        to="/settings"
        class="flex h-7 items-center gap-2 rounded-lg px-2 text-foreground/85 hover:bg-secondary transition-colors"
      >
        <Settings2 class="h-3.5 w-3.5 shrink-0 text-muted-foreground" />
        <span class="truncate">Workspace Preferences</span>
      </RouterLink>
    </section>

    <!-- 任务进度 (会话状态与签到) -->
    <section class="border-t border-border/70 pt-2.5 space-y-1.5">
      <div class="flex items-center justify-between px-1 text-[11px] text-muted-foreground">
        <span>任务进度</span>
        <span class="font-mono text-[10px]">{{ autoTime ? `定时 ${autoTime}` : '就绪' }}</span>
      </div>

      <div class="rounded-lg border border-border bg-background p-2.5 space-y-2">
        <div class="flex items-center justify-between gap-2">
          <component
            :is="ns.account.uid ? 'RouterLink' : 'div'"
            :to="ns.account.uid ? `/user/${ns.account.uid}` : undefined"
            class="flex items-center gap-2 min-w-0 hover:text-primary transition-colors"
          >
            <span
              class="h-2 w-2 shrink-0 rounded-full"
              :class="ns.account.verified ? 'bg-emerald-500' : ns.account.bound ? 'bg-amber-500' : 'bg-muted-foreground/40'"
            />
            <span class="font-medium text-foreground truncate">
              {{ ns.account.username || (ns.account.bound ? '已导入会话' : '未连接') }}
            </span>
          </component>
          <span class="font-mono text-[10px] text-muted-foreground shrink-0">
            {{ ns.account.verified ? '运行中' : ns.account.bound ? '待验证' : '离线' }}
          </span>
        </div>

        <div v-if="ns.account.bound" class="grid grid-cols-2 gap-1.5">
          <Button
            size="sm"
            variant="secondary"
            class="h-7 px-2 text-[11px]"
            :disabled="checkingIn"
            title="随机签到"
            @click="doCheckin(true)"
          >
            <CalendarCheck2 class="h-3 w-3" />
            随机签到
          </Button>
          <Button
            size="sm"
            variant="secondary"
            class="h-7 px-2 text-[11px]"
            :disabled="checkingIn"
            title="固定签到"
            @click="doCheckin(false)"
          >
            固定签到
          </Button>
        </div>

        <Button
          v-else
          size="sm"
          variant="secondary"
          class="w-full h-7 text-[11px]"
          @click="ns.cookieModalOpen = true"
        >
          <KeyRound class="h-3 w-3" />
          连接会话凭证
        </Button>
      </div>
    </section>

    <!-- 当前额度 (实时账号/服务指标) -->
    <section class="border-t border-border/70 pt-2.5 space-y-1.5">
      <div class="flex items-center gap-1.5 px-1 text-[11px] text-muted-foreground">
        <span>当前额度</span>
        <span class="font-mono text-[10px] opacity-75">2</span>
      </div>

      <div class="space-y-1.5 px-0.5">
        <div class="flex items-center justify-between gap-1.5">
          <span class="font-medium text-foreground/90">Account</span>
          <div class="flex items-center gap-1 font-mono text-[10.5px]">
            <span class="rounded-md border border-border bg-background px-1.5 py-0.5 text-muted-foreground">
              Lv <strong class="text-foreground">{{ ns.account.rank ?? 0 }}</strong>
            </span>
            <span class="rounded-md border border-border bg-background px-1.5 py-0.5 text-muted-foreground">
              Pts <strong class="text-foreground">{{ ns.account.coin ?? 0 }}</strong>
            </span>
          </div>
        </div>

        <div class="flex items-center justify-between gap-1.5">
          <span class="font-medium text-foreground/90">Relay</span>
          <div class="flex items-center gap-1 font-mono text-[10.5px]">
            <span class="rounded-md border border-border bg-background px-1.5 py-0.5 text-muted-foreground">
              Img <strong class="text-foreground">{{ ns.nodeImage.configured ? '100%' : '0%' }}</strong>
            </span>
            <span class="rounded-md border border-border bg-background px-1.5 py-0.5 text-muted-foreground">
              Msg <strong class="text-foreground">{{ ns.unreadCount }}</strong>
            </span>
          </div>
        </div>
      </div>
    </section>
  </aside>
</template>
