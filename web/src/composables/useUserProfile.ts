import { computed, ref, type ComputedRef } from 'vue'
import { useRouter } from 'vue-router'
import { accountApi } from '@/api/account'
import { extrasApi } from '@/api/extras'
import { userProfileCache } from '@/lib/viewCache'
import { useNsAccountStore } from '@/stores/nsAccount'
import { useToastStore } from '@/stores/toast'
import type { UserProfile } from '@/types/account'
import { ApiRequestError } from '@/types/api'

export function useUserProfile(uid: ComputedRef<number>, memberQuery: ComputedRef<string>) {
  const router = useRouter()
  const ns = useNsAccountStore()
  const toast = useToastStore()

  const loading = ref(false)
  const muting = ref(false)
  const error = ref('')
  const profile = ref<UserProfile | null>(null)
  let requestSeq = 0

  const resolvedUid = computed(() => profile.value?.uid || uid.value)
  const canMessage = computed(
    () => ns.account.bound && resolvedUid.value > 0 && ns.account.uid !== resolvedUid.value,
  )
  const canMute = computed(
    () =>
      Boolean(profile.value?.username) &&
      resolvedUid.value !== ns.account.uid &&
      (!ns.account.username || ns.account.username !== profile.value?.username),
  )
  const existingMuteRule = computed(() => {
    const name = profile.value?.username?.toLowerCase()
    if (!name) return undefined
    return ns.muteRules.find((r) => r.kind === 'author' && r.pattern.toLowerCase() === name)
  })
  const formattedJoinedAt = computed(() => {
    const raw = profile.value?.joinedAt
    if (!raw) return ''
    const d = new Date(raw)
    if (Number.isNaN(d.getTime())) return raw
    const pad = (n: number) => String(n).padStart(2, '0')
    return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}`
  })

  async function load(force = false) {
    const seq = ++requestSeq
    if (!uid.value && memberQuery.value) {
      loading.value = true
      error.value = ''
      try {
        const res = await accountApi.resolveUserByName(memberQuery.value)
        if (seq !== requestSeq) return
        await router.replace(`/user/${res.uid}`)
        return
      } catch (err) {
        if (seq !== requestSeq) return
        error.value = err instanceof ApiRequestError ? err.message : `未能解析 @${memberQuery.value}`
        loading.value = false
        return
      }
    }
    if (!uid.value) return
    const cacheKey = String(uid.value)
    const cached = userProfileCache.get(cacheKey)
    if (cached && !force) {
      profile.value = cached.data
      error.value = ''
      loading.value = false
      if (cached.fresh) return
    } else {
      loading.value = !cached
    }
    error.value = ''
    try {
      const fresh = await accountApi.userProfile(uid.value)
      userProfileCache.set(cacheKey, fresh)
      if (seq !== requestSeq) return
      profile.value = fresh
    } catch (err) {
      if (seq !== requestSeq) return
      if (!cached) {
        error.value = err instanceof ApiRequestError ? err.message : '无法加载用户主页'
      }
    } finally {
      if (seq === requestSeq) loading.value = false
    }
  }

  async function toggleMuteAuthor() {
    if (!profile.value?.username || muting.value) return
    muting.value = true
    try {
      if (existingMuteRule.value) {
        const id = existingMuteRule.value.id
        await extrasApi.deleteMuteRule(id)
        ns.muteRules = ns.muteRules.filter((r) => r.id !== id)
        toast.push(`已取消屏蔽 @${profile.value.username}`, { variant: 'success' })
      } else {
        const created = await extrasApi.createMuteRule('author', profile.value.username)
        ns.muteRules = [created, ...ns.muteRules]
        toast.push(`已屏蔽作者 @${profile.value.username}`, {
          description: '广场与搜索列表将自动隐藏该作者发布的帖子',
          variant: 'success',
        })
      }
    } catch (err) {
      const msg = err instanceof ApiRequestError ? err.message : '操作失败'
      toast.push('更新作者屏蔽失败', { description: msg, variant: 'error' })
    } finally {
      muting.value = false
    }
  }

  return {
    loading,
    muting,
    error,
    profile,
    resolvedUid,
    canMessage,
    canMute,
    existingMuteRule,
    formattedJoinedAt,
    load,
    toggleMuteAuthor,
  }
}
