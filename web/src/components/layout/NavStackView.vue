<script setup lang="ts">
import {
  computed,
  nextTick,
  onMounted,
  onUnmounted,
  ref,
  shallowRef,
  watch,
  type Component as VueComponent,
} from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useSwipeBack } from '@/composables/useSwipeBack'
import {
  clearPopPending,
  consumePostPatchScroll,
  detailSnapshots,
  isBaseRouteName,
  isDetailRouteName,
  registerDetailSnapshotSource,
  savedBaseRoute,
} from '@/lib/navStack'
import { isWorkspaceSkin } from '@/lib/skins'
import { usePreferencesStore } from '@/stores/preferences'

const keepAliveViews = ['FeedView', 'SearchView', 'NotificationsView', 'LibraryView']

const route = useRoute()
const router = useRouter()
const prefs = usePreferencesStore()

const hostEl = ref<HTMLElement | null>(null)
const baseWrapEl = ref<HTMLElement | null>(null)
const snapWrapEl = ref<HTMLElement | null>(null)
const detailWrapEl = ref<HTMLElement | null>(null)
const cachedBaseComponent = shallowRef<VueComponent | null>(null)
const cachedBaseKey = ref('feed')

const stackEnabled = computed(() => !isWorkspaceSkin(prefs.skin))
const onDetail = computed(() => stackEnabled.value && isDetailRouteName(route.name))

const {
  swipeActive,
  settling,
  offsetX,
  swipeProgress,
  hostBox,
  measureHost,
  resetSwipeImmediate,
} = useSwipeBack({
  router,
  hostEl,
  onPrepareUnderlay: syncUnderlayScroll,
})

const topSnapshot = computed(() => {
  const list = detailSnapshots.value
  return list.length > 0 ? list[list.length - 1] : null
})

const useSnapshotUnderlay = computed(() => Boolean(topSnapshot.value))
const underlayLeft = computed(() => (hostBox.value.left < 32 ? 0 : hostBox.value.left - 12))

const underlayOuterStyle = computed(() => {
  const parallaxPct = swipeActive.value ? -Math.round((1 - swipeProgress.value) * 26 * 10) / 10 : 0
  return {
    left: `${underlayLeft.value}px`,
    right: '0px',
    transform: swipeActive.value ? `translate3d(${parallaxPct}%, 0, 0)` : undefined,
    transition: settling.value ? 'transform 205ms cubic-bezier(0.22, 1, 0.36, 1)' : 'none',
  }
})

const underlayInnerStyle = computed(() => {
  const padLeft = Math.max(0, hostBox.value.left - underlayLeft.value)
  return {
    paddingLeft: `${padLeft}px`,
    width: `${padLeft + hostBox.value.width}px`,
    paddingTop: `${hostBox.value.docTop}px`,
    paddingBottom: '5rem',
  }
})

const scrimStyle = computed(() => ({
  left: `${underlayLeft.value}px`,
  right: '0px',
  opacity: String((1 - swipeProgress.value).toFixed(3)),
  transition: settling.value ? 'opacity 205ms ease-out' : 'none',
}))

const detailSheetStyle = computed(() => ({
  transform: `translate3d(${offsetX.value}px, 0, 0)`,
  transition: settling.value ? 'transform 205ms cubic-bezier(0.22, 1, 0.36, 1)' : 'none',
}))

function syncUnderlayScroll() {
  const apply = () => {
    if (useSnapshotUnderlay.value && topSnapshot.value) {
      if (snapWrapEl.value) snapWrapEl.value.scrollTop = topSnapshot.value.scrollY
    } else if (baseWrapEl.value) {
      baseWrapEl.value.scrollTop = savedBaseRoute.value.scrollY
    }
  }
  apply()
  void nextTick(apply)
}

watch(
  () => [route.name, route.fullPath] as const,
  () => {
    if (isBaseRouteName(route.name)) {
      const rec = route.matched[route.matched.length - 1]
      const comp = rec?.components?.default
      if (comp && typeof comp === 'object') {
        cachedBaseComponent.value = comp as VueComponent
        cachedBaseKey.value = String(route.name)
      }
    }
  },
  { immediate: true },
)

