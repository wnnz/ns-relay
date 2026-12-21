<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import MarkdownIt from 'markdown-it'
import DOMPurify from 'dompurify'
import { X } from 'lucide-vue-next'
import { enhanceAnsiBlocks } from '@/lib/ansi'
import { registerMagicTabsPlugin } from '@/lib/magicTabs'
import { enhanceMagicTabs } from '@/lib/magicTabsDom'
import { renderPlainTextWithLinks, resolveInternalRoute, unwrapJumpHref } from '@/lib/richLinks'

const props = defineProps<{
  html?: string
  markdown?: string
  plainText?: string
}>()

const emit = defineEmits<{
  navigate: []
}>()

const router = useRouter()
const md = new MarkdownIt({
  html: true,
  linkify: true,
  breaks: true,
})
registerMagicTabsPlugin(md)

const containerRef = ref<HTMLElement | null>(null)
const lightboxSrc = ref<string | null>(null)

function toProxyUrl(raw: string): string {
  return `/api/v1/images/proxy?url=${encodeURIComponent(raw)}`
}

function shouldProxyUpfront(src: string): boolean {
  try {
    const u = new URL(src)
    const host = u.hostname.toLowerCase()
    return (
      host === 'nodeseek.com' ||
      host.endsWith('.nodeseek.com') ||
      host === 'nodeimage.com' ||
      host.endsWith('.nodeimage.com')
    )
  } catch {
    return false
  }
}

function normalizeImageSrc(raw: string): string {
  const trimmed = raw.trim()
  if (!trimmed) return ''
  if (trimmed.startsWith('/api/v1/images/proxy')) return trimmed
  if (trimmed.startsWith('//')) return `https:${trimmed}`
  if (trimmed.startsWith('/')) return `https://www.nodeseek.com${trimmed}`
  return trimmed
}

const safeHtml = computed(() => {
  const raw = props.html
    ? props.html
    : props.plainText !== undefined
      ? renderPlainTextWithLinks(props.plainText)
      : md.render(props.markdown ?? '')
  DOMPurify.addHook('afterSanitizeAttributes', (node) => {
    if (node.tagName === 'IMG') {
      const candidate = normalizeImageSrc(
        node.getAttribute('src') || node.getAttribute('data-src') || '',
      )
      if (candidate) {
        node.setAttribute('data-orig-src', candidate)
        node.setAttribute('src', shouldProxyUpfront(candidate) ? toProxyUrl(candidate) : candidate)
      }
      node.setAttribute('referrerpolicy', 'no-referrer')
      const inTabs = Boolean(node.closest?.('.nsk-magic-tabs'))
      node.setAttribute('loading', inTabs ? 'eager' : 'lazy')
    }
    if (node.tagName === 'A') {
      const href = node.getAttribute('href') || ''
      if (href && !href.startsWith('#')) {
        const resolved = unwrapJumpHref(href)
        node.setAttribute('href', resolved)
        if (!resolveInternalRoute(resolved)) {
          node.setAttribute('target', '_blank')
          node.setAttribute('rel', 'noopener noreferrer')
        } else {
          node.removeAttribute('target')
          node.removeAttribute('rel')
        }
      }
    }
  })
  const clean = DOMPurify.sanitize(raw, {
    ADD_ATTR: ['target', 'rel', 'loading', 'referrerpolicy', 'data-orig-src', 'data-ansicode'],
  })
  DOMPurify.removeAllHooks()
  return clean
})

function onBodyClick(event: MouseEvent) {
  const target = event.target as HTMLElement | null
  if (!target) return

  const anchor = target.closest('a') as HTMLAnchorElement | null
  if (anchor) {
    const href = anchor.getAttribute('href') || ''
    const internal = resolveInternalRoute(href)
    if (internal) {
      event.preventDefault()
      emit('navigate')
      void router.push(internal)
      return
    }
    // Allow native browser navigation for external <a target="_blank" rel="noopener noreferrer">
    // so mobile browsers and iOS PWAs never block the navigation via window.open popup filters.
    return
  }

  if (target.tagName === 'IMG' && !target.classList.contains('sticker')) {
    const src = (target as HTMLImageElement).src
    if (src) lightboxSrc.value = src
  }
}

function onImageError(event: Event) {
  const target = event.target as HTMLElement | null
  if (!target || target.tagName !== 'IMG') return
  const img = target as HTMLImageElement
  if (img.dataset.proxyTried === '1') return
  const orig = img.dataset.origSrc || img.src
  if (!orig || orig.startsWith('/api/v1/images/proxy') || !orig.startsWith('http')) return
  img.dataset.proxyTried = '1'
  img.src = toProxyUrl(orig)
}

function enhanceRichBlocks() {
  const root = containerRef.value
  if (!root) return
  enhanceAnsiBlocks(root)
  enhanceMagicTabs(root)
  root.querySelectorAll('pre').forEach((pre) => {
    if (pre.querySelector('.ns-copy-btn')) return
    pre.classList.add('relative', 'group')
    const btn = document.createElement('button')
    btn.type = 'button'
    btn.className = 'ns-copy-btn'
    btn.textContent = '复制'
    btn.addEventListener('click', (e) => {
      e.stopPropagation()
      const text = pre.querySelector('code')?.textContent ?? pre.textContent ?? ''
      void navigator.clipboard?.writeText(text).then(() => {
        btn.textContent = '已复制'
        window.setTimeout(() => {
          btn.textContent = '复制'
        }, 1600)
      })
    })
    pre.appendChild(btn)
  })
}

function onLightboxKeyDown(e: KeyboardEvent) {
  if (e.key === 'Escape' && lightboxSrc.value) {
    e.preventDefault()
    e.stopPropagation()
    lightboxSrc.value = null
  }
}

watch(lightboxSrc, (src) => {
  if (src) {
    window.addEventListener('keydown', onLightboxKeyDown, true)
  } else {
    window.removeEventListener('keydown', onLightboxKeyDown, true)
  }
})

watch(safeHtml, () => void nextTick(enhanceRichBlocks))

onMounted(() => {
  containerRef.value?.addEventListener('error', onImageError, true)
  void nextTick(enhanceRichBlocks)
})

onBeforeUnmount(() => {
  containerRef.value?.removeEventListener('error', onImageError, true)
  window.removeEventListener('keydown', onLightboxKeyDown, true)
})
</script>

<template>
  <div ref="containerRef">
    <!-- eslint-disable-next-line vue/no-v-html -->
    <div class="ns-prose text-sm sm:text-[15px]" @click="onBodyClick" v-html="safeHtml" />

    <Teleport to="body">
      <div
        v-if="lightboxSrc"
        data-ns-lightbox="true"
        class="glass-scrim-dark fixed inset-0 z-[70] flex items-center justify-center p-4"
        @click.self="lightboxSrc = null"
      >
        <button
          type="button"
          class="glass-overlay fixed right-4 top-4 inline-flex h-10 w-10 items-center justify-center rounded-xl text-foreground cursor-pointer"
          aria-label="关闭大图预览"
          @click="lightboxSrc = null"
        >
          <X class="h-5 w-5" />
        </button>
        <img
          :src="lightboxSrc"
          alt="图片大图预览"
          class="max-h-[90dvh] max-w-[94vw] rounded-2xl object-contain shadow-2xl"
        />
      </div>
    </Teleport>
  </div>
</template>
