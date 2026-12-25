import { computed, onMounted, onUnmounted, ref, type Ref } from 'vue'
import type { Router } from 'vue-router'
import { isDetailRouteName, isSwipeGestureActive, markProgrammaticBack } from '@/lib/navStack'
import { isWorkspaceSkin } from '@/lib/skins'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'

const EDGE_THRESHOLD_PX = 26
const SWIPE_SETTLE_MS = 205

export function useSwipeBack(opts: {
  router: Router
  hostEl: Ref<HTMLElement | null>
  onPrepareUnderlay: () => void
}) {
  const ns = useNsAccountStore()
  const prefs = usePreferencesStore()

  const swipeActive = ref(false)
  const settling = ref(false)
  const offsetX = ref(0)
  const viewportWidth = ref(390)
  const hostBox = ref({ left: 10, width: 370, docTop: 12 })

  const swipeProgress = computed(() =>
    Math.min(1, Math.max(0, offsetX.value / Math.max(1, viewportWidth.value))),
  )

  let tracking = false
  let dragging = false
  let completingRoute = false
  let startX = 0
  let startY = 0
  let lastX = 0
  let lastTime = 0
  let velocityX = 0
  let startTarget: HTMLElement | null = null
  let settleTimer: ReturnType<typeof setTimeout> | null = null

  function clearTimer() {
    if (settleTimer) {
      clearTimeout(settleTimer)
      settleTimer = null
    }
  }

  function resetSwipeImmediate() {
    clearTimer()
    tracking = false
    dragging = false
    completingRoute = false
    swipeActive.value = false
    isSwipeGestureActive.value = false
    settling.value = false
    offsetX.value = 0
  }

  function canStartEdgeSwipe(): boolean {
    const curName = opts.router.currentRoute.value.name
    if (!isDetailRouteName(curName) || isWorkspaceSkin(prefs.skin)) return false
    if (
      settling.value ||
      completingRoute ||
      ns.newPostOpen ||
      ns.cookieModalOpen ||
      ns.searchModalOpen ||
      ns.commandPaletteOpen
    ) {
      return false
    }
    return !document.querySelector('[role="dialog"]')
  }

  function measureHost() {
    viewportWidth.value = window.innerWidth || 390
    const el = opts.hostEl.value
    if (!el) return
    const r = el.getBoundingClientRect()
    hostBox.value = {
      left: Math.max(0, Math.round(r.left)),
      width: Math.max(240, Math.round(r.width)),
      docTop: Math.max(0, Math.round(r.top + window.scrollY)),
    }
  }

  function onTouchStart(e: TouchEvent) {
    if (e.touches.length !== 1 || !canStartEdgeSwipe()) return
    const touch = e.touches[0]
    if (touch.clientX > EDGE_THRESHOLD_PX) return

    // Suppress iOS Safari / standalone PWA native blank-snapshot edge-swipe gesture
    if (e.cancelable) e.preventDefault()

    measureHost()
    opts.onPrepareUnderlay()

    tracking = true
    dragging = false
    startX = touch.clientX
    startY = touch.clientY
    lastX = startX
    lastTime = performance.now()
    velocityX = 0
    startTarget = e.target instanceof HTMLElement ? e.target : null
  }

  function onTouchMove(e: TouchEvent) {
    if (!tracking || e.touches.length !== 1) return
    const touch = e.touches[0]
    const dx = touch.clientX - startX
    const dy = Math.abs(touch.clientY - startY)

    if (!dragging) {
      if (Math.abs(dx) < 5 && dy < 5) return
      if (dy > Math.abs(dx) * 1.15 || dx < -4) {
        tracking = false
        return
      }
      dragging = true
      swipeActive.value = true
      isSwipeGestureActive.value = true
    }

    if (e.cancelable) e.preventDefault()

    const now = performance.now()
    const dt = Math.max(1, now - lastTime)
    const instVel = (touch.clientX - lastX) / dt
    velocityX = velocityX * 0.4 + instVel * 0.6
    lastX = touch.clientX
    lastTime = now

    offsetX.value = Math.max(0, Math.min(viewportWidth.value, Math.round(dx)))
  }

  function finishTouch(cancelled: boolean) {
    if (!tracking) return
    tracking = false

    if (!dragging) {
      if (!cancelled && startTarget) {
        const btn = startTarget.closest('button, a, [role="button"]') as HTMLElement | null
        btn?.click()
      }
      startTarget = null
      return
    }

    dragging = false
    startTarget = null
    const vw = viewportWidth.value
    const shouldPop =
      !cancelled &&
      ((offsetX.value > vw * 0.32 && velocityX > -0.15) ||
        (offsetX.value > 36 && velocityX >= 0.42))

    settling.value = true
    if (shouldPop) {
      completingRoute = true
      offsetX.value = vw
      clearTimer()
      settleTimer = setTimeout(() => {
        markProgrammaticBack()
        if (window.history.state?.back) {
          opts.router.back()
        } else {
          void opts.router.replace('/')
        }
        settleTimer = setTimeout(resetSwipeImmediate, 320)
      }, SWIPE_SETTLE_MS)
    } else {
      offsetX.value = 0
      clearTimer()
      settleTimer = setTimeout(resetSwipeImmediate, SWIPE_SETTLE_MS)
    }
  }

  const onTouchEnd = () => finishTouch(false)
  const onTouchCancel = () => finishTouch(true)

  onMounted(() => {
    window.addEventListener('touchstart', onTouchStart, { passive: false })
    window.addEventListener('touchmove', onTouchMove, { passive: false })
    window.addEventListener('touchend', onTouchEnd, { passive: true })
    window.addEventListener('touchcancel', onTouchCancel, { passive: true })
  })

  onUnmounted(() => {
    clearTimer()
    window.removeEventListener('touchstart', onTouchStart)
    window.removeEventListener('touchmove', onTouchMove)
    window.removeEventListener('touchend', onTouchEnd)
    window.removeEventListener('touchcancel', onTouchCancel)
  })

  return {
    swipeActive,
    settling,
    offsetX,
    swipeProgress,
    hostBox,
    measureHost,
    resetSwipeImmediate,
  }
}
