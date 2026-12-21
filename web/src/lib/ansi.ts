interface AnsiStyleState {
  bold: boolean
  dim: boolean
  italic: boolean
  underline: boolean
  inverse: boolean
  strike: boolean
  fg: string | null
  bg: string | null
}

// CSI sequences (\x1b[...X) and OSC sequences (\x1b]...BEL/ST)
// eslint-disable-next-line no-control-regex
const RE_ANSI_TOKEN = /\x1b(?:\[([0-9;?]*)([A-Za-z])|\][^\x07\x1b]*(?:\x07|\x1b\\))/g
// eslint-disable-next-line no-control-regex
const RE_TRAILING_ESC = /\x1b(?:\[[0-9;?]*)?$/g
// eslint-disable-next-line no-control-regex
const RE_STRAY_CTRL = /[\x00-\x08\x0b-\x1a\x1c-\x1f\x7f]/g
const RE_LITERAL_ESC = /\\(?:033|x1[bB]|u001[bB]|e)\[/g
const CUBE_LEVELS = [0, 95, 135, 175, 215, 255] as const

function createDefaultState(): AnsiStyleState {
  return {
    bold: false,
    dim: false,
    italic: false,
    underline: false,
    inverse: false,
    strike: false,
    fg: null,
    bg: null,
  }
}

function clampByte(n: number): number {
  return Math.max(0, Math.min(255, n))
}

function rgbToHex(r: number, g: number, b: number): string {
  const hex = ((r << 16) | (g << 8) | b).toString(16).padStart(6, '0')
  return `#${hex}`
}

function ansi256ToColor(idx: number): string {
  if (idx < 16) return String(idx)
  if (idx <= 231) {
    const v = idx - 16
    const r = CUBE_LEVELS[Math.floor(v / 36)] ?? 0
    const g = CUBE_LEVELS[Math.floor((v % 36) / 6)] ?? 0
    const b = CUBE_LEVELS[v % 6] ?? 0
    return rgbToHex(r, g, b)
  }
  const gray = clampByte(8 + (idx - 232) * 10)
  return rgbToHex(gray, gray, gray)
}

function resetState(state: AnsiStyleState): void {
  state.bold = false
  state.dim = false
  state.italic = false
  state.underline = false
  state.inverse = false
  state.strike = false
  state.fg = null
  state.bg = null
}

function applySgrParams(rawParams: string, state: AnsiStyleState): void {
  const parts = rawParams === '' ? ['0'] : rawParams.split(';')
  const codes = parts.map((p) => (p === '' ? 0 : Number.parseInt(p, 10)))

  for (let i = 0; i < codes.length; i++) {
    const c = codes[i]
    if (c === undefined || Number.isNaN(c)) continue

    if (c === 0) resetState(state)
    else if (c === 1) state.bold = true
    else if (c === 2) state.dim = true
    else if (c === 3) state.italic = true
    else if (c === 4) state.underline = true
    else if (c === 7) state.inverse = true
    else if (c === 9) state.strike = true
    else if (c === 21 || c === 22) {
      state.bold = false
      state.dim = false
    } else if (c === 23) state.italic = false
    else if (c === 24) state.underline = false
    else if (c === 27) state.inverse = false
    else if (c === 29) state.strike = false
    else if (c >= 30 && c <= 37) state.fg = String(c - 30)
    else if (c === 39) state.fg = null
    else if (c >= 40 && c <= 47) state.bg = String(c - 40)
    else if (c === 49) state.bg = null
    else if (c >= 90 && c <= 97) state.fg = String(c - 90 + 8)
    else if (c >= 100 && c <= 107) state.bg = String(c - 100 + 8)
    else if (c === 38 || c === 48) {
      const mode = codes[i + 1]
      if (mode === 5) {
        const idx = codes[i + 2]
        if (idx !== undefined && idx >= 0 && idx <= 255) {
          const color = ansi256ToColor(idx)
          if (c === 38) state.fg = color
          else state.bg = color
        }
        i += 2
      } else if (mode === 2) {
        const r = codes[i + 2]
        const g = codes[i + 3]
        const b = codes[i + 4]
        if (r !== undefined && g !== undefined && b !== undefined) {
          const color = rgbToHex(clampByte(r), clampByte(g), clampByte(b))
          if (c === 38) state.fg = color
          else state.bg = color
        }
        i += 4
      }
    }
  }
}

function appendStyledChunk(frag: DocumentFragment, text: string, state: AnsiStyleState): void {
  const clean = text.replace(RE_TRAILING_ESC, '').replace(RE_STRAY_CTRL, '')
  if (!clean) return

  const fg = state.inverse ? (state.bg ?? 'default-bg') : state.fg
  const bg = state.inverse ? (state.fg ?? 'default-fg') : state.bg
  const hasModifiers = state.bold || state.dim || state.italic || state.underline || state.strike

  if (!fg && !bg && !hasModifiers) {
    frag.appendChild(document.createTextNode(clean))
    return
  }

  const span = document.createElement('span')
  const classes: string[] = []
  if (state.bold) classes.push('ns-ansi-bold')
  if (state.dim) classes.push('ns-ansi-dim')
  if (state.italic) classes.push('ns-ansi-italic')
  if (state.underline) classes.push('ns-ansi-underline')
  if (state.strike) classes.push('ns-ansi-strike')

  if (fg === 'default-bg') {
    classes.push('ns-ansi-fg-inv')
  } else if (fg) {
    if (fg.startsWith('#')) {
      classes.push('ns-ansi-fg-custom')
      span.style.setProperty('--ns-fg', fg)
    } else if (fg === '0' && !bg) {
      classes.push('ns-ansi-fg-0-bare')
    } else {
      classes.push(`ns-ansi-fg-${fg}`)
    }
  }

  if (bg === 'default-fg') {
    classes.push('ns-ansi-bg-inv')
  } else if (bg) {
    if (bg.startsWith('#')) {
      classes.push('ns-ansi-bg-custom')
      span.style.setProperty('--ns-bg', bg)
    } else {
      classes.push(`ns-ansi-bg-${bg}`)
    }
  }

  span.className = classes.join(' ')
  span.appendChild(document.createTextNode(clean))
  frag.appendChild(span)
}

function collectAnsiStream(node: Node, state: { out: string; sawSpan: boolean }): void {
  if (node.nodeType === Node.TEXT_NODE) {
    state.out += node.nodeValue ?? ''
    return
  }
  if (node.nodeType !== Node.ELEMENT_NODE) return
  const el = node as HTMLElement
  if (el.tagName === 'BR') {
    state.out += '\n'
    return
  }
  if (el.hasAttribute('data-ansicode')) {
    const code = Number.parseInt(el.getAttribute('data-ansicode') || '', 10)
    if (Number.isFinite(code) && code > 0 && code < 128) {
      state.out += String.fromCharCode(code)
      state.sawSpan = true
    }
  }
  el.childNodes.forEach((child) => collectAnsiStream(child, state))
}

export function parseAnsiToFragment(rawStream: string): DocumentFragment {
  const frag = document.createDocumentFragment()
  const stream = rawStream.replace(/\r\n/g, '\n')
  const state = createDefaultState()
  let cursor = 0

  RE_ANSI_TOKEN.lastIndex = 0
  let match = RE_ANSI_TOKEN.exec(stream)
  while (match !== null) {
    if (match.index > cursor) {
      appendStyledChunk(frag, stream.slice(cursor, match.index), state)
    }
    const params = match[1]
    const finalByte = match[2]
    if (finalByte === 'm' && params !== undefined && !params.includes('?')) {
      applySgrParams(params, state)
    }
    cursor = match.index + match[0].length
    match = RE_ANSI_TOKEN.exec(stream)
  }

  if (cursor < stream.length) {
    appendStyledChunk(frag, stream.slice(cursor), state)
  }
  return frag
}

export function enhanceAnsiBlocks(root: HTMLElement): void {
  root.querySelectorAll('pre > code').forEach((node) => {
    const codeEl = node as HTMLElement
    if (codeEl.dataset.nsAnsiReady === '1') return

    const isAnsiLang = /\blang(?:uage)?-ansi\b/i.test(codeEl.className)
    const collected = { out: '', sawSpan: false }
    codeEl.childNodes.forEach((child) => collectAnsiStream(child, collected))

    let stream = collected.out
    if (isAnsiLang && !collected.sawSpan && !stream.includes('\x1b')) {
      stream = stream.replace(RE_LITERAL_ESC, '\x1b[')
    }

    if (!isAnsiLang && !collected.sawSpan && !stream.includes('\x1b[')) return

    const frag = parseAnsiToFragment(stream)
    codeEl.replaceChildren(frag)
    codeEl.dataset.nsAnsiReady = '1'
    codeEl.parentElement?.classList.add('ns-ansi-pre')
  })
}
