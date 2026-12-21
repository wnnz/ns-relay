interface TabPair {
  titleEl: HTMLElement
  bodyEl: HTMLElement
  label: string
  preActive: boolean
}

const retainedPreloaders = new WeakMap<HTMLElement, HTMLImageElement[]>()

function preloadTabImages(container: HTMLElement): void {
  const pool: HTMLImageElement[] = []
  retainedPreloaders.set(container, pool)

  container.querySelectorAll('img').forEach((img) => {
    img.loading = 'eager'
    img.setAttribute('loading', 'eager')
    img.decoding = 'sync'
    img.setAttribute('decoding', 'sync')

    if (img.complete && img.naturalWidth > 0) {
      delete img.dataset.nsImgLoading
      void img.decode?.().catch(() => {})
      return
    }

    img.dataset.nsImgLoading = '1'

    const releasePanelHold = () => {
      const panel = img.closest('.nsk-magic-tab-body') as HTMLElement | null
      if (panel) panel.style.minHeight = ''
    }

    img.addEventListener('load', () => {
      delete img.dataset.nsImgLoading
      delete img.dataset.nsImgBroken
      releasePanelHold()
      void img.decode?.().catch(() => {})
    })

    img.addEventListener('error', () => {
      if (!img.complete) return
      delete img.dataset.nsImgLoading
      img.dataset.nsImgBroken = '1'
      releasePanelHold()
    })

    const src = img.getAttribute('src') || img.src
    if (src) {
      const warm = new Image()
      warm.referrerPolicy = 'no-referrer'
      warm.decoding = 'async'
      warm.src = src
      pool.push(warm)
    }
  })
}

export function enhanceMagicTabs(root: HTMLElement): void {
  root.querySelectorAll('.nsk-magic-tabs').forEach((node) => {
    const container = node as HTMLElement
    if (container.dataset.nsTabsReady === '1') return

    const children = Array.from(container.children) as HTMLElement[]
    const pairs: TabPair[] = []

    for (let i = 0; i < children.length; i++) {
      const child = children[i]
      if (!child || !child.classList.contains('nsk-magic-tab-title')) continue

      const label = (child.textContent || '').trim() || `标签 ${pairs.length + 1}`
      const next = children[i + 1]
      let bodyEl: HTMLElement
      if (next && next.classList.contains('nsk-magic-tab-body')) {
        bodyEl = next
        i++
      } else {
        bodyEl = document.createElement('div')
        bodyEl.className = 'nsk-magic-tab-body'
        child.insertAdjacentElement('afterend', bodyEl)
      }

      const preActive =
        child.classList.contains('active') ||
        child.classList.contains('is-active') ||
        bodyEl.classList.contains('active') ||
        bodyEl.classList.contains('is-active')

      pairs.push({ titleEl: child, bodyEl, label, preActive })
    }

    container.dataset.nsTabsReady = '1'
    if (pairs.length === 0) return

    const firstPair = pairs[0]
    if (!firstPair) return

    container.classList.add('is-hydrated')
    preloadTabImages(container)

    const tablist = document.createElement('div')
    tablist.className = 'ns-magic-tablist no-scrollbar'
    tablist.setAttribute('role', 'tablist')
    container.insertBefore(tablist, firstPair.titleEl)

    const buttons: HTMLButtonElement[] = []
    const foundIdx = pairs.findIndex((p) => p.preActive)
    let activeIdx = foundIdx >= 0 ? foundIdx : 0
    let switchSeq = 0

    const commitActivePanel = (targetIdx: number, prevHeight: number) => {
      activeIdx = targetIdx
      pairs.forEach((pair, idx) => {
        const isActive = idx === targetIdx
        pair.bodyEl.classList.toggle('is-active', isActive)
        pair.bodyEl.setAttribute('aria-hidden', isActive ? 'false' : 'true')
        pair.bodyEl.inert = !isActive

        if (isActive) {
          const stillLoading = pair.bodyEl.querySelector("img[data-ns-img-loading='1']") !== null
          pair.bodyEl.style.minHeight =
            stillLoading && prevHeight > 80 ? `${Math.round(prevHeight)}px` : ''
        } else {
          pair.bodyEl.style.minHeight = ''
        }
      })
    }

    const activate = (nextIdx: number, focusBtn = false, immediate = false) => {
      const seq = ++switchSeq
      const prevBody = pairs[activeIdx]?.bodyEl
      const prevHeight = prevBody ? prevBody.getBoundingClientRect().height : 0

      buttons.forEach((btn, idx) => {
        const isSelected = idx === nextIdx
        btn.classList.toggle('is-active', isSelected)
        btn.setAttribute('aria-selected', isSelected ? 'true' : 'false')
        btn.tabIndex = isSelected ? 0 : -1
      })
      if (focusBtn) buttons[nextIdx]?.focus()

      if (immediate || nextIdx === activeIdx) {
        commitActivePanel(nextIdx, prevHeight)
        return
      }

      const targetBody = pairs[nextIdx]?.bodyEl
      if (!targetBody) return

      const readyImgs = Array.from(targetBody.querySelectorAll('img')).filter(
        (img) => img.complete && img.naturalWidth > 0 && typeof img.decode === 'function',
      )

      if (readyImgs.length === 0) {
        commitActivePanel(nextIdx, prevHeight)
        return
      }

      // Pin decoded bitmap in Blink ImageDecodeCache while previous tab stays painted,
      // then swap panels atomically in the same commit frame so zero blank frames appear.
      void Promise.all(readyImgs.map((img) => img.decode().catch(() => {}))).then(() => {
        if (seq !== switchSeq) return
        commitActivePanel(nextIdx, prevHeight)
      })
    }

    pairs.forEach((pair, idx) => {
      const btn = document.createElement('button')
      btn.type = 'button'
      btn.className = 'ns-magic-tab-btn'
      btn.setAttribute('role', 'tab')
      btn.textContent = pair.label
      btn.addEventListener('click', (e) => {
        e.stopPropagation()
        activate(idx)
      })
      buttons.push(btn)
      tablist.appendChild(btn)

      pair.bodyEl.setAttribute('role', 'tabpanel')
      pair.titleEl.remove()
    })

    tablist.addEventListener('keydown', (e) => {
      if (pairs.length < 2) return
      let next = -1
      if (e.key === 'ArrowRight') next = (activeIdx + 1) % pairs.length
      else if (e.key === 'ArrowLeft') next = (activeIdx - 1 + pairs.length) % pairs.length
      else if (e.key === 'Home') next = 0
      else if (e.key === 'End') next = pairs.length - 1
      if (next >= 0) {
        e.preventDefault()
        activate(next, true)
      }
    })

    activate(activeIdx, false, true)
  })
}
