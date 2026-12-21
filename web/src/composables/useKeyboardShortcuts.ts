import { onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useNsAccountStore } from '@/stores/nsAccount'

function isEditableTarget(target: EventTarget | null): boolean {
  if (!(target instanceof HTMLElement)) return false
  const tag = target.tagName
  return tag === 'INPUT' || tag === 'TEXTAREA' || tag === 'SELECT' || target.isContentEditable
}

function hasActiveOverlay(ns: ReturnType<typeof useNsAccountStore>): boolean {
  if (ns.commandPaletteOpen || ns.searchModalOpen || ns.newPostOpen || ns.cookieModalOpen) {
    return true
  }
  return Boolean(
    document.querySelector(
      '[role="dialog"], [role="alertdialog"], [role="listbox"], [data-reka-popper-content-wrapper], [data-ns-lightbox="true"]',
    ),
  )
}

export function useKeyboardShortcuts() {
  const router = useRouter()
  const route = useRoute()
  const ns = useNsAccountStore()

  function onKeyDown(e: KeyboardEvent) {
    if ((e.metaKey || e.ctrlKey) && e.key.toLowerCase() === 'k') {
      e.preventDefault()
      ns.commandPaletteOpen = !ns.commandPaletteOpen
      return
    }

    if (e.key === 'Escape' && !e.metaKey && !e.ctrlKey && !e.altKey) {
      if (e.defaultPrevented || hasActiveOverlay(ns)) return
      if (isEditableTarget(e.target)) {
        ;(e.target as HTMLElement).blur()
        return
      }
      if (route.name === 'post') {
        e.preventDefault()
        if (window.history.state?.back) {
          router.back()
        } else {
          void router.push('/')
        }
      }
      return
    }

    if (e.metaKey || e.ctrlKey || e.altKey || isEditableTarget(e.target)) return

    if (e.key === '/') {
      e.preventDefault()
      if (route.name === 'search') {
        const input = document.getElementById('ns-page-search-input') as HTMLInputElement | null
        input?.focus()
        input?.select()
        return
      }
      const cat = route.name === 'feed' ? String(route.query.category || 'all') : 'all'
      void router.push({
        path: '/search',
        query: cat !== 'all' ? { category: cat } : undefined,
      })
    } else if (e.key.toLowerCase() === 'n') {
      e.preventDefault()
      ns.newPostOpen = true
    } else if (e.key === '[' || e.key === ']') {
      const page = Math.max(1, Number(route.query.page || 1))
      const next = e.key === '[' ? Math.max(1, page - 1) : page + 1
      if (next !== page && (route.name === 'feed' || route.name === 'post' || route.name === 'search')) {
        void router.push({
          path: route.path,
          query: { ...route.query, page: next > 1 ? String(next) : undefined },
        })
        const pane = document.getElementById('ag-scroll-pane')
        if (pane) {
          pane.scrollTo({ top: 0, behavior: 'smooth' })
        } else {
          window.scrollTo({ top: 0, behavior: 'smooth' })
        }
      }
    }
  }

  onMounted(() => window.addEventListener('keydown', onKeyDown))
  onUnmounted(() => window.removeEventListener('keydown', onKeyDown))
}
