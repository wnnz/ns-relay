import { onMounted, onUnmounted } from 'vue'
import { useNsAccountStore } from '@/stores/nsAccount'

export function useUnreadPolling() {
  const ns = useNsAccountStore()
  let timer: number | null = null

  function tick() {
    if (document.visibilityState === 'visible' && ns.account.bound) {
      void ns.pollUnread()
    }
  }

  onMounted(() => {
    timer = window.setInterval(tick, 120_000)
    document.addEventListener('visibilitychange', tick)
  })

  onUnmounted(() => {
    if (timer !== null) window.clearInterval(timer)
    document.removeEventListener('visibilitychange', tick)
  })
}
