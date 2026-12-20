<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { LogIn, Sparkles } from 'lucide-vue-next'
import AmbientBackdrop from '@/components/layout/AmbientBackdrop.vue'
import ThemeToggle from '@/components/layout/ThemeToggle.vue'
import Button from '@/components/ui/Button.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import Input from '@/components/ui/Input.vue'
import { useAuthStore } from '@/stores/auth'
import { useNsAccountStore } from '@/stores/nsAccount'
import { ApiRequestError } from '@/types/api'

const route = useRoute()
const router = useRouter()
const auth = useAuthStore()
const ns = useNsAccountStore()

const username = ref('')
const password = ref('')
const submitting = ref(false)
const error = ref('')

async function submit() {
  error.value = ''
  submitting.value = true
  try {
    await auth.login(username.value.trim(), password.value)
    await ns.bootstrap()
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    void router.replace(redirect)
  } catch (err) {
    error.value = err instanceof ApiRequestError ? err.message : '登录失败，请检查账号密码'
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

    <div class="glass-overlay w-full max-w-sm rounded-2xl p-6 sm:p-7 space-y-5">
      <div class="space-y-2 text-center">
        <div class="flex justify-center">
          <GlassIconBadge :icon="Sparkles" tone="blue" size="lg" />
        </div>
        <h1 class="text-xl font-semibold tracking-tight">登录 NSRelay</h1>
        <p class="text-xs text-muted-foreground">私有自托管 NodeSeek 轻盈中继</p>
      </div>

      <form class="space-y-3.5" @submit.prevent="submit">
        <div class="space-y-1.5">
          <label class="text-xs font-medium">管理员用户名</label>
          <Input v-model="username" autocomplete="username" placeholder="输入用户名" />
        </div>
        <div class="space-y-1.5">
          <label class="text-xs font-medium">登录密码</label>
          <Input
            v-model="password"
            type="password"
            autocomplete="current-password"
            placeholder="输入密码"
          />
        </div>

        <p v-if="error" class="rounded-xl bg-destructive/12 px-3 py-2 text-xs text-destructive">
          {{ error }}
        </p>

        <Button
          type="submit"
          class="w-full h-11"
          :disabled="submitting || !username.trim() || !password"
        >
          <LogIn class="h-4 w-4" />
          {{ submitting ? '验证中...' : '解锁进入' }}
        </Button>
      </form>
    </div>
  </div>
</template>