watch(
  () => route.fullPath,
  () => {
    resetSwipeImmediate()
    clearPopPending()
    if (onDetail.value) {
      measureHost()
      void nextTick(syncUnderlayScroll)
      if (!cachedBaseComponent.value) {
        void import('@/views/FeedView.vue').then((m) => {
          if (!cachedBaseComponent.value) {
            cachedBaseComponent.value = m.default
            cachedBaseKey.value = 'feed'
          }
        })
      }
      return
    }
    const targetY = consumePostPatchScroll()
    if (targetY !== null) {
      if (baseWrapEl.value) baseWrapEl.value.scrollTop = 0
      window.scrollTo({ top: targetY, behavior: 'instant' as ScrollBehavior })
    }
  },
  { flush: 'post' },
)

onMounted(() => {
  registerDetailSnapshotSource(() => detailWrapEl.value)
  if (onDetail.value && !cachedBaseComponent.value) {
    void import('@/views/FeedView.vue').then((m) => {
      if (!cachedBaseComponent.value) {
        cachedBaseComponent.value = m.default
        cachedBaseKey.value = 'feed'
      }
    })
  }
})

onUnmounted(() => {
  registerDetailSnapshotSource(null)
})
</script>

<template>
  <RouterView v-slot="{ Component, route: viewRoute }">
    <!-- Desktop disguise skins (Codex / Antigravity) keep standard KeepAlive view switching -->
    <KeepAlive v-if="!stackEnabled" :include="keepAliveViews">
      <component :is="Component" :key="String(viewRoute.name || viewRoute.path)" />
    </KeepAlive>

    <!-- Mobile / Tablet / Default skin: dual-layer live stack for zero-blank iOS interactive swipe-back -->
    <div v-else ref="hostEl" class="relative w-full">
      <!-- 1. Persistent Base Layer (<KeepAlive> of Feed / Search / Notifications / Library / Settings) -->
      <div
        ref="baseWrapEl"
        :class="
          onDetail
            ? [
                'fixed inset-y-0 z-20 overflow-y-hidden pointer-events-none select-none will-change-transform nav-underlay-bg',
                swipeActive && !useSnapshotUnderlay ? 'visible' : 'invisible',
              ]
            : 'w-full'
        "
        :style="onDetail ? underlayOuterStyle : undefined"
        :inert="onDetail || undefined"
        :aria-hidden="onDetail ? 'true' : undefined"
      >
        <div v-if="cachedBaseComponent" :style="onDetail ? underlayInnerStyle : undefined">
          <KeepAlive :include="keepAliveViews">
            <component :is="cachedBaseComponent" :key="cachedBaseKey" />
          </KeepAlive>
        </div>
      </div>

      <!-- 2. Detail-to-Detail Snapshot Underlay (e.g. swiping back from /user/:uid to /post/:id) -->
      <div
        v-if="onDetail && useSnapshotUnderlay && topSnapshot"
        ref="snapWrapEl"
        class="fixed inset-y-0 z-20 overflow-y-hidden pointer-events-none select-none will-change-transform nav-underlay-bg"
        :class="swipeActive ? 'visible' : 'invisible'"
        :style="underlayOuterStyle"
        aria-hidden="true"
      >
        <div :style="underlayInnerStyle" v-html="topSnapshot.html" />
      </div>

      <!-- 3. Parallax Dimming Scrim over Underlay -->
      <div
        v-if="onDetail && swipeActive"
        class="fixed inset-y-0 z-[25] pointer-events-none nav-swipe-scrim"
        :style="scrimStyle"
        aria-hidden="true"
      />

      <!-- 4. Foreground Detail Card Layer (/post/:id, /user/:uid, /member) -->
      <div
        v-if="onDetail && Component"
        ref="detailWrapEl"
        :class="swipeActive ? 'relative z-30 will-change-transform nav-swipe-sheet' : 'w-full'"
        :style="swipeActive ? detailSheetStyle : undefined"
      >
        <component :is="Component" :key="viewRoute.path" />
      </div>
    </div>
  </RouterView>
</template>
