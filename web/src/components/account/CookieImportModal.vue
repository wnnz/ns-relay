<script setup lang="ts">
import { ref } from 'vue'
import { KeyRound, ShieldCheck } from 'lucide-vue-next'
import GlassDialog from '@/components/ui/GlassDialog.vue'
import Button from '@/components/ui/Button.vue'
import Input from '@/components/ui/Input.vue'
import Textarea from '@/components/ui/Textarea.vue'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

const ns = useNsAccountStore()
const toast = useToastStore()

const rawInput = ref('')
const userAgent = ref('')
const saving = ref(false)

async function submit() {
  if (!rawInput.value.trim()) return
  saving.value = true
  try {
    const info = await ns.importCookie(rawInput.value.trim(), userAgent.value.trim())
    rawInput.value = ''
    ns.cookieModalOpen = false
    toast.push('NodeSeek 会话凭证已加密保存', {
      description: info.statusNote || (info.username ? `已识别账号：${info.username}` : undefined),
      variant: 'success',
    })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '导入失败'
    toast.push('导入失败', { description: msg, variant: 'error' })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <GlassDialog
    :open="ns.cookieModalOpen"
    title="绑定 NodeSeek 浏览器会话"
    description="支持直接粘贴 Cookie 字符串或浏览器 DevTools 中的 Copy as cURL，后端将以 AES-256-GCM 加密存入 PostgreSQL"
    @update:open="ns.cookieModalOpen = $event"
  >
    <div class="space-y-3.5">
      <div class="rounded-2xl bg-accent/60 p-3 text-xs text-muted-foreground space-y-1 leading-relaxed">
        <p class="font-medium text-foreground flex items-center gap-1.5">
          <ShieldCheck class="h-3.5 w-3.5 text-primary" />
          获取方式（安全合规，不经第三方）
        </p>
        <p>1. 在你自己的浏览器打开并登录 <code>https://www.nodeseek.com</code>。</p>
        <p>2. 按 F12 打开 Network 面板，刷新页面，右键首个请求选择 <strong>Copy as cURL</strong>（推荐，同时提取 User-Agent 与 Cookie）。</p>
        <p>3. 粘贴到下方输入框，后端将自动清洗提取核心凭证并加密落盘。</p>
      </div>

      <div class="space-y-1.5">
        <label class="text-xs font-medium text-foreground">Cookie 或 Copy as cURL</label>
        <Textarea
          v-model="rawInput"
          :rows="5"
          placeholder="粘贴 curl 'https://www.nodeseek.com/' -H 'user-agent: ...' -b 'session=...; pjwt=...' 或直接粘贴 session=...; pjwt=..."
          class="font-mono text-xs"
        />
      </div>

      <div class="space-y-1.5">
        <label class="text-xs font-medium text-foreground">自定义 User-Agent（可选，粘贴 cURL 时自动识别）</label>
        <Input
          v-model="userAgent"
          placeholder="留空则自动使用 cURL 中的 UA 或默认浏览器 UA"
          class="text-xs"
        />
      </div>

      <div class="flex justify-end gap-2 pt-2">
        <Button variant="ghost" @click="ns.cookieModalOpen = false">取消</Button>
        <Button :disabled="saving || !rawInput.trim()" @click="submit">
          <KeyRound class="h-4 w-4" />
          {{ saving ? '加密保存并探活...' : '保存并校验' }}
        </Button>
      </div>
    </div>
  </GlassDialog>
</template>
