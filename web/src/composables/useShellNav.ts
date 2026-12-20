import { computed, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Bell, Bookmark, Compass, Settings } from 'lucide-vue-next'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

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
    if (route.name === 'feed') return activeCategoryName.value
    if (route.name === 'post') return shellPostTitle.value || `Thread #${route.params.id}`
    if (route.name === 'notifications') return '消息通知'
    if (route.name === 'library') return '收藏与足迹'
    if (route.name === 'settings') return '偏好与凭证'
    if (route.name === 'user') return `User #${route.params.uid}`
    return 'Workspace'
  })

  const categoryGroups = computed(() => {
    const groups = [{ label: 'NSRelay', items: ns.categories.slice(0, 6) }]
    if (ns.categories.length > 6) {
      groups.push({ label: 'Workspace', items: ns.categories.slice(6) })
    }
    return groups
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
    ns.openSearch({ category: activeCategory.value || 'all' })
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
    categoryGroups,
    navItems,
    selectCategory,
    openSearch,
  }
}
