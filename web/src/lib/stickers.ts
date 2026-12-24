import type MarkdownIt from 'markdown-it'
import { toImageProxyUrl } from './imageProxy'

export interface StickerItem {
  code: string
  file: string
}

export interface StickerGroup {
  id: 'ac' | 'yct' | 'xhj' | 'emoji'
  label: string
  isVideo?: boolean
  whiteTile?: boolean
  items: StickerItem[]
}

function padRange(start: number, end: number, padLen: number, ext: string): StickerItem[] {
  const out: StickerItem[] = []
  for (let i = start; i <= end; i++) {
    const code = String(i).padStart(padLen, '0')
    out.push({ code, file: ext ? `${code}.${ext}` : code })
  }
  return out
}

const XHJ_FILES = [
  '001.png', '002.png', '003.png', '004.gif', '005.png', '006.png', '007.png', '008.gif',
  '009.gif', '010.gif', '011.png', '012.gif', '013.gif', '014.gif', '015.gif', '016.gif',
  '017.gif', '018.gif', '019.gif', '020.gif', '021.gif', '022.png', '023.gif', '024.png',
  '025.png', '026.gif', '027.gif', '028.gif', '029.gif', '030.gif', '031.png', '032.png',
]

export const STICKER_GROUPS: StickerGroup[] = [
  {
    id: 'ac',
    label: 'AC娘',
    whiteTile: true,
    items: [
      ...padRange(1, 54, 2, 'png'),
      ...padRange(1001, 1040, 4, 'png'),
      ...padRange(2001, 2055, 4, 'png'),
    ],
  },
  {
    id: 'yct',
    label: '洋葱头',
    items: padRange(1, 22, 3, 'gif'),
  },
  {
    id: 'xhj',
    label: '小黄鸡',
    items: XHJ_FILES.map((file) => ({ code: file.replace(/\..*$/, ''), file })),
  },
  {
    id: 'emoji',
    label: 'Fluent',
    isVideo: true,
    items: padRange(0, 48, 2, ''),
  },
]

interface StickerLookupEntry {
  group: StickerGroup['id']
  code: string
  file: string
  isVideo: boolean
}

const STICKER_MAP = new Map<string, StickerLookupEntry>()
for (const g of STICKER_GROUPS) {
  for (const item of g.items) {
    STICKER_MAP.set(`${g.id}${item.code}`, {
      group: g.id,
      code: item.code,
      file: item.file,
      isVideo: Boolean(g.isVideo),
    })
  }
}

export function stickerThumbUrl(group: StickerGroup, item: StickerItem): string {
  const filename = group.isVideo ? `${item.file}.png` : item.file
  return toImageProxyUrl(`https://www.nodeseek.com/static/image/sticker/${group.id}/${filename}`)
}

export function stickerShortcode(groupId: StickerGroup['id'], code: string): string {
  return ` :${groupId}${code}: `
}

const SHORTCODE_RE = /:(br|(?:ac|yct|xhj|emoji)\d+):/g

function renderStickerTag(key: string): string | null {
  if (key === 'br') return '<br/>'
  const entry = STICKER_MAP.get(key)
  if (!entry) return null
  const base = `https://www.nodeseek.com/static/image/sticker/${entry.group}/${entry.file}`
  if (entry.isVideo) {
    return (
      `<video autoplay loop muted playsinline class="sticker" poster="${base}.png">` +
      `<source src="${base}.webm" type="video/webm">` +
      `<source src="${base}.mov" type="video/mp4">` +
      `</video>`
    )
  }
  return `<img class="sticker" src="${base}" loading="lazy" alt="${key}">`
}

export function registerStickerPlugin(md: MarkdownIt) {
  md.core.ruler.after('inline', 'ns_stickers', (state) => {
    const TokenCtor = state.Token
    for (const blockToken of state.tokens) {
      if (blockToken.type !== 'inline' || !blockToken.children) continue
      const nextChildren: InstanceType<typeof TokenCtor>[] = []
      let changed = false

      for (const child of blockToken.children) {
        if (child.type !== 'text' || !child.content.includes(':')) {
          nextChildren.push(child)
          continue
        }
        SHORTCODE_RE.lastIndex = 0
        let lastIdx = 0
        let match: RegExpExecArray | null
        while ((match = SHORTCODE_RE.exec(child.content)) !== null) {
          const html = renderStickerTag(match[1] ?? '')
          if (!html) continue
          changed = true
          if (match.index > lastIdx) {
            const t = new TokenCtor('text', '', 0)
            t.content = child.content.slice(lastIdx, match.index)
            nextChildren.push(t)
          }
          const h = new TokenCtor('html_inline', '', 0)
          h.content = html
          nextChildren.push(h)
          lastIdx = match.index + match[0].length
        }
        if (lastIdx === 0) {
          nextChildren.push(child)
        } else if (lastIdx < child.content.length) {
          const tail = new TokenCtor('text', '', 0)
          tail.content = child.content.slice(lastIdx)
          nextChildren.push(tail)
        }
      }

      if (changed) {
        blockToken.children = nextChildren
      }
    }
  })
}
