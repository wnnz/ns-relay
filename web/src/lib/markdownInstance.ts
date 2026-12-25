import MarkdownIt from 'markdown-it'
import { registerMagicTabsPlugin } from '@/lib/magicTabs'
import { registerStickerPlugin } from '@/lib/stickers'

const sharedMarkdownIt = new MarkdownIt({
  html: true,
  linkify: true,
  breaks: true,
})

registerMagicTabsPlugin(sharedMarkdownIt)
registerStickerPlugin(sharedMarkdownIt)

export function renderSharedMarkdown(source: string): string {
  return sharedMarkdownIt.render(source)
}
