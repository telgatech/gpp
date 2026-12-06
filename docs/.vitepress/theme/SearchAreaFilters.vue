<script setup lang="ts">
import { onMounted, onBeforeUnmount } from 'vue'

type SearchArea = 'all' | 'examples' | 'guide' | 'library' | 'reference'

const areas: { id: SearchArea; label: string }[] = [
  { id: 'all', label: 'All' },
  { id: 'examples', label: 'Examples' },
  { id: 'guide', label: 'Guide' },
  { id: 'library', label: 'Library' },
  { id: 'reference', label: 'Reference' }
]

let observer: MutationObserver | undefined

function mountFilters() {
  const shell = document.querySelector<HTMLElement>('.VPLocalSearchBox .shell')
  if (!shell || shell.querySelector('.gpp-search-area-filters')) return

  const searchBar = shell.querySelector('.search-bar')
  const results = shell.querySelector('.results')
  const input = shell.querySelector<HTMLInputElement>('.search-input')
  if (!searchBar || !results || !input) return

  const filters = document.createElement('div')
  filters.className = 'gpp-search-area-filters'
  filters.setAttribute('role', 'group')
  filters.setAttribute('aria-label', 'Filter search results by section')

  const activeArea = (): SearchArea => {
    const value = (globalThis as typeof globalThis & { __gppSearchArea?: SearchArea }).__gppSearchArea
    return areas.some((area) => area.id === value) ? value! : 'all'
  }

  const updateButtons = () => {
    for (const button of filters.querySelectorAll<HTMLButtonElement>('button')) {
      button.setAttribute('aria-pressed', String(button.dataset.area === activeArea()))
    }
  }

  for (const area of areas) {
    const button = document.createElement('button')
    button.type = 'button'
    button.textContent = area.label
    button.dataset.area = area.id
    button.setAttribute('aria-pressed', String(area.id === activeArea()))
    button.addEventListener('click', () => {
      ;(globalThis as typeof globalThis & { __gppSearchArea?: SearchArea }).__gppSearchArea = area.id
      updateButtons()

      // VitePress watches the input value to rerun MiniSearch. A trailing space
      // is ignored by tokenization and avoids changing the visible search terms.
      if (!input.value.endsWith(' ')) input.value += ' '
      else input.value = input.value.trimEnd()
      input.dispatchEvent(new Event('input', { bubbles: true }))
      input.focus()
    })
    filters.append(button)
  }

  searchBar.insertAdjacentElement('afterend', filters)
}

onMounted(() => {
  observer = new MutationObserver(mountFilters)
  observer.observe(document.body, { childList: true, subtree: true })
  mountFilters()
})

onBeforeUnmount(() => observer?.disconnect())
</script>

<template>
  <span class="gpp-search-area-filter-controller" aria-hidden="true" />
</template>
