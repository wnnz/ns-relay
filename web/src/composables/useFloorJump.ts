import { nextTick, onUnmounted, ref, watch, type ComputedRef, type Ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import type { PostDetail } from '@/types/feed'

interface UseFloorJumpOptions {
  detail: Ref<PostDetail | null>
  loading: Ref<boolean>
  bodyLoading: Ref<boolean>
  postId: ComputedRef<number>
  currentPage: ComputedRef<number>
  opOnly: Ref<boolean>
  load: (postId: number, page: number, opts?: { force?: boolean }) => Promise<void>
}

const FLOOR_HASH_RE = /^#floor-(\d+)$/

function parseFloorHash(hash: string): number | null {
  const m = FLOOR_HASH_RE.exec(hash.trim())
  if (!m) return null
  const n = Number(m[1])
  return Number.isInteger(n) && n > 0 ? n : null
}

function scrollTargetIntoView(el: HTMLElement, behavior: ScrollBehavior) {
  const agPane = document.getElementById('ag-scroll-pane')
  if (agPane && agPane.contains(el)) {
    const oy = window.getComputedStyle(agPane).overflowY
    if ((oy === 'auto' || oy === 'scroll') && agPane.scrollHeight > agPane.clientHeight + 4) {
      const paneRect = agPane.getBoundingClientRect()
      const elRect = el.getBoundingClientRect()
      const targetTop = agPane.scrollTop + (elRect.top - paneRect.top) - Math.max(24, (paneRect.height - elRect.height) / 3)
      agPane.scrollTo({ top: Math.max(0, targetTop), behavior })
      return
    }
  }
  el.scrollIntoView({ behavior, block: 'center' })
}

export function useFloorJump(opts: UseFloorJumpOptions) {
  const route = useRoute()
  const router = useRouter()
  const highlightedFloor = ref<number | null>(null)

  let highlightTimer: number | null = null
  let settleTimer: number | null = null
  let stopImageListeners: (() => void) | null = null
  let forcedKey = ''
  let pageHopCount = 0
  let lastJumpKey = ''

  function cleanupObservers() {
    if (settleTimer !== null) {
      window.clearTimeout(settleTimer)
      settleTimer = null
    }
    if (stopImageListeners) {
      stopImageListeners()
      stopImageListeners = null
    }
  }

  function clearHighlight() {
    if (highlightTimer !== null) {
      window.clearTimeout(highlightTimer)
      highlightTimer = null
    }
    highlightedFloor.value = null
  }

  function anchorWithImageGuard(floor: number) {
    cleanupObservers()
    const id = `floor-${floor}`
    const el = document.getElementById(id)
    if (!el) return

    scrollTargetIntoView(el, 'smooth')
    clearHighlight()
    highlightedFloor.value = floor
    highlightTimer = window.setTimeout(() => {
      highlightedFloor.value = null
      highlightTimer = null
    }, 3200)

    let userInteracted = false
    const cancel = () => {
      userInteracted = true
      cleanupObservers()
    }
    const reanchor = () => {
      if (userInteracted) return
      const cur = document.getElementById(id)
      if (cur) scrollTargetIntoView(cur, 'auto')
    }

    const mainEl = document.querySelector('main')
    let ro: ResizeObserver | null = null
    if (mainEl && typeof ResizeObserver !== 'undefined') {
      let lastHeight = mainEl.scrollHeight
      ro = new ResizeObserver(() => {
        const nextHeight = mainEl.scrollHeight
        if (Math.abs(nextHeight - lastHeight) > 8) {
          lastHeight = nextHeight
          reanchor()
        }
      })
      ro.observe(mainEl)
    }
    window.addEventListener('wheel', cancel, { passive: true, once: true })
    window.addEventListener('touchstart', cancel, { passive: true, once: true })
    window.addEventListener('pointerdown', cancel, { passive: true, once: true })

    stopImageListeners = () => {
      ro?.disconnect()
      window.removeEventListener('wheel', cancel)
      window.removeEventListener('touchstart', cancel)
      window.removeEventListener('pointerdown', cancel)
    }
    settleTimer = window.setTimeout(cleanupObservers, 2800)
  }

  async function tryJump() {
    const floor = parseFloorHash(route.hash)
    const detail = opts.detail.value
    if (!floor || !detail || opts.loading.value || opts.bodyLoading.value || detail.id !== opts.postId.value) return

    const match = detail.comments.find((c) => c.floor === floor)
    if (!match) {
      // Newly posted reply may not exist in a cached post snapshot; force one fresh fetch.
      const fKey = `${detail.id}:${opts.currentPage.value}:${floor}`
      if (forcedKey !== fKey) {
        forcedKey = fKey
        await opts.load(opts.postId.value, opts.currentPage.value, { force: true })
        return
      }
      // If deleted comments shifted floors across pages, adjust page up/down (bounded to 2 hops).
      if (detail.comments.length > 0 && pageHopCount < 2) {
        const firstFloor = detail.comments[0].floor
        const lastFloor = detail.comments[detail.comments.length - 1].floor
        if (floor < firstFloor && opts.currentPage.value > 1) {
          pageHopCount++
          const nextPage = opts.currentPage.value - 1
          void router.replace({ path: `/post/${detail.id}`, query: nextPage > 1 ? { page: String(nextPage) } : {}, hash: route.hash })
          return
        }
        if (floor > lastFloor && opts.currentPage.value < detail.totalPages) {
          pageHopCount++
          const nextPage = opts.currentPage.value + 1
          void router.replace({ path: `/post/${detail.id}`, query: { page: String(nextPage) }, hash: route.hash })
          return
        }
      }
      return
    }

    if (opts.opOnly.value && !match.isOp) {
      opts.opOnly.value = false
    }

    const jumpKey = `${detail.id}:${opts.currentPage.value}:${floor}`
    if (lastJumpKey === jumpKey) return
    lastJumpKey = jumpKey

    await nextTick()
    requestAnimationFrame(() => {
      requestAnimationFrame(() => anchorWithImageGuard(floor))
    })
  }

  watch(
    () => [opts.postId.value, route.hash] as const,
    () => {
      lastJumpKey = ''
      pageHopCount = 0
    },
  )

  watch(
    () => [opts.detail.value, opts.loading.value, opts.bodyLoading.value, route.hash] as const,
    () => void tryJump(),
    { immediate: true, flush: 'post' },
  )

  onUnmounted(() => {
    cleanupObservers()
    clearHighlight()
  })

  return { highlightedFloor }
}
