<script setup lang="ts">
import { ref } from 'vue'
import { LockKeyhole } from 'lucide-vue-next'
import Button from '@/components/ui/Button.vue'
import GlassIconBadge from '@/components/ui/GlassIconBadge.vue'
import Input from '@/components/ui/Input.vue'
import { authApi } from '@/api/auth'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

const toast = useToastStore()
const currentPassword = ref('')
const newPassword = ref('')
const saving = ref(false)

async function submit() {
  if (!currentPassword.value || newPassword.value.length < 8) return
  saving.value = true
  try {
    await authApi.changePassword(currentPassword.value, newPassword.value)
    currentPassword.value = ''
    newPassword.value = ''
    toast.push('门禁登录密码已更新', { variant: 'success' })
  } catch (err) {
    const msg = err instanceof ApiRequestError ? err.message : '修改失败'
    toast.push('修改密码失败', { description: msg, variant: 'error' })
  } finally {
    saving.value = false
  }
}
</script>

<template>
  <section class="glass-card rounded-2xl p-4 sm:p-5 space-y-3.5">
    <div class="flex items-center gap-2.5">
      <GlassIconBadge :icon="LockKeyhole" tone="rose" size="sm" />
      <h2 class="text-sm font-semibold">NSRelay 门禁密码安全</h2>
    </div>
    <form class="space-y-3.5" autocomplete="off" @submit.prevent="submit">
      <div class="grid grid-cols-1 sm:grid-cols-2 gap-2.5">
        <Input v-model="currentPassword" type="password" autocomplete="current-password" placeholder="当前密码" class="h-9 text-xs" />
        <Input v-model="newPassword" type="password" autocomplete="new-password" placeholder="新密码（至少 8 位）" class="h-9 text-xs" />
      </div>
      <div class="flex justify-end">
        <Button
          type="submit"
          size="sm"
          variant="secondary"
          :disabled="saving || !currentPassword || newPassword.length < 8"
        >
          {{ saving ? '更新中...' : '更新门禁密码' }}
        </Button>
      </div>
    </form>
  </section>
</template>
