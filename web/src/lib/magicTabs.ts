import type MarkdownIt from 'markdown-it'
import type StateBlock from 'markdown-it/lib/rules_block/state_block.mjs'
import {
  getTrimmedBlockLine,
  nextCodeFenceState,
  registerFoldRules,
  tokenizeBlockRange,
  type CodeFenceTracker,
} from './magicFold'

const RE_TABS_OPEN = /^(:{3,})\s*tabs(?:\s+.*)?$/i
const RE_TAB_ITEM_OPEN = /^(:{3,})\s*tab-item(?:\s+(.*))?$/i
const RE_CONTAINER_CLOSE = /^(:{3,})\s*$/
const RE_NESTED_CONTAINER = /^(:{3,})\s*(?:tabs|fold|details|spoiler)\b/i

interface TabSection {
  title: string
  startLine: number
  endLine: number
}

function magicTabsBlockRule(
  state: StateBlock,
  startLine: number,
  endLine: number,
  silent: boolean,
): boolean {
  if ((state.sCount[startLine] ?? 0) - state.blkIndent >= 4) return false
  const openMatch = RE_TABS_OPEN.exec(getTrimmedBlockLine(state, startLine))
  if (!openMatch || !openMatch[1]) return false
  if (silent) return true

  const outerColons = openMatch[1].length
  const sections: TabSection[] = []
  let activeTitle = ''
  let activeStart = -1
  let activeColons = 3
  let nestedDepth = 0
  let fence: CodeFenceTracker | null = null
  let closeLine = endLine

  for (let line = startLine + 1; line < endLine; line++) {
    const trimmed = getTrimmedBlockLine(state, line)
    const updated = nextCodeFenceState(trimmed, fence)
    if (fence || updated) {
      fence = updated
      continue
    }

    if (activeStart >= 0) {
      if (RE_NESTED_CONTAINER.test(trimmed)) {
        nestedDepth++
        continue
      }
      if (nestedDepth > 0) {
        if (RE_CONTAINER_CLOSE.test(trimmed)) nestedDepth--
        continue
      }
      const nextItem = RE_TAB_ITEM_OPEN.exec(trimmed)
      if (nextItem && nextItem[1]) {
        sections.push({ title: activeTitle, startLine: activeStart, endLine: line })
        activeTitle = (nextItem[2] ?? '').trim() || `标签 ${sections.length + 1}`
        activeStart = line + 1
        activeColons = nextItem[1].length
        continue
      }
      const closeMatch = RE_CONTAINER_CLOSE.exec(trimmed)
      if (closeMatch && closeMatch[1]) {
        const colons = closeMatch[1].length
        sections.push({ title: activeTitle, startLine: activeStart, endLine: line })
        activeStart = -1
        if (colons >= outerColons && outerColons > activeColons) {
          closeLine = line
          break
        }
        continue
      }
    } else {
      const itemMatch = RE_TAB_ITEM_OPEN.exec(trimmed)
      if (itemMatch && itemMatch[1]) {
        activeTitle = (itemMatch[2] ?? '').trim() || `标签 ${sections.length + 1}`
        activeStart = line + 1
        activeColons = itemMatch[1].length
        continue
      }
      if (RE_CONTAINER_CLOSE.test(trimmed)) {
        closeLine = line
        break
      }
    }
  }

  if (activeStart >= 0) {
    sections.push({ title: activeTitle, startLine: activeStart, endLine: closeLine })
  }

  state.push('ns_tabs_open', 'div', 1).attrSet('class', 'nsk-magic-tabs')
  for (const sec of sections) {
    state.push('ns_tab_title_open', 'div', 1).attrSet('class', 'nsk-magic-tab-title')
    const inline = state.push('inline', '', 0)
    inline.content = sec.title
    inline.children = []
    state.push('ns_tab_title_close', 'div', -1)

    state.push('ns_tab_body_open', 'div', 1).attrSet('class', 'nsk-magic-tab-body')
    tokenizeBlockRange(state, sec.startLine, sec.endLine)
    state.push('ns_tab_body_close', 'div', -1)
  }
  state.push('ns_tabs_close', 'div', -1)

  state.line = Math.min(endLine, closeLine + 1)
  return true
}

export function registerMagicTabsPlugin(md: MarkdownIt): void {
  registerFoldRules(md)
  md.block.ruler.before('fence', 'ns_magic_tabs', magicTabsBlockRule)

  const defaultFence = md.renderer.rules.fence
  md.renderer.rules.fence = (tokens, idx, options, env, self) => {
    const html = defaultFence
      ? defaultFence(tokens, idx, options, env, self)
      : self.renderToken(tokens, idx, options)
    // eslint-disable-next-line no-control-regex
    return html.includes('\x1b') ? html.replace(/\x1b/g, '<span data-ansicode="27"></span>') : html
  }
}
