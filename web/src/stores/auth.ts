import { ref } from 'vue'
import { defineStore } from 'pinia'
import { authApi } from '@/api/auth'
import { clearAllViewCaches } from '@/lib/viewCache'
import type { GateAuthStatus } from '@/types/account'

export const useAuthStore = defineStore('auth', () => {
  const loaded = ref(false)
  const needsSetup = ref(false)
  const authenticated = ref(false)
  const username = ref('')

  function applyStatus(st: GateAuthStatus) {
    needsSetup.value = st.needsSetup
    authenticated.value = st.authenticated
    username.value = st.username ?? ''
    loaded.value = true
  }

  async function refresh() {
    const st = await authApi.status()
    applyStatus(st)
    return st
  }

  async function setup(user: string, password: string) {
    const st = await authApi.setup(user, password)
    applyStatus(st)
    return st
  }

  async function login(user: string, password: string) {
    const st = await authApi.login(user, password)
    applyStatus(st)
    return st
  }

  async function logout() {
    await authApi.logout()
    clearAllViewCaches()
    authenticated.value = false
    username.value = ''
  }

  function clearSession() {
    clearAllViewCaches()
    authenticated.value = false
    username.value = ''
  }

  return {
    loaded,
    needsSetup,
    authenticated,
    username,
    refresh,
    setup,
    login,
    logout,
    clearSession,
  }
})
