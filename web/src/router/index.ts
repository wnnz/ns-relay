import { createRouter, createWebHistory } from 'vue-router'
import {
  consumeRouterInstantScroll,
  recordRouteStackTransition,
} from '@/lib/navStack'
import { useAuthStore } from '@/stores/auth'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/setup', name: 'setup', component: () => import('@/views/SetupView.vue'), meta: { public: true, title: '初始化' } },
    { path: '/login', name: 'login', component: () => import('@/views/LoginView.vue'), meta: { public: true, title: '登录' } },
    { path: '/', name: 'feed', component: () => import('@/views/FeedView.vue'), meta: { title: '广场' } },
    { path: '/post/:id', name: 'post', component: () => import('@/views/PostDetailView.vue'), meta: { title: '加载中' } },
    { path: '/search', name: 'search', component: () => import('@/views/SearchView.vue'), meta: { title: '站内搜索' } },
    { path: '/notifications', name: 'notifications', component: () => import('@/views/NotificationsView.vue'), meta: { title: '消息通知' } },
    { path: '/user/:uid', name: 'user', component: () => import('@/views/UserProfileView.vue'), meta: { title: '用户主页' } },
    { path: '/member', name: 'member', component: () => import('@/views/UserProfileView.vue'), meta: { title: '用户主页' } },
    { path: '/library', name: 'library', component: () => import('@/views/LibraryView.vue'), meta: { title: '收藏与足迹' } },
    { path: '/settings', name: 'settings', component: () => import('@/views/SettingsView.vue'), meta: { title: '偏好与凭证' } },
    { path: '/:pathMatch(.*)*', redirect: '/' },
  ],
  scrollBehavior(to, _from, saved) {
    const instantY = consumeRouterInstantScroll()
    if (instantY !== null) {
      return { top: instantY, behavior: 'instant' as ScrollBehavior }
    }
    if (saved) {
      return new Promise((resolve) => {
        requestAnimationFrame(() => resolve(saved))
      })
    }
    if (to.hash) {
      return false
    }
    return { top: 0 }
  },
})

router.beforeEach(async (to, from) => {
  recordRouteStackTransition(to, from)
  const auth = useAuthStore()
  if (!auth.loaded) {
    try {
      await auth.refresh()
    } catch {
      return true
    }
  }

  if (auth.needsSetup) {
    if (to.name !== 'setup') return { name: 'setup' }
    return true
  }

  if (!auth.authenticated) {
    if (to.name !== 'login') {
      return { name: 'login', query: to.fullPath !== '/' ? { redirect: to.fullPath } : undefined }
    }
    return true
  }

  if (to.meta.public) {
    return { name: 'feed' }
  }

  const ns = useNsAccountStore()
  if (ns.categories.length === 0) {
    void ns.bootstrap()
  }
  return true
})

router.afterEach((to) => {
  const prefs = usePreferencesStore()
  const suffix = getSkinMeta(prefs.skin).tabSuffix
  const title = typeof to.meta.title === 'string' ? to.meta.title : ''
  document.title = title ? `${title} · ${suffix}` : suffix
})

export default router
