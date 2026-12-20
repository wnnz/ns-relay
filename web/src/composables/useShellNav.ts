import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Bell, Bookmark, Compass, Settings } from 'lucide-vue-next'
import { useNsAccountStore } from '@/stores/nsAccount'
import { usePreferencesStore } from '@/stores/preferences'
import { getSkinMeta } from '@/lib/skins'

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
    () => ns.categories.find((c) => c.slug === activeCategory.value)?.name ?? 'all',
  )

  const activeTabTitle = computed(() => {
    if (route.name === 'feed') return `${activeCategory.value || 'all'}.feed`
    if (route.name === 'post') return `thread-${route.params.id}.md`
    if (route.name === 'notifications') return 'inbox.log'
    if (route.name === 'library') return 'bookmarks.json'
    if (route.name === 'settings') return 'settings.toml'
    if (route.name === 'user') return `profile-${route.params.uid}.md`
    return 'workspace.md'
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
    activeTabTitle,
    navItems,
    selectCategory,
    openSearch,
  }
}
