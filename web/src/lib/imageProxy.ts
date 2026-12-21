export function toImageProxyUrl(raw: string): string {
  return `/api/v1/images/proxy?url=${encodeURIComponent(raw)}`
}

export function normalizeImageSrc(raw: string): string {
  const trimmed = raw.trim()
  if (!trimmed) return ''
  if (trimmed.startsWith('/api/v1/images/proxy')) return trimmed
  if (trimmed.startsWith('//')) return `https:${trimmed}`
  if (trimmed.startsWith('/')) return `https://www.nodeseek.com${trimmed}`
  return trimmed
}

export function shouldProxyUpfront(src: string): boolean {
  try {
    const u = new URL(src)
    const host = u.hostname.toLowerCase()
    return (
      host === 'nodeseek.com' ||
      host.endsWith('.nodeseek.com') ||
      host === 'nodeimage.com' ||
      host.endsWith('.nodeimage.com') ||
      host === '111666.best' ||
      host.endsWith('.111666.best')
    )
  } catch {
    return false
  }
}

export function resolveDisplayImage(raw: string): {
  src: string
  origSrc: string
  proxied: boolean
} {
  const origSrc = normalizeImageSrc(raw)
  if (!origSrc) return { src: '', origSrc: '', proxied: false }
  if (origSrc.startsWith('/api/v1/images/proxy')) {
    return { src: origSrc, origSrc, proxied: true }
  }
  const proxied = shouldProxyUpfront(origSrc)
  return {
    src: proxied ? toImageProxyUrl(origSrc) : origSrc,
    origSrc,
    proxied,
  }
}
