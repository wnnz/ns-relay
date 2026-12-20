export interface AccentPreset {
  id: string
  name: string
  hex: string
}

export const DEFAULT_ACCENT_HEX = '#1d5fa7'

export const ACCENT_PRESETS: AccentPreset[] = [
  { id: 'ocean', name: '深海蓝', hex: '#1d5fa7' },
  { id: 'indigo', name: '静谧靛', hex: '#4f46b5' },
  { id: 'emerald', name: '松石绿', hex: '#0f766e' },
  { id: 'amber', name: '暖琥珀', hex: '#b45309' },
  { id: 'rose', name: '绯樱红', hex: '#be185d' },
  { id: 'slate', name: '极简灰', hex: '#334155' },
]

export function normalizeHex(input: string): string | null {
  const raw = input.trim().replace(/^#/, '')
  if (/^[0-9a-fA-F]{3}$/.test(raw)) {
    return `#${raw[0]}${raw[0]}${raw[1]}${raw[1]}${raw[2]}${raw[2]}`.toLowerCase()
  }
  if (/^[0-9a-fA-F]{6}$/.test(raw)) {
    return `#${raw}`.toLowerCase()
  }
  return null
}

function hexToRgb(hex: string): [number, number, number] {
  const n = parseInt(hex.slice(1), 16)
  return [(n >> 16) & 255, (n >> 8) & 255, n & 255]
}

function rgbToHsl(r: number, g: number, b: number): [number, number, number] {
  const rn = r / 255
  const gn = g / 255
  const bn = b / 255
  const max = Math.max(rn, gn, bn)
  const min = Math.min(rn, gn, bn)
  const l = (max + min) / 2
  if (max === min) return [0, 0, l * 100]
  const d = max - min
  const s = l > 0.5 ? d / (2 - max - min) : d / (max + min)
  let h = 0
  if (max === rn) h = (gn - bn) / d + (gn < bn ? 6 : 0)
  else if (max === gn) h = (bn - rn) / d + 2
  else h = (rn - gn) / d + 4
  return [Math.round(h * 60), Math.round(s * 100), Math.round(l * 100)]
}

function hslToRgb(h: number, s: number, l: number): [number, number, number] {
  const sn = s / 100
  const ln = l / 100
  const c = (1 - Math.abs(2 * ln - 1)) * sn
  const x = c * (1 - Math.abs(((h / 60) % 2) - 1))
  const m = ln - c / 2
  let rn = 0
  let gn = 0
  let bn = 0
  if (h < 60) [rn, gn, bn] = [c, x, 0]
  else if (h < 120) [rn, gn, bn] = [x, c, 0]
  else if (h < 180) [rn, gn, bn] = [0, c, x]
  else if (h < 240) [rn, gn, bn] = [0, x, c]
  else if (h < 300) [rn, gn, bn] = [x, 0, c]
  else [rn, gn, bn] = [c, 0, x]
  return [
    Math.round((rn + m) * 255),
    Math.round((gn + m) * 255),
    Math.round((bn + m) * 255),
  ]
}

function clamp(v: number, min: number, max: number): number {
  return Math.min(max, Math.max(min, v))
}

function relativeLuminance(r: number, g: number, b: number): number {
  const toLin = (c: number) => {
    const s = c / 255
    return s <= 0.03928 ? s / 12.92 : ((s + 0.055) / 1.055) ** 2.4
  }
  return 0.2126 * toLin(r) + 0.7152 * toLin(g) + 0.0722 * toLin(b)
}

function rgbStr(rgb: [number, number, number], alpha?: number): string {
  if (alpha === undefined) return `rgb(${rgb[0]}, ${rgb[1]}, ${rgb[2]})`
  return `rgba(${rgb[0]}, ${rgb[1]}, ${rgb[2]}, ${alpha})`
}

const ACCENT_CSS_PROPS = [
  '--primary',
  '--primary-foreground',
  '--ring',
  '--link',
  '--link-hover',
  '--accent',
  '--accent-foreground',
  '--border',
  '--glass-shadow',
  '--glass-shadow-hover',
  '--glass-overlay-shadow',
] as const

export function clearAccentCssVars(root: HTMLElement) {
  for (const prop of ACCENT_CSS_PROPS) {
    root.style.removeProperty(prop)
  }
}

export function applyAccentCssVars(root: HTMLElement, rawHex: string, isDark: boolean) {
  const hex = normalizeHex(rawHex) ?? DEFAULT_ACCENT_HEX
  const [r, g, b] = hexToRgb(hex)
  const [h, s, l] = rgbToHsl(r, g, b)

  const primarySat = isDark ? clamp(s, 14, 78) : clamp(s, 14, 74)
  const primaryLight = isDark ? clamp(l, 56, 70) : clamp(l, 30, 44)
  const primaryRgb = hslToRgb(h, primarySat, primaryLight)
  const primaryFg = relativeLuminance(...primaryRgb) > 0.42 ? '#08101c' : '#f8fafc'

  // Link shade is intentionally calmer & darker in light mode to avoid glare.
  const linkSat = isDark ? clamp(s, 14, 62) : clamp(s, 14, 54)
  const linkLight = isDark ? clamp(l, 68, 78) : clamp(l, 24, 34)
  const linkHoverLight = isDark ? clamp(linkLight + 9, 75, 88) : clamp(linkLight - 7, 16, 26)
  const linkRgb = hslToRgb(h, linkSat, linkLight)
  const linkHoverRgb = hslToRgb(h, linkSat, linkHoverLight)

  const accentFgRgb = hslToRgb(h, linkSat, isDark ? 76 : 32)
  const glowRgb = hslToRgb(h, clamp(s, 18, 72), isDark ? 56 : 48)

  root.style.setProperty('--primary', rgbStr(primaryRgb))
  root.style.setProperty('--primary-foreground', primaryFg)
  root.style.setProperty('--ring', rgbStr(primaryRgb))
  root.style.setProperty('--link', rgbStr(linkRgb))
  root.style.setProperty('--link-hover', rgbStr(linkHoverRgb))
  root.style.setProperty('--accent', rgbStr(primaryRgb, isDark ? 0.16 : 0.11))
  root.style.setProperty('--accent-foreground', rgbStr(accentFgRgb))
  root.style.setProperty('--border', rgbStr(glowRgb, isDark ? 0.18 : 0.13))

  if (isDark) {
    root.style.setProperty(
      '--glass-shadow',
      `0 14px 36px -6px rgba(0, 0, 0, 0.48), 0 2px 10px ${rgbStr(glowRgb, 0.08)}`,
    )
    root.style.setProperty(
      '--glass-shadow-hover',
      `0 20px 44px -6px rgba(0, 0, 0, 0.56), 0 4px 16px ${rgbStr(glowRgb, 0.16)}`,
    )
    root.style.setProperty(
      '--glass-overlay-shadow',
      `0 28px 68px -8px rgba(0, 0, 0, 0.68), 0 4px 20px ${rgbStr(glowRgb, 0.14)}`,
    )
  } else {
    root.style.setProperty(
      '--glass-shadow',
      `0 12px 32px -6px ${rgbStr(glowRgb, 0.11)}, 0 3px 10px -2px rgba(15, 23, 42, 0.05)`,
    )
    root.style.setProperty(
      '--glass-shadow-hover',
      `0 18px 38px -8px ${rgbStr(glowRgb, 0.17)}, 0 5px 14px -3px rgba(15, 23, 42, 0.07)`,
    )
    root.style.setProperty(
      '--glass-overlay-shadow',
      `0 26px 64px -10px ${rgbStr(glowRgb, 0.19)}, 0 8px 24px -4px rgba(15, 23, 42, 0.12)`,
    )
  }
}
