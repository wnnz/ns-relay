import { onActivated, onDeactivated, onMounted, onUnmounted, ref } from 'vue'
import { useNsAccountStore } from '@/stores/nsAccount'

type RefreshHandler = () => Promise<unknown> | unknown

const PULL_THRESHOLD = 62
const MAX_PULL = 92
const DESKTOP_BREAKPOINT = 1024

const pullDistance = ref(0)
const refreshing = ref(false)
const pulling = ref(false)

const handlerStack: RefreshHandler[] = []

export function usePullRefreshHandler(handler: RefreshHandler) {
  const bind = () => {
    const idx = handlerStack.indexOf(handler)
    if (idx !== -1) handlerStack.splice(idx, 1)
    handlerStack.push(handler)
  }
  const unbind = () => {
    const idx = handlerStack.indexOf(handler)
    if (idx !== -1) handlerStack.splice(idx, 1)
  }
  onMounted(bind)
  onActivated(bind)
  onDeactivated(unbind)
  onUnmounted(unbind)
}

function shouldIgnoreTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  if (target.closest('input, textarea, select, [contenteditable="true"], [role="dialog"]')) {
    return true
  }
  let el: HTMLElement | null = target
  while (el && el !== document.body) {
    const style = window.getComputedStyle(el)
    const canScrollY =
      (style.overflowY === 'auto' || style.overflowY === 'scroll') &&
      el.scrollHeight > el.clientHeight + 2 &&
      el.scrollTop > 0
    if (canScrollY) return true
    el = el.parentElement
  }
  return false
}

export function usePullToRefresh() {
  const ns = useNsAccountStore()
  let tracking = false
  let locked = false
  let startY = 0
  let startX = 0

  function isDisabled(): boolean {
    return (
      refreshing.value ||
      window.innerWidth >= DESKTOP_BREAKPOINT ||
      ns.newPostOpen ||
      ns.searchModalOpen ||
      ns.cookieModalOpen ||
      ns.commandPaletteOpen
    )
  }

  function onTouchStart(e: TouchEvent) {
    tracking = false
    locked = false
    if (isDisabled() || e.touches.length !== 1) return
    if (window.scrollY > 1 || shouldIgnoreTarget(e.target)) return
    startY = e.touches[0].clientY
    startX = e.touches[0].clientX
    tracking = true
  }

  function onTouchMove(e: TouchEvent) {
    if (!tracking || e.touches.length !== 1) return
    const dy = e.touches[0].clientY - startY
    const dx = Math.abs(e.touches[0].clientX - startX)

    if (!locked) {
      if (dy <= 8) return
      if (dx > dy * 0.85 || window.scrollY > 1) {
        tracking = false
        return
      }
      locked = true
      pulling.value = true
    }

    if (dy <= 0) {
      pullDistance.value = 0
      return
    }
    if (e.cancelable) e.preventDefault()
    pullDistance.value = Math.min(MAX_PULL, Math.round(dy * 0.45))
  }

  async function onTouchEnd() {
    if (!tracking) return
    tracking = false
    const triggered = locked && pullDistance.value >= PULL_THRESHOLD
    locked = false
    pulling.value = false

    if (!triggered) {
      pullDistance.value = 0
      return
    }

    refreshing.value = true
    pullDistance.value = 52
    const started = Date.now()
    try {
      const topHandler = handlerStack.length > 0 ? handlerStack[handlerStack.length - 1] : null
      const fn = topHandler ?? (() => ns.bootstrap())
      await Promise.race([
        Promise.resolve(fn()),
        new Promise((resolve) => setTimeout(resolve, 10000)),
      ])
    } finally {
      const elapsed = Date.now() - started
      if (elapsed < 420) {
        await new Promise((resolve) => setTimeout(resolve, 420 - elapsed))
      }
      refreshing.value = false
      pullDistance.value = 0
    }
  }

  onMounted(() => {
    window.addEventListener('touchstart', onTouchStart, { passive: true })
    window.addEventListener('touchmove', onTouchMove, { passive: false })
    window.addEventListener('touchend', onTouchEnd, { passive: true })
    window.addEventListener('touchcancel', onTouchEnd, { passive: true })
  })

  onUnmounted(() => {
    window.removeEventListener('touchstart', onTouchStart)
    window.removeEventListener('touchmove', onTouchMove)
    window.removeEventListener('touchend', onTouchEnd)
    window.removeEventListener('touchcancel', onTouchEnd)
  })

  return {
    pullDistance,
    pulling,
    refreshing,
    threshold: PULL_THRESHOLD,
  }
}
