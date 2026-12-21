import type MarkdownIt from 'markdown-it'
import type StateBlock from 'markdown-it/lib/rules_block/state_block.mjs'

const RE_CODE_FENCE = /^(`{3,}|~{3,})/
const RE_FOLD_OPEN = /^(:{3,})\s*(?:fold|details|spoiler)(?:\s+(.*))?$/i
const RE_CONTAINER_CLOSE = /^(:{3,})\s*$/
const RE_NESTED_CONTAINER = /^(:{3,})\s*(?:tabs|fold|details|spoiler)\b/i
const RE_DETAILS_OPEN = /^<details(\s[^>]*)?>\s*(?:<summary>([\s\S]*?)<\/summary>\s*)?$/i
const RE_SUMMARY_LINE = /^<summary>([\s\S]*?)<\/summary>\s*$/i
const RE_DETAILS_TAG_OPEN = /^<details\b/i
const RE_DETAILS_TAG_CLOSE = /^<\/details>\s*$/i

export interface CodeFenceTracker {
  ch: string
  len: number
}

export function getTrimmedBlockLine(state: StateBlock, line: number): string {
  const start = (state.bMarks[line] ?? 0) + (state.tShift[line] ?? 0)
  const end = state.eMarks[line] ?? start
  return state.src.slice(start, end).trim()
}

export function nextCodeFenceState(
  trimmed: string,
  fence: CodeFenceTracker | null,
): CodeFenceTracker | null {
  const m = RE_CODE_FENCE.exec(trimmed)
  if (!m || !m[1]) return fence
  const seq = m[1]
  const ch = seq[0] ?? '`'
  if (!fence) return { ch, len: seq.length }
  if (fence.ch === ch && seq.length >= fence.len && /^(`+|~+)\s*$/.test(trimmed)) return null
  return fence
}

export function tokenizeBlockRange(state: StateBlock, startLine: number, endLine: number): void {
  if (endLine <= startLine) return
  const oldMax = state.lineMax
  state.lineMax = endLine
  state.md.block.tokenize(state, startLine, endLine)
  state.lineMax = oldMax
}

function emitDetailsTokens(
  state: StateBlock,
  summary: string,
  isOpen: boolean,
  bodyStart: number,
  bodyEnd: number,
): void {
  const openTok = state.push('ns_details_open', 'details', 1)
  if (isOpen) openTok.attrSet('open', '')
  state.push('ns_summary_open', 'summary', 1)
  const inline = state.push('inline', '', 0)
  inline.content = summary.replace(/<\/?[^>]+>/g, '').trim() || '点击展开'
  inline.children = []
  state.push('ns_summary_close', 'summary', -1)
  tokenizeBlockRange(state, bodyStart, bodyEnd)
  state.push('ns_details_close', 'details', -1)
}

function foldContainerRule(
  state: StateBlock,
  startLine: number,
  endLine: number,
  silent: boolean,
): boolean {
  if ((state.sCount[startLine] ?? 0) - state.blkIndent >= 4) return false
  const openMatch = RE_FOLD_OPEN.exec(getTrimmedBlockLine(state, startLine))
  if (!openMatch) return false
  if (silent) return true

  const title = (openMatch[2] ?? '').trim() || '点击展开'
  let nested = 0
  let fence: CodeFenceTracker | null = null
  let closeLine = endLine

  for (let line = startLine + 1; line < endLine; line++) {
    const trimmed = getTrimmedBlockLine(state, line)
    const updated = nextCodeFenceState(trimmed, fence)
    if (fence || updated) {
      fence = updated
      continue
    }
    if (RE_NESTED_CONTAINER.test(trimmed)) nested++
    else if (RE_CONTAINER_CLOSE.test(trimmed)) {
      if (nested > 0) nested--
      else {
        closeLine = line
        break
      }
    }
  }

  emitDetailsTokens(state, title, false, startLine + 1, closeLine)
  state.line = Math.min(endLine, closeLine + 1)
  return true
}

function htmlDetailsRule(
  state: StateBlock,
  startLine: number,
  endLine: number,
  silent: boolean,
): boolean {
  if ((state.sCount[startLine] ?? 0) - state.blkIndent >= 4) return false
  const openMatch = RE_DETAILS_OPEN.exec(getTrimmedBlockLine(state, startLine))
  if (!openMatch) return false
  if (silent) return true

  const isOpen = /\bopen\b/i.test(openMatch[1] ?? '')
  let summary = (openMatch[2] ?? '').trim()
  let bodyStart = startLine + 1
  if (!summary && bodyStart < endLine) {
    const sumMatch = RE_SUMMARY_LINE.exec(getTrimmedBlockLine(state, bodyStart))
    if (sumMatch) {
      summary = (sumMatch[1] ?? '').trim()
      bodyStart++
    }
  }

  let depth = 0
  let fence: CodeFenceTracker | null = null
  let closeLine = endLine
  for (let line = bodyStart; line < endLine; line++) {
    const trimmed = getTrimmedBlockLine(state, line)
    const updated = nextCodeFenceState(trimmed, fence)
    if (fence || updated) {
      fence = updated
      continue
    }
    if (RE_DETAILS_TAG_OPEN.test(trimmed) && !/<\/details>\s*$/i.test(trimmed)) depth++
    else if (RE_DETAILS_TAG_CLOSE.test(trimmed)) {
      if (depth > 0) depth--
      else {
        closeLine = line
        break
      }
    }
  }

  emitDetailsTokens(state, summary || '点击展开', isOpen, bodyStart, closeLine)
  state.line = Math.min(endLine, closeLine + 1)
  return true
}

export function registerFoldRules(md: MarkdownIt): void {
  md.block.ruler.before('html_block', 'ns_html_details', htmlDetailsRule)
  md.block.ruler.before('fence', 'ns_fold_container', foldContainerRule)
}
