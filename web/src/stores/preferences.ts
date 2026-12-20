import { ref, watch } from 'vue'
import { defineStore } from 'pinia'
import { DEFAULT_ACCENT_HEX, normalizeHex } from '@/lib/themeAccent'
import { normalizeSkin, type SkinId } from '@/lib/skins'

export type ThemeMode = 'system' | 'light' | 'dark'
export type GlassIntensity = 'subtle' | 'balanced' | 'vivid'
export type FeedSource = 'auto' | 'web' | 'rss'

const STORAGE_KEY = 'nsrelay_prefs_v1'

interface StoredPrefs {
  theme: ThemeMode
  skin: SkinId
  glass: GlassIntensity
  feedSource: FeedSource
  fontScale: 'sm' | 'md' | 'lg'
  accentColor: string
}

function loadPrefs(): StoredPrefs {
  try {
    const raw = localStorage.getItem(STORAGE_KEY)
    if (raw) {
      const parsed = JSON.parse(raw) as Partial<StoredPrefs>
      return {
        theme: parsed.theme ?? 'system',
        skin: normalizeSkin(parsed.skin),
        glass: parsed.glass ?? 'balanced',
        feedSource: parsed.feedSource ?? 'auto',
        fontScale: parsed.fontScale ?? 'md',
        accentColor: normalizeHex(parsed.accentColor ?? '') ?? DEFAULT_ACCENT_HEX,
      }
    }
  } catch {
    // ignore storage errors
  }
  return {
    theme: 'system',
    skin: 'default',
    glass: 'balanced',
    feedSource: 'auto',
    fontScale: 'md',
    accentColor: DEFAULT_ACCENT_HEX,
  }
}

export const usePreferencesStore = defineStore('preferences', () => {
  const initial = loadPrefs()
  const theme = ref<ThemeMode>(initial.theme)
  const skin = ref<SkinId>(initial.skin)
  const glass = ref<GlassIntensity>(initial.glass)
  const feedSource = ref<FeedSource>(initial.feedSource)
  const fontScale = ref<'sm' | 'md' | 'lg'>(initial.fontScale)
  const accentColor = ref<string>(initial.accentColor)

  function setAccentColor(hex: string) {
    const valid = normalizeHex(hex)
    if (valid) accentColor.value = valid
  }

  function resetAccentColor() {
    accentColor.value = DEFAULT_ACCENT_HEX
  }

  function setSkin(next: SkinId) {
    skin.value = normalizeSkin(next)
  }

  watch([theme, skin, glass, feedSource, fontScale, accentColor], () => {
    try {
      localStorage.setItem(
        STORAGE_KEY,
        JSON.stringify({
          theme: theme.value,
          skin: skin.value,
          glass: glass.value,
          feedSource: feedSource.value,
          fontScale: fontScale.value,
          accentColor: accentColor.value,
        }),
      )
    } catch {
      // ignore storage errors
    }
  })

  return {
    theme,
    skin,
    glass,
    feedSource,
    fontScale,
    accentColor,
    setAccentColor,
    resetAccentColor,
    setSkin,
  }
})
