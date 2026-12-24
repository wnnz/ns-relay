import type { CommentItem } from '@/types/feed'

export function extractCleanQuoteText(comment: CommentItem): string {
  if (comment.markdown) {
    const lines = comment.markdown.split(/\r?\n/)
    let idx = 0
    while (idx < lines.length && lines[idx].trimStart().startsWith('>')) {
      idx++
    }
    while (idx < lines.length && !lines[idx].trim()) {
      idx++
    }
    const stripped = lines.slice(idx).join('\n').trim()
    if (stripped) return stripped
    return comment.markdown.trim()
  }
  const el = document.createElement('div')
  el.innerHTML = comment.contentHtml
  el.querySelectorAll('blockquote').forEach((bq) => bq.remove())
  const stripped = (el.textContent || '').trim()
  if (stripped) return stripped
  const full = document.createElement('div')
  full.innerHTML = comment.contentHtml
  return (full.textContent || '').trim()
}

export function floorPageOf(floor: number): number {
  return floor <= 0 ? 1 : Math.floor((floor - 1) / 10) + 1
}

export function buildReplyMention(postId: number, author: string, floor: number): string {
  const page = floorPageOf(floor)
  return `@${author} [#${floor}](/post-${postId}-${page}#${floor}) `
}

export function buildQuoteMarkdown(postId: number, comment: CommentItem): { head: string; block: string } {
  const page = floorPageOf(comment.floor)
  const timeSuffix = comment.createdAt ? ` 发布于${comment.createdAt}` : ''
  const head = `> @${comment.author} [#${comment.floor}](/post-${postId}-${page}#${comment.floor})${timeSuffix}`
  const text = extractCleanQuoteText(comment)
  const body = text
    ? text
        .split(/\r?\n/)
        .map((line) => (line.trim() ? `> ${line}` : '>'))
        .join('\n')
    : '>'
  return { head, block: `${head}\n${body}\n\n` }
}
