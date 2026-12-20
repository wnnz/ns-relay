<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { BellRing, Send } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import Badge from '@/components/ui/Badge.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import Input from '@/components/ui/Input.vue'
import WebPushPanel from './WebPushPanel.vue'
import { extrasApi } from '@/api/extras'
import { useToastStore } from '@/stores/toast'
import type { PushConfigView } from '@/types/extras'
import { ApiRequestError } from '@/types/api'

const toast = useToastStore()
const view = ref<PushConfigView>({
  publicBaseUrl: '',
  notifyCheckin: true,
  notifyCookieExpiry: true,
  notifyKeywords: true,
  tgConfigured: false,
  tgChatId: '',
  barkConfigured: false,
  webhookConfigured: false,
  webPushCount: 0,
})

const tgBotToken = ref('')
const tgChatId = ref('')
const barkUrl = ref('')
const webhookUrl = ref('')
const webhookSecret = ref('')
const saving = ref(false)
const testing = ref(false)

async function load() {
  try {
    view.value = await extrasApi.getPushConfig()
    if (!view.value.publicBaseUrl || view.value.publicBaseUrl.includes('nsrelay.example.com')) {
      view.value.publicBaseUrl = window.location.origin
    }
    tgChatId.value = view.value.tgChatId
  } catch {
    // ignore initial load failure
  }
}

onMounted(() => void load())

async function save(clear?: 'tg' | 'bark' | 'webhook') {
  saving.value = true
  try {
    view.value = await extrasApi.updatePushConfig({
      publicBaseUrl: view.value.publicBaseUrl,
      notifyCheckin: view.value.notifyCheckin,
      notifyCookieExpiry: view.value.notifyCookieExpiry,
      notifyKeywords: view.value.notifyKeywords,
      tgBotToken: tgBotToken.value,
      tgChatId: tgChatId.value,
      clearTg: clear === 'tg',
      barkUrl: barkUrl.value,
      clearBark: clear === 'bark',
      webhookUrl: webhookUrl.value,
      webhookSecret: webhookSecret.value,
      clearWebhook: clear === 'webhook',
    })
    tgBotToken.value = ''
    barkUrl.value = ''
    webhookUrl.value = ''
    webhookSecret.value = ''
    tgChatId.value = view.value.tgChatId
    toast.push('推送通道配置已加密保存', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '保存失败'
    toast.push('保存失败', { description: msg, variant: 'error' })
  } finally {
    saving.value = false
  }
}

async function testPush() {
  testing.value = true
  try {
    await extrasApi.testPush()
    toast.push('测试推送已发送', { description: '请检查手机或接收端消息', variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '发送失败'
    toast.push('测试推送失败', { description: msg, variant: 'error' })
  } finally {
    testing.value = false
  }
}
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-2">
      <div class="flex items-center gap-2.5">
        <GlassIconBadge :icon="BellRing" tone="emerald" size="sm" />
        <h2 class="text-sm font-semibold">消息推送通道（Telegram / Bark / Webhook）</h2>
      </div>
      <div class="flex items-center gap-1.5">
        <Badge :variant="view.webPushCount > 0 ? 'success' : 'outline'">浏览器</Badge>
        <Badge :variant="view.tgConfigured ? 'success' : 'outline'">TG</Badge>
        <Badge :variant="view.barkConfigured ? 'success' : 'outline'">Bark</Badge>
        <Badge :variant="view.webhookConfigured ? 'success' : 'outline'">Webhook</Badge>
      </div>
    </div>

    <WebPushPanel />

    <div class="flex flex-wrap gap-3 text-xs">
      <label class="inline-flex items-center gap-1.5 cursor-pointer">
        <input v-model="view.notifyCheckin" type="checkbox" class="accent-sky-500" />
        <span>自动签到结果</span>
      </label>
      <label class="inline-flex items-center gap-1.5 cursor-pointer">
        <input v-model="view.notifyCookieExpiry" type="checkbox" class="accent-sky-500" />
        <span>Cookie 过期预警</span>
      </label>
      <label class="inline-flex items-center gap-1.5 cursor-pointer">
        <input v-model="view.notifyKeywords" type="checkbox" class="accent-sky-500" />
        <span>蹲鸡关键词命中</span>
      </label>
    </div>

    <div class="space-y-3">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <Input
          v-model="tgBotToken"
          name="ns-tg-token"
          secret
          :placeholder="view.tgConfigured ? 'Telegram Bot Token（已配置，留空保持不变）' : 'Telegram Bot Token'"
          class="h-9 font-mono text-xs"
        />
        <div class="flex gap-1.5">
          <Input v-model="tgChatId" name="ns-tg-chat" no-autofill placeholder="Telegram Chat ID" class="h-9 font-mono text-xs flex-1" />
          <Button v-if="view.tgConfigured" size="md" variant="ghost" class="text-destructive" @click="save('tg')">
            清除
          </Button>
        </div>
      </div>

      <div class="flex gap-1.5">
        <Input
          v-model="barkUrl"
          name="ns-bark-url"
          secret
          :placeholder="view.barkConfigured ? 'Bark 推送地址（已配置，留空保持不变）' : 'Bark URL，例如 https://api.day.app/your_key'"
          class="h-9 font-mono text-xs flex-1"
        />
        <Button v-if="view.barkConfigured" size="md" variant="ghost" class="text-destructive" @click="save('bark')">
          清除
        </Button>
      </div>

      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2">
        <Input
          v-model="webhookUrl"
          name="ns-webhook-url"
          secret
          :placeholder="view.webhookConfigured ? 'Webhook URL（已配置，留空保持不变）' : '通用 Webhook URL (POST JSON)'"
          class="h-9 font-mono text-xs"
        />
        <div class="flex gap-1.5">
          <Input
            v-model="webhookSecret"
            name="ns-webhook-secret"
            secret
            placeholder="Webhook Secret（可选 Header）"
            class="h-9 font-mono text-xs flex-1"
          />
          <Button v-if="view.webhookConfigured" size="md" variant="ghost" class="text-destructive" @click="save('webhook')">
            清除
          </Button>
        </div>
      </div>
    </div>

    <div class="flex flex-wrap items-center justify-between gap-2 pt-1">
      <Input v-model="view.publicBaseUrl" name="ns-public-url" no-autofill placeholder="公网访问地址，用于生成直达链接" class="h-8 max-w-xs text-xs font-mono" />
      <div class="flex items-center gap-2">
        <Button size="sm" variant="secondary" :disabled="testing" @click="testPush">
          <Send class="h-3.5 w-3.5" />
          {{ testing ? '发送中...' : '测试推送' }}
        </Button>
        <Button size="sm" :disabled="saving" @click="save()">
          {{ saving ? '保存中...' : '保存通道' }}
        </Button>
      </div>
    </div>
  </section>
</template>
