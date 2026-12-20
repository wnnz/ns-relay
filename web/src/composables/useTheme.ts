import { onMounted, onUnmounted, watchEffect } from 'vue'
import { usePreferencesStore } from '@/stores/preferences'
import { applyAccentCssVars } from '@/lib/themeAccent'

export function useTheme() {
  const prefs = usePreferencesStore()
  let media: MediaQueryList | null = null

  function apply() {
    const root = document.documentElement
    const systemDark = window.matchMedia('(prefers-color-scheme: dark)').matches
    const isDark = prefs.theme === 'dark' || (prefs.theme === 'system' && systemDark)
    root.classList.toggle('dark', isDark)
    root.dataset.glass = prefs.glass
    applyAccentCssVars(root, prefs.accentColor, isDark)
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

  return { prefs, cycleTheme }
}
