<script setup lang="ts">
import { Bell, BellOff } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import { useWebPush } from '@/composables/useWebPush'

const wp = useWebPush()
</script>

<template>
  <div class="rounded-xl border border-border/70 bg-background/45 p-3 space-y-2">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2">
        <Bell class="h-3.5 w-3.5 text-sky-500" />
        <span class="text-xs font-semibold text-foreground">浏览器原生推送（Web Push）</span>
        <Badge :variant="wp.subscribed.value ? 'success' : 'outline'" class="text-[10px]">
          {{ wp.subscribed.value ? '本机已开启' : '本机未开启' }}
        </Badge>
        <span v-if="wp.subscribedCount.value > 0" class="text-[11px] text-muted-foreground">
          共 {{ wp.subscribedCount.value }} 台设备
        </span>
      </div>

      <template v-if="wp.supported.value">
        <Button
          v-if="!wp.subscribed.value"
          size="sm"
          class="h-7 px-2.5 text-xs"
          :disabled="wp.busy.value"
          @click="wp.enable"
        >
          <Bell class="h-3 w-3" />
          {{ wp.busy.value ? '请求权限中...' : '开启本机推送' }}
        </Button>
        <Button
          v-else
          size="sm"
          variant="ghost"
          class="h-7 px-2.5 text-xs text-destructive"
          :disabled="wp.busy.value"
          @click="wp.disable"
        >
          <BellOff class="h-3 w-3" />
          关闭本机推送
        </Button>
      </template>
      <span v-else class="text-[11px] text-muted-foreground">当前浏览器不支持 Web Push</span>
    </div>

    <p class="text-[11px] text-muted-foreground leading-relaxed">
      无需配置第三方 Bot，关闭网页也能接收蹲鸡命中、自动签到与 Cookie 过期系统通知；iOS Safari 请先「添加到主屏幕」后从桌面图标打开开启。
    </p>
  </div>
</template>
