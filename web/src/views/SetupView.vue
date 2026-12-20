<script setup lang="ts">
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { ShieldPlus, Sparkles } from 'lucide-vue-next'
import AmbientBackdrop from '@/components/layout/AmbientBackdrop.vue'
import ThemeToggle from '@/components/layout/ThemeToggle.vue'
import Button from '@/components/ui/Button.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import Input from '@/components/ui/Input.vue'
import { useAuthStore } from '@/stores/auth'
import { useNsAccountStore } from '@/stores/nsAccount'
import { ApiRequestError } from '@/types/api'

const router = useRouter()
const auth = useAuthStore()
const ns = useNsAccountStore()

const username = ref('admin')
const password = ref('')
const confirm = ref('')
const submitting = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  if (username.value.trim().length < 3) {
    error.value = '管理员用户名至少 3 个字符'
    return
  }
  if (password.value.length < 8) {
    error.value = '密码长度至少 8 位'
    return
  }
  if (password.value !== confirm.value) {
    error.value = '两次输入的密码不一致'
    return
  }
  submitting.value = true
  try {
    await auth.setup(username.value.trim(), password.value)
    await ns.bootstrap()
    void router.replace('/')
  } catch (err) {
    error.value = err instanceof ApiRequestError ? err.message : '初始化失败'
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div class="min-h-dvh flex items-center justify-center p-4">
    <AmbientBackdrop />
    <div class="fixed right-4 top-4">
      <ThemeToggle />
    </div>

    <div class="glass-overlay w-full max-w-md rounded-2xl p-6 sm:p-7 space-y-5">
      <div class="space-y-2 text-center">
        <div class="flex justify-center">
          <GlassIconBadge :icon="Sparkles" tone="blue" size="lg" />
        </div>
        <h1 class="text-xl font-semibold tracking-tight">初始化 NSRelay 私有实例</h1>
        <p class="text-xs text-muted-foreground leading-relaxed">
          创建用于保护本站的管理员账号密码，防止公网陌生人访问你的 NodeSeek 会话凭证。
        </p>
      </div>

      <form class="space-y-3.5" @submit.prevent="submit">
        <div class="space-y-1.5">
          <label class="text-xs font-medium">管理员用户名</label>
          <Input v-model="username" autocomplete="username" placeholder="至少 3 位字符" />
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium">登录密码</label>
          <Input
            v-model="password"
            type="password"
            autocomplete="new-password"
            placeholder="至少 8 位强密码"
          />
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium">确认密码</label>
          <Input
            v-model="confirm"
            type="password"
            autocomplete="new-password"
            placeholder="再次输入密码"
          />
        </div>

        <p v-if="error" class="rounded-xl bg-destructive/12 px-3 py-2 text-xs text-destructive">
          {{ error }}
        </p>

        <Button type="submit" class="w-full h-11" :disabled="submitting">
          <ShieldPlus class="h-4 w-4" />
          {{ submitting ? '正在初始化...' : '创建管理员并进入' }}
        </Button>
      </form>
    </div>
  </div>
</template>
