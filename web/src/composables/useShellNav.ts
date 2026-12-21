import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Bell, Bookmark, Compass, Settings } from 'lucide-vue-next'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { CODEX_BOARD_TITLES, getSkinMeta } from '@/lib/skins'

const shellPostTitle = ref('')

export function setShellPostTitle(title: string) {
  shellPostTitle.value = title
}

export function useShellNav() {
  const route = useRoute()
  const router = useRouter()
  const ns = useNsAccountStore()
  const prefs = usePreferencesStore()

  const skinMeta = computed(() => getSkinMeta(prefs.skin))

  const activeCategory = computed(() =>
    route.name === 'feed' ? String(route.query.category || 'all') : '',
  )

  const activeCategoryName = computed(
    () => ns.categories.find((c) => c.slug === activeCategory.value)?.name ?? '广场',
  )

  const breadcrumbTitle = computed(() => {
    const isCodex = prefs.skin === 'codex'
    if (route.name === 'feed') {
      return isCodex
        ? (CODEX_BOARD_TITLES[activeCategory.value] ?? activeCategoryName.value)
        : activeCategoryName.value
    }
    if (route.name === 'search') return isCodex ? skinMeta.value.nav.search : '站内搜索'
    if (route.name === 'post') return shellPostTitle.value || `Thread #${route.params.id}`
    if (route.name === 'notifications') return isCodex ? skinMeta.value.nav.notifications : '消息通知'
    if (route.name === 'library') return isCodex ? skinMeta.value.nav.library : '收藏与足迹'
    if (route.name === 'settings') return isCodex ? skinMeta.value.nav.settings : '偏好与凭证'
    if (route.name === 'user') return `User #${route.params.uid}`
    return 'Workspace'
  })

  const navItems = computed(() => [
    { to: '/', name: 'feed', label: skinMeta.value.nav.feed, icon: Compass },
    { to: '/notifications', name: 'notifications', label: skinMeta.value.nav.notifications, icon: Bell, badge: true },
    { to: '/library', name: 'library', label: skinMeta.value.nav.library, icon: Bookmark },
    { to: '/settings', name: 'settings', label: skinMeta.value.nav.settings, icon: Settings },
  ])

  function selectCategory(slug: string) {
    void router.push({ path: '/', query: slug === 'all' ? {} : { category: slug } })
  }

  function openSearch() {
    const cat = activeCategory.value
    void router.push({
      path: '/search',
      query: cat && cat !== 'all' ? { category: cat } : undefined,
    })
  }

  return {
    route,
    router,
    ns,
    prefs,
    skinMeta,
    activeCategory,
    activeCategoryName,
    breadcrumbTitle,
    navItems,
    selectCategory,
    openSearch,
  }
}
