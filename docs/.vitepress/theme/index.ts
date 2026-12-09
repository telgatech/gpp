import DefaultTheme from 'vitepress/theme'
import { h, nextTick } from 'vue'
import SearchAreaFilters from './SearchAreaFilters.vue'
import './custom.css'

const persistentSidebarSections = new Set(['guide', 'library', 'reference'])
let sidebarElement: HTMLElement | null = null
let sidebarStorageKey = ''

function saveSidebarPosition() {
  if (!sidebarElement || !sidebarStorageKey) return

  try {
    sessionStorage.setItem(sidebarStorageKey, String(sidebarElement.scrollTop))
  } catch {
    // Keep sidebar navigation working when browser storage is unavailable.
  }
}

function restoreSidebarPosition(pathname: string) {
  const section = pathname.split('/')[1]
  if (!persistentSidebarSections.has(section)) return

  const sidebar = document.querySelector<HTMLElement>('.VPSidebar')
  if (!sidebar) return

  if (sidebar !== sidebarElement) {
    sidebarElement?.removeEventListener('scroll', saveSidebarPosition)
    sidebarElement = sidebar
    sidebarElement.addEventListener('scroll', saveSidebarPosition, { passive: true })
  }

  sidebarStorageKey = `gpp-sidebar-scroll:${section}`

  try {
    const savedPosition = sessionStorage.getItem(sidebarStorageKey)
    if (savedPosition !== null && Number.isFinite(Number(savedPosition))) {
      sidebar.scrollTop = Number(savedPosition)
      return
    }
  } catch {
    // Fall back to showing the active item when browser storage is unavailable.
  }

  const activeLink = sidebar.querySelector<HTMLElement>('.VPSidebarItem.is-active > .item > .link')
  if (!activeLink) return

  const sidebarBounds = sidebar.getBoundingClientRect()
  const linkBounds = activeLink.getBoundingClientRect()
  if (linkBounds.top < sidebarBounds.top) {
    sidebar.scrollTop -= sidebarBounds.top - linkBounds.top
  } else {
    const bottomGap = Math.min(96, sidebar.clientHeight * 0.25)
    const preferredBottom = sidebarBounds.bottom - bottomGap
    if (linkBounds.bottom > preferredBottom) {
      sidebar.scrollTop += linkBounds.bottom - preferredBottom
    }
  }
}

export default {
  ...DefaultTheme,
  enhanceApp({ router }) {
    router.onAfterRouteChange = async (to) => {
      if (typeof window === 'undefined' || new URL(to, window.location.origin).hash) return

      await nextTick()
      restoreSidebarPosition(new URL(to, window.location.origin).pathname)
      document.querySelector('.VPDoc:not(:has(.cookbook-page)) .content')?.scrollTo(0, 0)
    }
  },
  Layout: () => h(DefaultTheme.Layout, null, {
    'layout-top': () => h('div', { class: 'early-release-banner', role: 'status' }, [
      // h('strong', 'Early release'),
      h('span', 'Early release. Not recommended for production use. Features and documentation may change.')
    ]),
    'home-hero-actions-after': () => h('p', { class: 'home-brand-notice' }, [
      'GPP is an independent open source project, not affiliated with or endorsed by Google or the Go project.'
    ]),
    'layout-bottom': () => h(SearchAreaFilters)
  })
}
