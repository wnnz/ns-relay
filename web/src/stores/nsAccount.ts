import { ref } from 'vue'
import { defineStore } from 'pinia'
import { accountApi } from '@/api/account'
import { imagesApi } from '@/api/images'
import { feedApi } from '@/api/feed'
import { extrasApi } from '@/api/extras'
import { clearAllViewCaches } from '@/lib/viewCache'
import type { AccountInfo, AutoCheckinState, CheckinResult, NodeImageStatus } from '@/types/account'
import type { Category } from '@/types/feed'
import type { MuteRule } from '@/types/extras'

export const useNsAccountStore = defineStore('nsAccount', () => {
  const account = ref<AccountInfo>({ bound: false, verified: false, hasSession: false })
  const nodeImage = ref<NodeImageStatus>({ configured: false })
  const autoCheckin = ref<AutoCheckinState>({
    config: { enabled: false, random: true, hour: 8, minute: 15 },
    timezone: 'Asia/Shanghai (UTC+8)',
    logs: [],
  })
  const categories = ref<Category[]>([])
  const muteRules = ref<MuteRule[]>([])
  const lastCheckin = ref<CheckinResult | null>(null)
  const unreadCount = ref(0)
  const newPostOpen = ref(false)
  const cookieModalOpen = ref(false)
  const commandPaletteOpen = ref(false)
  const searchModalOpen = ref(false)
  const searchCategory = ref('all')
  const searchQuery = ref('')

  function openSearch(opts?: { category?: string; query?: string }) {
    if (opts?.category !== undefined) searchCategory.value = opts.category || 'all'
    if (opts?.query !== undefined) searchQuery.value = opts.query
    searchModalOpen.value = true
  }

  let bootstrapPromise: Promise<void> | null = null

  async function bootstrap() {
    if (bootstrapPromise) return bootstrapPromise
    bootstrapPromise = (async () => {
      const [cats, acc, img, auto, mutes] = await Promise.allSettled([
        feedApi.categories(),
        accountApi.status(),
        imagesApi.status(),
        accountApi.autoCheckinState(),
        extrasApi.listMuteRules(),
      ])
      if (cats.status === 'fulfilled') categories.value = cats.value
      if (acc.status === 'fulfilled') account.value = acc.value
      if (img.status === 'fulfilled') nodeImage.value = img.value
      if (auto.status === 'fulfilled') autoCheckin.value = auto.value
      if (mutes.status === 'fulfilled') muteRules.value = mutes.value
      if (account.value.bound) void pollUnread()
    })().finally(() => {
      bootstrapPromise = null
    })
    return bootstrapPromise
  }

  async function refreshAccount() {
    account.value = await accountApi.status()
    return account.value
  }

  async function runHealthCheck() {
    account.value = await accountApi.healthCheck()
    return account.value
  }

  async function refreshNodeImage() {
    nodeImage.value = await imagesApi.status()
    return nodeImage.value
  }

  async function refreshAutoCheckin() {
    autoCheckin.value = await accountApi.autoCheckinState()
    return autoCheckin.value
  }

  async function saveAutoCheckin(payload: { enabled: boolean; random: boolean; hour: number; minute: number }) {
    autoCheckin.value = await accountApi.updateAutoCheckin(payload)
    return autoCheckin.value
  }

  async function refreshMuteRules() {
    muteRules.value = await extrasApi.listMuteRules()
    return muteRules.value
  }

  async function pollUnread() {
    if (!account.value.bound) {
      unreadCount.value = 0
      return 0
    }
    try {
      const res = await accountApi.unreadCount()
      unreadCount.value = res.unreadTotal
      return res.unreadTotal
    } catch {
      return unreadCount.value
    }
  }

  async function importCookie(raw: string, userAgent = '') {
    account.value = await accountApi.importCookie(raw, userAgent)
    clearAllViewCaches()
    if (account.value.bound) void pollUnread()
    return account.value
  }

  async function unbindCookie() {
    await accountApi.unbind()
    clearAllViewCaches()
    account.value = { bound: false, verified: false, hasSession: false }
    unreadCount.value = 0
  }

  async function checkin(random = true) {
    const res = await accountApi.checkin(random)
    lastCheckin.value = res
    void refreshAutoCheckin()
    void refreshAccount()
    return res
  }

  return {
    account,
    nodeImage,
    autoCheckin,
    categories,
    muteRules,
    lastCheckin,
    unreadCount,
    newPostOpen,
    cookieModalOpen,
    commandPaletteOpen,
    searchModalOpen,
    searchCategory,
    searchQuery,
    openSearch,
    bootstrap,
    refreshAccount,
    runHealthCheck,
    refreshNodeImage,
    refreshAutoCheckin,
    saveAutoCheckin,
    refreshMuteRules,
    pollUnread,
    importCookie,
    unbindCookie,
    checkin,
  }
})
