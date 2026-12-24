export interface InternalRouteTarget {
  path: string
  query?: Record<string, string>
  hash?: string
}

const URL_TOKEN_RE = /(https?:\/\/[^\s<>"']+|www\.[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}[^\s<>"']*)/gi
const TRAILING_PUNCT_RE = /[.,!?;:，。！？；：、'"’”】》]+$/

function escapeHtml(text: string): string {
  return text
    .replace(/&/g, '&amp;')
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#39;')
}

function splitTrailingPunctuation(rawUrl: string): { url: string; suffix: string } {
  let url = rawUrl
  let suffix = ''

  const m = url.match(TRAILING_PUNCT_RE)
  if (m) {
    suffix = m[0] + suffix
    url = url.slice(0, -m[0].length)
  }

  while (url.endsWith(')')) {
    const opens = (url.match(/\(/g) || []).length
    const closes = (url.match(/\)/g) || []).length
    if (closes <= opens) break
    suffix = ')' + suffix
    url = url.slice(0, -1)
  }

  while (url.endsWith(']')) {
    const opens = (url.match(/\[/g) || []).length
    const closes = (url.match(/\]/g) || []).length
    if (closes <= opens) break
    suffix = ']' + suffix
    url = url.slice(0, -1)
  }

  return { url, suffix }
}

export function renderPlainTextWithLinks(raw: string): string {
  if (!raw) return ''
  let out = ''
  let lastIdx = 0
  URL_TOKEN_RE.lastIndex = 0
  let match: RegExpExecArray | null
  while ((match = URL_TOKEN_RE.exec(raw)) !== null) {
    const start = match.index
    if (start > lastIdx) {
      out += escapeHtml(raw.slice(lastIdx, start))
    }
    const { url, suffix } = splitTrailingPunctuation(match[0])
    const href = url.toLowerCase().startsWith('www.') ? `https://${url}` : url
    out += `<a href="${escapeHtml(href)}">${escapeHtml(url)}</a>${escapeHtml(suffix)}`
    lastIdx = start + match[0].length
  }
  if (lastIdx < raw.length) {
    out += escapeHtml(raw.slice(lastIdx))
  }
  return `<p>${out.replace(/\r?\n/g, '<br>')}</p>`
}

export function unwrapJumpHref(raw: string): string {
  const trimmed = raw.trim()
  if (!trimmed) return ''
  const full = trimmed.startsWith('/') ? `https://www.nodeseek.com${trimmed}` : trimmed
  try {
    const u = new URL(full)
    if (u.pathname.toLowerCase() === '/jump') {
      const target = (u.searchParams.get('to') || '').trim()
      if (target) {
        const dest = new URL(target)
        if (dest.protocol === 'http:' || dest.protocol === 'https:') {
          return dest.toString()
        }
      }
    }
    return full
  } catch {
    return full
  }
}

export function resolveInternalRoute(href: string): InternalRouteTarget | null {
  try {
    const u = new URL(href, 'https://www.nodeseek.com')
    const host = u.hostname.toLowerCase()
    const currentHost = typeof window !== 'undefined' ? window.location.hostname.toLowerCase() : ''
    const isNodeSeek = host === 'www.nodeseek.com' || host === 'nodeseek.com'
    const isSelfOrigin = Boolean(currentHost && host === currentHost)
    if (!isNodeSeek && !isSelfOrigin) return null

    const postMatch = u.pathname.match(/^\/post-(\d+)(?:-(\d+))?\/?$/)
    if (postMatch) {
      const id = postMatch[1]
      const page = Number(postMatch[2] || 1)
      const floor = u.hash.replace(/^#(?:floor-)?/, '')
      return {
        path: `/post/${id}`,
        query: page > 1 ? { page: String(page) } : undefined,
        hash: /^\d+$/.test(floor) ? `#floor-${floor}` : undefined,
      }
    }

    const relayPostMatch = u.pathname.match(/^\/post\/(\d+)\/?$/)
    if (relayPostMatch && isSelfOrigin) {
      const page = Number(u.searchParams.get('page') || 1)
      const floor = u.hash.replace(/^#(?:floor-)?/, '')
      return {
        path: `/post/${relayPostMatch[1]}`,
        query: page > 1 ? { page: String(page) } : undefined,
        hash: /^\d+$/.test(floor) ? `#floor-${floor}` : undefined,
      }
    }

    const spaceMatch = u.pathname.match(/^\/(?:space|user)\/(\d+)\/?$/)
    if (spaceMatch) {
      return { path: `/user/${spaceMatch[1]}` }
    }

    if (u.pathname.toLowerCase() === '/member') {
      const targetName = (u.searchParams.get('t') || u.searchParams.get('q') || '').trim()
      if (targetName) {
        return { path: '/member', query: { t: targetName } }
      }
    }

    const catMatch = u.pathname.match(/^\/categories\/([a-zA-Z0-9_-]+)\/?$/)
    if (catMatch) {
      return { path: '/', query: { category: catMatch[1] } }
    }

    return null
  } catch {
    return null
  }
}
