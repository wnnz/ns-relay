import { onMounted, ref } from 'vue'
import { extrasApi } from '@/api/extras'
import { useToastStore } from '@/stores/toast'
import { ApiRequestError } from '@/types/api'

function urlBase64ToUint8Array(base64String: string): Uint8Array {
  const padding = '='.repeat((4 - (base64String.length % 4)) % 4)
  const base64 = (base64String + padding).replace(/-/g, '+').replace(/_/g, '/')
  const raw = atob(base64)
  const out = new Uint8Array(raw.length)
  for (let i = 0; i < raw.length; i++) out[i] = raw.charCodeAt(i)
  return out
}

export function useWebPush() {
  const toast = useToastStore()
  const supported = ref(false)
  const subscribed = ref(false)
  const subscribedCount = ref(0)
  const busy = ref(false)
  const permission = ref<NotificationPermission>('default')

  async function ensureRegistration(): Promise<ServiceWorkerRegistration> {
    const existing = await navigator.serviceWorker.getRegistration('/sw.js')
    if (existing) {
      await existing.update().catch(() => undefined)
      return existing
    }
    await navigator.serviceWorker.register('/sw.js')
    return navigator.serviceWorker.ready
  }

  async function refresh() {
    supported.value =
      'serviceWorker' in navigator && 'PushManager' in window && 'Notification' in window
    if (!supported.value) return
    permission.value = Notification.permission
    try {
      const [st, reg] = await Promise.all([extrasApi.webPushStatus(), ensureRegistration()])
      subscribedCount.value = st.subscribedCount
      const current = await reg.pushManager.getSubscription()
      subscribed.value = Boolean(current)
    } catch {
      // ignore initial probe error
    }
  }

  async function enable() {
    if (!supported.value) return
    busy.value = true
    try {
      const perm = await Notification.requestPermission()
      permission.value = perm
      if (perm !== 'granted') {
        toast.push('浏览器通知权限被拒绝', {
          description: '请在浏览器地址栏站点权限中允许通知后重试',
          variant: 'error',
        })
        return
      }
      const st = await extrasApi.webPushStatus()
      const reg = await ensureRegistration()
      let sub = await reg.pushManager.getSubscription()
      if (!sub) {
        const keyBytes = urlBase64ToUint8Array(st.publicKey)
        sub = await reg.pushManager.subscribe({
          userVisibleOnly: true,
          applicationServerKey: keyBytes.buffer as ArrayBuffer,
        })
      }
      const json = sub.toJSON()
      if (!json.endpoint || !json.keys?.p256dh || !json.keys?.auth) {
        throw new Error('浏览器未返回完整推送密钥')
      }
      const updated = await extrasApi.webPushSubscribe({
        endpoint: json.endpoint,
        keys: { p256dh: json.keys.p256dh, auth: json.keys.auth },
      })
      subscribed.value = true
      subscribedCount.value = updated.subscribedCount
      toast.push('本机浏览器原生推送已开启', {
        description: `当前共订阅 ${updated.subscribedCount} 台设备，可点「测试推送」验证`,
        variant: 'success',
      })
    } catch (err) {
      const msg = err instanceof ApiRequestError || err instanceof Error ? err.message : '开启失败'
      toast.push('开启浏览器推送失败', { description: msg, variant: 'error' })
    } finally {
      busy.value = false
    }
  }

  async function disable() {
    if (!supported.value) return
    busy.value = true
    try {
      const reg = await ensureRegistration()
      const sub = await reg.pushManager.getSubscription()
      if (sub) {
        const ep = sub.endpoint
        await sub.unsubscribe().catch(() => undefined)
        const updated = await extrasApi.webPushUnsubscribe(ep)
        subscribedCount.value = updated.subscribedCount
      }
      subscribed.value = false
      toast.push('已关闭本机浏览器推送')
    } finally {
      busy.value = false
    }
  }

  onMounted(() => void refresh())

  return { supported, subscribed, subscribedCount, permission, busy, refresh, enable, disable }
}
