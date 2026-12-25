import { ref } from 'vue'
import type { RouteLocationNormalized } from 'vue-router'

export interface DetailSnapshot {
  fullPath: string
  scrollY: number
  html: string
}

const BASE_ROUTES = new Set(['feed', 'search', 'notifications', 'library', 'settings'])
const DETAIL_ROUTES = new Set(['post', 'user', 'member'])

export function isBaseRouteName(name: unknown): boolean {
  return BASE_ROUTES.has(String(name ?? ''))
}

export function isDetailRouteName(name: unknown): boolean {
  return DETAIL_ROUTES.has(String(name ?? ''))
}

export const savedBaseRoute = ref({ fullPath: '/', name: 'feed', scrollY: 0 })
export const detailSnapshots = ref<DetailSnapshot[]>([])
export const isSwipeGestureActive = ref(false)

let detailCaptureGetter: (() => HTMLElement | null) | null = null
let popPending = false
let pendingRouterScrollY: number | null = null
let pendingPostPatchScrollY: number | null = null

if (typeof window !== 'undefined') {
  window.addEventListener('popstate', () => {
    popPending = true
  })
}

export function registerDetailSnapshotSource(getter: (() => HTMLElement | null) | null) {
  detailCaptureGetter = getter
}

export function markProgrammaticBack() {
  popPending = true
}

export function clearPopPending() {
  popPending = false
}

export function consumeRouterInstantScroll(): number | null {
  const val = pendingRouterScrollY
  pendingRouterScrollY = null
  return val
}

export function consumePostPatchScroll(): number | null {
  const val = pendingPostPatchScrollY
  pendingPostPatchScrollY = null
  return val
}

export function recordRouteStackTransition(
  to: RouteLocationNormalized,
  from: RouteLocationNormalized,
) {
  if (typeof window === 'undefined' || !from.matched.length) return
  const currentY = window.scrollY
  const fromBase = isBaseRouteName(from.name)
  const toBase = isBaseRouteName(to.name)
  const fromDetail = isDetailRouteName(from.name)
  const toDetail = isDetailRouteName(to.name)

  if (fromBase && toDetail) {
    savedBaseRoute.value = { fullPath: from.fullPath, name: String(from.name), scrollY: currentY }
    detailSnapshots.value = []
    return
  }

  if (toBase) {
    if (fromDetail && to.fullPath === savedBaseRoute.value.fullPath) {
      pendingRouterScrollY = savedBaseRoute.value.scrollY
      pendingPostPatchScrollY = savedBaseRoute.value.scrollY
    } else if (to.fullPath !== from.fullPath) {
      savedBaseRoute.value = { fullPath: to.fullPath, name: String(to.name), scrollY: 0 }
    }
    detailSnapshots.value = []
    return
  }

  if (fromDetail && toDetail) {
    if (popPending) {
      const snaps = detailSnapshots.value
      const last = snaps[snaps.length - 1]
      if (last && last.fullPath === to.fullPath) {
        pendingRouterScrollY = last.scrollY
        pendingPostPatchScrollY = last.scrollY
        detailSnapshots.value = snaps.slice(0, -1)
      }
      return
    }
    if (from.fullPath !== to.fullPath) {
      const el = detailCaptureGetter?.()
      if (el) {
        const cleanHtml = el.innerHTML.replace(/\sid="[^"]*"/g, '')
        detailSnapshots.value = [
          ...detailSnapshots.value.slice(-2),
          { fullPath: from.fullPath, scrollY: currentY, html: cleanHtml },
        ]
      }
    }
  }
}
