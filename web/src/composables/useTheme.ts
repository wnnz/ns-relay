import { computed, onMounted, onUnmounted, watchEffect } from 'vue'
import { usePreferencesStore } from '@/stores/preferences'
import { applyAccentCssVars, clearAccentCssVars } from '@/lib/themeAccent'
import { getSkinMeta } from '@/lib/skins'

function updateFavicon(href: string) {
  const link = document.querySelector<HTMLLinkElement>('link[rel="icon"]')
  if (link && link.getAttribute('href') !== href) {
    link.setAttribute('href', href)
  }
}

function updateThemeColorMeta(color: string) {
  if (!color) return
  const metas = document.querySelectorAll<HTMLMetaElement>('meta[name="theme-color"]')
  metas.forEach((m) => {
    m.removeAttribute('media')
    if (m.getAttribute('content') !== color) {
      m.setAttribute('content', color)
    }
  })
}

function updateDocumentTitleSuffix(suffix: string) {
  const parts = document.title.split(' · ')
  if (parts.length >= 2) {
    parts[parts.length - 1] = suffix
    document.title = parts.join(' · ')
  } else if (document.title) {
    document.title = suffix
  }
}

export function useTheme() {
  const prefs = usePreferencesStore()
  const skinMeta = computed(() => getSkinMeta(prefs.skin))
  let media: MediaQueryList | null = null

  function apply() {
    const root = document.documentElement
    const systemDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    const isDark = prefs.theme === 'dark' || (prefs.theme === 'system' && systemDark)
    root.classList.toggle('dark', isDark)
    root.dataset.glass = prefs.glass
    root.dataset.skin = prefs.skin
    if (prefs.skin === 'default') {
      applyAccentCssVars(root, prefs.accentColor, isDark)
    } else {
      clearAccentCssVars(root)
    }
    const meta = getSkinMeta(prefs.skin)
    updateFavicon(meta.faviconHref)
    updateDocumentTitleSuffix(meta.tabSuffix)
    const canvasColor = getComputedStyle(root).getPropertyValue('--canvas').trim()
    updateThemeColorMeta(canvasColor)
  }

  watchEffect(() => {
    apply()
  })

  const onMediaChange = () => {
    if (prefs.theme === 'system') apply()
  }

  onMounted(() => {
    media = window.matchMedia('(prefers-color-scheme: dark)')
    media.addEventListener('change', onMediaChange)
    apply()
  })

  onUnmounted(() => {
    media?.removeEventListener('change', onMediaChange)
  })

  function cycleTheme() {
    const order = ['system', 'light', 'dark'] as const
    const idx = order.indexOf(prefs.theme)
    prefs.theme = order[(idx + 1) % order.length]
  }

  return { prefs, skinMeta, cycleTheme }
}
