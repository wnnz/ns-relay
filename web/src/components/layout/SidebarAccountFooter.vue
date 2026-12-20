<script setup lang="ts">
import { computed, ref } from 'vue'
import { CalendarCheck2, ImageIcon, KeyRound, ShieldCheck } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import AvatarImg from '@/components/ui/AvatarImg.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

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
  <div class="mt-2.5 pt-2.5 border-t border-border/60 space-y-2">
    <div class="rounded-xl bg-background/45 border border-border/60 p-2.5 space-y-2">
      <div class="flex items-center justify-between gap-1.5">
        <component
          :is="ns.account.uid ? 'RouterLink' : 'div'"
          :to="ns.account.uid ? `/user/${ns.account.uid}` : undefined"
          class="flex items-center gap-2 min-w-0 group"
        >
          <AvatarImg
            v-if="ns.account.bound && ns.account.username"
            :src="ns.account.avatar"
            :name="ns.account.username"
            class="h-7 w-7 rounded-lg text-[11px]"
          />
          <ShieldCheck v-else class="h-4 w-4 text-primary shrink-0" />
          <div class="min-w-0">
            <p class="text-xs font-semibold text-foreground truncate group-hover:text-primary transition-colors">
              {{ ns.account.username || (ns.account.bound ? '已导入会话' : 'NodeSeek 会话') }}
            </p>
            <p
              v-if="ns.account.verified && (ns.account.rank !== undefined || ns.account.coin !== undefined)"
              class="text-[10.5px] font-mono text-muted-foreground leading-tight"
            >
              Lv.{{ ns.account.rank ?? 0 }} · {{ ns.account.coin ?? 0 }} 鸡腿
            </p>
          </div>
        </component>
        <Badge
          :variant="ns.account.verified ? 'success' : ns.account.bound ? 'warning' : 'outline'"
          class="text-[10px] px-1.5 py-0 shrink-0"
        >
          {{ ns.account.verified ? '已连' : ns.account.bound ? '待验' : '未绑' }}
        </Badge>
      </div>

      <template v-if="ns.account.bound">
        <div class="grid grid-cols-2 gap-1.5">
          <Button
            size="sm"
            class="h-7 px-2 text-[11px]"
            :disabled="checkingIn"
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
            @click="doCheckin(false)"
          >
            固定签到
          </Button>
        </div>
      </template>

      <Button
        v-else
        size="sm"
        variant="secondary"
        class="w-full h-7 text-[11px]"
        @click="ns.cookieModalOpen = true"
      >
        <KeyRound class="h-3 w-3" />
        导入 Cookie / cURL
      </Button>

      <div class="flex items-center justify-between text-[10.5px] text-muted-foreground pt-0.5">
        <RouterLink to="/settings" class="inline-flex items-center gap-1 hover:text-primary">
          <ImageIcon class="h-3 w-3" />
          <span>图床 {{ ns.nodeImage.configured ? '已就绪' : '未配' }}</span>
        </RouterLink>
        <RouterLink to="/settings" class="font-mono hover:text-primary">
          {{ autoTime ? `自动 ${autoTime}` : '自动签到关' }}
        </RouterLink>
      </div>
    </div>
  </div>
</template>
