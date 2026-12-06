<script setup>
import { computed, nextTick, onMounted, ref, shallowRef, watch } from 'vue'
import accounts from '../../../examples/accounts.gpp?raw'
import annotations from '../../../examples/annotations.gpp?raw'
import blog from '../../../examples/blog/main.gpp?raw'
import blogCSS from '../../../examples/blog/public/blog.css?raw'
import blogFirstPost from '../../../examples/blog/content/first-post.md?raw'
import blogSecondPost from '../../../examples/blog/content/second-post.md?raw'
import blogTemplate from '../../../examples/blog/templates/blog.html?raw'
import cache from '../../../examples/cache.gpp?raw'
import classes from '../../../examples/classes.gpp?raw'
import cron from '../../../examples/cron.gpp?raw'
import enums from '../../../examples/enums.gpp?raw'
import exceptions from '../../../examples/exceptions.gpp?raw'
import fallback from '../../../examples/multi_error_fallback.gpp?raw'
import generics from '../../../examples/generics.gpp?raw'
import goFromGPP from '../../../examples/interop/go_from_gpp/main.gpp?raw'
import goImportGPP from '../../../examples/interop/go_imports_gpp/greeting.gpp?raw'
import goImportGo from '../../../examples/interop/go_imports_gpp/main.go?raw'
import goNative from '../../../examples/interop/go_from_gpp/native.go?raw'
import operators from '../../../examples/operators.gpp?raw'
import queue from '../../../examples/queue.gpp?raw'
import regexp from '../../../examples/regexp.gpp?raw'
import safeAccess from '../../../examples/safe_access.gpp?raw'
import serialization from '../../../examples/serialization.gpp?raw'
import slices from '../../../examples/slices.gpp?raw'
import sqlExample from '../../../examples/sql.gpp?raw'
import workflow from '../../../examples/workflow.gpp?raw'
import examplesIndex from '../examples-source/index.md?raw'

const exampleMarkdownLoaders = import.meta.glob([
  '../examples-source/*.md',
  '!../examples-source/index.md',
], {
  query: '?raw',
  import: 'default',
})

const groups = [
  {
    title: 'Build an app',
    recipes: [
      {
        id: 'typed-resultsets',
        title: 'Strongly typed result sets',
        description: 'Query SQL directly into typed classes and inline struct shapes, with errors handled through exceptions.',
        command: 'gpp run examples/sql.gpp',
        files: [{ name: 'examples/sql.gpp', source: sqlExample }],
      },
      {
        id: 'user-accounts',
        title: 'Add user accounts',
        description: 'Signup, verification, password recovery, sessions, email OTP, and authenticator TOTP.',
        command: 'GPP_ADMIN_EMAIL=you@example.com gpp run examples/accounts.gpp',
        experimental: true,
        files: [{ name: 'examples/accounts.gpp', source: accounts }],
      },
      {
        id: 'markdown-blog',
        title: 'Add a Markdown blog',
        description: 'Mountable blog routes, templates, stylesheet, and sample posts.',
        command: 'gpp run examples/blog',
        files: [
          { name: 'examples/blog/main.gpp', source: blog },
          { name: 'examples/blog/templates/blog.html', source: blogTemplate },
          { name: 'examples/blog/public/blog.css', source: blogCSS },
          { name: 'examples/blog/content/first-post.md', source: blogFirstPost },
          { name: 'examples/blog/content/second-post.md', source: blogSecondPost },
        ],
      },
      {
        id: 'go-interop',
        title: 'Use Go and GPP together',
        description: 'Call Go from GPP and import generated GPP packages from Go.',
        command: 'gpp run examples/interop/go_from_gpp  # or go_imports_gpp',
        files: [
          { name: 'examples/interop/go_from_gpp/main.gpp', source: goFromGPP },
          { name: 'examples/interop/go_from_gpp/native.go', source: goNative },
          { name: 'examples/interop/go_imports_gpp/greeting.gpp', source: goImportGPP },
          { name: 'examples/interop/go_imports_gpp/main.go', source: goImportGo },
        ],
      },
    ],
  },
  {
    title: 'Add background work',
    recipes: [
      {
        id: 'durable-jobs',
        title: 'Process durable background jobs',
        description: 'Queue messages with priorities, retries, and dead-letter handling.',
        command: 'gpp run examples/queue.gpp',
        experimental: true,
        files: [{ name: 'examples/queue.gpp', source: queue }],
      },
      {
        id: 'workflow',
        title: 'Build a multi-step order workflow',
        description: 'Persist state transitions so work can resume after a restart.',
        command: 'gpp run examples/workflow.gpp -- seed',
        experimental: true,
        files: [{ name: 'examples/workflow.gpp', source: workflow }],
      },
      {
        id: 'scheduled-work',
        title: 'Run scheduled cleanup or reports',
        description: 'Schedule recurring work and stop it gracefully with the server.',
        command: 'gpp run examples/cron.gpp',
        files: [{ name: 'examples/cron.gpp', source: cron }],
      },
      {
        id: 'cache',
        title: 'Cache expensive results',
        description: 'Cache typed values with expiration, capacity bounds, and error handling.',
        command: 'gpp run examples/cache.gpp',
        experimental: true,
        files: [{ name: 'examples/cache.gpp', source: cache }],
      },
    ],
  },
  {
    title: 'Language patterns',
    recipes: [
      {
        id: 'classes',
        title: 'Model a domain with classes',
        description: 'Keep behavior with state and control how objects are constructed.',
        command: 'gpp run examples/classes.gpp',
        files: [{ name: 'examples/classes.gpp', source: classes }],
      },
      {
        id: 'enums',
        title: 'Represent a process with enums',
        description: 'Model named states and let switches cover every case.',
        command: 'gpp run examples/enums.gpp',
        files: [{ name: 'examples/enums.gpp', source: enums }],
      },
      {
        id: 'collections',
        title: 'Transform collections',
        description: 'Map, filter, sort, and zip typed slices without index loops.',
        command: 'gpp run examples/slices.gpp',
        files: [{ name: 'examples/slices.gpp', source: slices }],
      },
      {
        id: 'exceptions',
        title: 'Handle errors where you can recover',
        description: 'Let errors propagate, then recover with typed catches and finally.',
        command: 'gpp run examples/exceptions.gpp',
        files: [{ name: 'examples/exceptions.gpp', source: exceptions }],
      },
      {
        id: 'fallbacks',
        title: 'Provide fallbacks for failed operations',
        description: 'Use lazy fallbacks when calls return errors, including multiple results.',
        command: 'gpp run examples/multi_error_fallback.gpp',
        files: [{ name: 'examples/multi_error_fallback.gpp', source: fallback }],
      },
      {
        id: 'optional-data',
        title: 'Work safely with optional data',
        description: 'Read nullable class values and initialize defaults only when needed.',
        command: 'gpp run examples/safe_access.gpp',
        files: [{ name: 'examples/safe_access.gpp', source: safeAccess }],
      },
      {
        id: 'regular-expressions',
        title: 'Match text with regular expressions',
        description: 'Validate and extract structured text with regex cases and captures.',
        command: 'gpp run examples/regexp.gpp',
        files: [{ name: 'examples/regexp.gpp', source: regexp }],
      },
      {
        id: 'generics',
        title: 'Write reusable generic code',
        description: 'Define containers and helpers that preserve types through calls.',
        command: 'gpp run examples/generics.gpp',
        files: [{ name: 'examples/generics.gpp', source: generics }],
      },
      {
        id: 'metadata',
        title: 'Add metadata to models and routes',
        description: 'Use annotations and introspection in models and HTTP handlers.',
        command: 'gpp run examples/annotations.gpp',
        files: [{ name: 'examples/annotations.gpp', source: annotations }],
      },
      {
        id: 'serialization',
        title: 'Serialize application data',
        description: 'Generate JSON, YAML, and GOB support from annotated classes.',
        command: 'gpp run examples/serialization.gpp',
        files: [{ name: 'examples/serialization.gpp', source: serialization }],
      },
    ],
  },
]

const props = defineProps({
  initialTopic: { type: String, default: '' },
  startHere: { type: Boolean, default: false },
})
const recipes = groups.flatMap(group => group.recipes.map(recipe => ({ ...recipe, group: group.title })))
const initialExampleLoader = props.initialTopic
  ? exampleMarkdownLoaders[`../examples-source/${props.initialTopic}.md`]
  : null
const initialRecipe = recipes.find(recipe => recipe.id === props.initialTopic)
const selectedId = ref(initialRecipe?.id ?? '')
const selectedFileIndex = ref(0)
const selectedExampleSlug = ref(initialExampleLoader ? props.initialTopic : '')
const selectedExampleLoading = ref(Boolean(initialExampleLoader))
const selectedExampleFiles = ref([])
const selectedExampleFileIndex = ref(0)
const moreExampleGroups = parseExampleGroups(examplesIndex)
const selectedExampleCommand = ref('')
const copiedCommand = ref('')
const selectedExampleEntry = computed(() => moreExampleGroups
  .flatMap(group => group.examples)
  .find(example => example.slug === selectedExampleSlug.value))
const selectedRecipe = computed(() => recipes.find(recipe => recipe.id === selectedId.value) ?? recipes[0])
const selectedFile = computed(() => selectedExampleSlug.value
  ? selectedExampleFiles.value[selectedExampleFileIndex.value]
  : selectedRecipe.value.files[selectedFileIndex.value] ?? selectedRecipe.value.files[0])
const highlightedSource = ref('')
const recipeMenu = ref(null)
const recipeMenuScrollKey = 'gpp-examples-menu-scroll'
let highlighter

function saveRecipeMenuScroll() {
  if (recipeMenu.value) {
    sessionStorage.setItem(recipeMenuScrollKey, String(recipeMenu.value.scrollTop))
  }
}

function restoreRecipeMenuScroll() {
  const savedScroll = sessionStorage.getItem(recipeMenuScrollKey)
  if (savedScroll === null || !recipeMenu.value) return false

  const scrollTop = Number(savedScroll)
  if (!Number.isFinite(scrollTop)) return false

  recipeMenu.value.scrollTop = scrollTop
  return true
}

async function scrollActiveChoiceIntoView() {
  await nextTick()
  const menu = recipeMenu.value
  const activeChoice = menu?.querySelector('.recipe-choice.active')
  if (!menu || !activeChoice) return

  const menuBounds = menu.getBoundingClientRect()
  const choiceBounds = activeChoice.getBoundingClientRect()
  if (choiceBounds.top < menuBounds.top) {
    menu.scrollTop -= menuBounds.top - choiceBounds.top
  } else {
    const bottomGap = Math.min(96, menu.clientHeight * 0.25)
    const preferredBottom = menuBounds.bottom - bottomGap
    if (choiceBounds.bottom > preferredBottom) {
      menu.scrollTop += choiceBounds.bottom - preferredBottom
    }
  }
}

async function copyCommand(command) {
  try {
    await navigator.clipboard.writeText(command)
    copiedCommand.value = command
    window.setTimeout(() => {
      if (copiedCommand.value === command) copiedCommand.value = ''
    }, 1600)
  } catch (error) {
    console.warn('Could not copy the example command.', error)
  }
}

function highlightSelectedFile() {
  if (!highlighter || !selectedFile.value) {
    highlightedSource.value = ''
    return
  }

  const extension = selectedFile.value.name.split('.').pop()?.toLowerCase()
  const lang = ({ gpp: 'go', go: 'go', html: 'html', tpl: 'html', css: 'css', md: 'markdown', sql: 'sql' })[extension] ?? 'text'
  highlightedSource.value = highlighter.codeToHtml(selectedFile.value.source, {
    lang,
    themes: { light: 'github-light', dark: 'github-dark' },
    defaultColor: false,
  })
}

onMounted(async () => {
  if (!restoreRecipeMenuScroll()) scrollActiveChoiceIntoView()
  if (initialExampleLoader) loadExample(props.initialTopic)

  try {
    const { createHighlighter } = await import('shiki')
    highlighter = await createHighlighter({
      themes: ['github-light', 'github-dark'],
      langs: ['go', 'html', 'css', 'markdown', 'sql'],
    })
    highlightSelectedFile()
  } catch (error) {
    console.warn('Could not apply syntax highlighting to cookbook examples.', error)
  }
})

watch(selectedFile, highlightSelectedFile)

watch(selectedId, () => {
  selectedFileIndex.value = 0
})

watch(selectedExampleFileIndex, highlightSelectedFile)
watch([selectedExampleSlug, selectedId], scrollActiveChoiceIntoView)

async function loadExample(slug) {
  selectedExampleSlug.value = slug
  selectedExampleFiles.value = []
  selectedExampleFileIndex.value = 0
  selectedExampleLoading.value = true
  selectedExampleCommand.value = ''

  const loadMarkdown = exampleMarkdownLoaders[`../examples-source/${slug}.md`]
  if (!loadMarkdown) {
    selectedExampleLoading.value = false
    return
  }

  try {
    const markdown = await loadMarkdown()
    if (selectedExampleSlug.value === slug) {
      selectedExampleFiles.value = parseExampleFiles(markdown)
      selectedExampleCommand.value = parseRunCommand(markdown)
      selectedExampleLoading.value = false
    }
  } catch (error) {
    console.error(`Could not load example ${slug}.`, error)
    if (selectedExampleSlug.value === slug) selectedExampleLoading.value = false
  }
}

function parseExampleGroups(source) {
  const result = []
  let current

  for (const line of source.split('\n')) {
    if (line.startsWith('## ')) {
      current = { title: line.slice(3), examples: [] }
      result.push(current)
      continue
    }

    const match = line.match(/^- \[(.+?)\]\((\/examples\/[^)]+)\)(?: — (.*))?$/)
    if (current && match) {
      const slug = match[2].split('/').pop()

      current.examples.push({
        title: match[1].replaceAll('`', ''),
        link: match[2],
        slug,
        summary: (match[3] ?? '').replaceAll('`', '')
      })
    }
  }

  return result
}

function parseRunCommand(markdown) {
  return markdown.match(/Run it from the repository root:\s*\n+```(?:\w+)?\n([\s\S]*?)\n```/)?.[1].trim() ?? ''
}

function parseExampleFiles(markdown) {
  const lines = markdown.split('\n')
  const files = []

  for (let index = 0; index < lines.length; index++) {
    const heading = lines[index].match(/^## `(.+)`$/)
    if (!heading) continue

    const fence = lines[index + 2]?.match(/^(`{3,})(\w*)\s*$/)
    if (!fence) continue

    const source = []
    index += 3
    while (index < lines.length) {
      const possibleFence = lines[index].match(/^(`+)\s*$/)?.[1]
      if (possibleFence && possibleFence.length >= fence[1].length) break
      source.push(lines[index])
      index++
    }

    files.push({
      name: heading[1],
      source: `${source.join('\n')}\n`,
      language: fence[2],
    })
  }

  return files
}
</script>

<template>
  <main class="cookbook-page">
    <div class="cookbook-browser">
      <nav ref="recipeMenu" class="recipe-menu" aria-label="Examples" @scroll.passive="saveRecipeMenuScroll">
        <a
          class="recipe-choice"
          href="/examples/"
          :class="{ active: props.startHere }"
          :aria-current="props.startHere ? 'page' : undefined"
        >Start here</a>
        <section class="recipe-group more-examples">
          <section
            v-for="group in moreExampleGroups"
            :key="group.title"
            class="example-menu-group"
          >
            <h2>{{ group.title }}</h2>
            <a
              v-for="example in group.examples"
              :key="example.link"
              :href="`/examples/${example.slug}`"
              class="recipe-choice"
              :class="{ active: selectedExampleSlug === example.slug || selectedId === example.slug }"
              :aria-current="selectedExampleSlug === example.slug || selectedId === example.slug ? 'page' : undefined"
            >{{ example.title }}</a>
          </section>
        </section>
      </nav>

      <section class="recipe-view">
        <template v-if="props.startHere">
          <header class="recipe-heading">
            <div class="recipe-title-row">
              <h2>Run GPP examples</h2>
            </div>
            <p>Download the examples, run them from a GPP checkout, or choose one from the menu to browse its complete source.</p>
          </header>
          <div class="recipe-example-scroll">
            <div class="vp-doc recipe-example-document">
              <h2>Download the examples</h2>
              <p><a href="/gpp-examples.zip">Download all examples as a ZIP archive</a></p>
              <p>The archive includes the <code>examples/</code> folder and its supporting files. After extracting it, run an example from the directory containing that folder:</p>
              <pre><code>unzip gpp-examples.zip<br>gpp run examples/hello.gpp</code></pre>

              <h2>Run from a repository checkout</h2>
              <p>Clone the GPP repository, enter its directory, and run an example:</p>
              <pre><code>git clone https://github.com/telgatech/gpp.git<br>cd gpp<br>gpp run examples/hello.gpp</code></pre>
              <p>Replace <code>hello.gpp</code> with another example file in <code>examples/</code>. Each example page shows its run command and includes the source files it needs.</p>

            </div>
          </div>
        </template>
        <template v-else>
          <header v-if="selectedExampleSlug" class="recipe-heading" aria-live="polite">
            <div class="recipe-title-row">
              <h2>{{ selectedExampleEntry?.title }}</h2>
            </div>
            <p>{{ selectedExampleEntry?.summary }}</p>
            <p v-if="selectedExampleCommand" class="recipe-run-label">Run this example from the repository root:</p>
            <div v-if="selectedExampleCommand" class="recipe-command-block">
              <code>{{ selectedExampleCommand }}</code>
              <button type="button" :aria-label="copiedCommand === selectedExampleCommand ? 'Copied command' : 'Copy run command'" :title="copiedCommand === selectedExampleCommand ? 'Copied' : 'Copy run command'" @click="copyCommand(selectedExampleCommand)">
                <span aria-hidden="true" class="recipe-copy-icon" :class="{ copied: copiedCommand === selectedExampleCommand }"></span>
              </button>
            </div>
          </header>
          <div v-if="selectedExampleSlug" class="recipe-editor">
            <p v-if="selectedExampleLoading" role="status">Loading example…</p>
            <div v-else-if="selectedExampleFiles.length" class="recipe-source-editor">
              <div class="recipe-file-tabs" role="group" aria-label="Example source files">
                <button
                  v-for="(file, index) in selectedExampleFiles"
                  :key="file.name"
                  type="button"
                  :aria-pressed="selectedExampleFileIndex === index"
                  :class="{ active: selectedExampleFileIndex === index }"
                  :title="file.name"
                  @click="selectedExampleFileIndex = index"
                >{{ file.name.split('/').pop() }}</button>
              </div>
              <div
                v-if="highlightedSource"
                :key="selectedFile.name"
                class="recipe-highlight"
                v-html="highlightedSource"
              ></div>
              <pre v-else :key="selectedFile.name"><code>{{ selectedFile.source }}</code></pre>
            </div>
            <p v-else role="status">No source files found for this example.</p>
          </div>
          <template v-else>
            <header class="recipe-heading" aria-live="polite">
              <div class="recipe-title-row">
                <h2>{{ selectedRecipe.title }}</h2>
                <span v-if="selectedRecipe.experimental" class="recipe-badge">Experimental</span>
              </div>
              <p>{{ selectedRecipe.description }}</p>
              <p class="recipe-run-label">Run this example from the repository root:</p>
              <div class="recipe-command-block">
                <code>{{ selectedRecipe.command }}</code>
                <button type="button" :aria-label="copiedCommand === selectedRecipe.command ? 'Copied command' : 'Copy run command'" :title="copiedCommand === selectedRecipe.command ? 'Copied' : 'Copy run command'" @click="copyCommand(selectedRecipe.command)">
                  <span aria-hidden="true" class="recipe-copy-icon" :class="{ copied: copiedCommand === selectedRecipe.command }"></span>
                </button>
              </div>
            </header>

            <div class="recipe-editor">
              <div class="recipe-file-tabs" role="group" aria-label="Example source files">
                <button
                  v-for="(file, index) in selectedRecipe.files"
                  :key="file.name"
                  type="button"
                  :aria-pressed="selectedFileIndex === index"
                  :class="{ active: selectedFileIndex === index }"
                  :title="file.name"
                  @click="selectedFileIndex = index"
                >{{ file.name.split('/').pop() }}</button>
              </div>
              <div
                v-if="highlightedSource"
                :key="selectedFile.name"
                class="recipe-highlight"
                v-html="highlightedSource"
              ></div>
              <pre v-else :key="selectedFile.name"><code>{{ selectedFile.source }}</code></pre>
            </div>
          </template>
        </template>
      </section>
    </div>
  </main>
</template>

<style scoped>
:global(.VPDoc:has(.cookbook-page)) {
  padding: 0 !important;
}

:global(.VPDoc:has(.cookbook-page) .container) {
  max-width: none !important;
}

:global(.VPDoc:has(.cookbook-page) .content) {
  max-width: none !important;
  width: 100%;
  margin: 0;
  padding: 0 !important;
}

:global(.VPDoc:has(.cookbook-page) .content-container) {
  width: 100%;
  max-width: none !important;
  margin: 0;
}

.cookbook-page {
  display: flex;
  width: 100%;
  height: calc(100vh - var(--vp-nav-height) - var(--vp-layout-top-height, 0px));
  min-height: 0;
  flex-direction: column;
  margin: 0;
  padding: 0;
}

.recipe-heading h2 {
  margin: 0;
  border: 0;
  color: var(--vp-c-text-1);
  letter-spacing: -0.03em;
}

.recipe-title-row {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
}

.recipe-heading > p {
  margin: 10px 0 0;
  color: var(--vp-c-text-2);
  line-height: 1.65;
}

.cookbook-browser {
  min-height: 0;
  flex: 1;
  display: grid;
  grid-template-columns: var(--vp-sidebar-width, 272px) minmax(0, 1fr);
  align-items: stretch;
  gap: 0;
}

.recipe-menu {
  min-height: 0;
  height: 100%;
  overflow-y: auto;
  padding: 10px 24px 96px;
  border: 0;
  border-right: 1px solid var(--vp-c-divider);
  border-radius: 0;
  background: var(--vp-c-bg-soft);
}

.recipe-group {
  width: calc(100% - 16px);
  padding-bottom: 24px;
}

.recipe-group + .recipe-group {
  margin-top: 0;
  padding-top: 10px;
  border-top: 1px solid var(--vp-c-divider);
}

.recipe-group h2 {
  margin: 0;
  padding: 4px 0;
  border: 0;
  color: var(--vp-c-text-1);
  font-size: 0.875rem;
  font-weight: 700;
  line-height: 24px;
}

.example-menu-group {
  margin-top: 10px;
}

.example-menu-group h2 {
  margin: 0;
  padding: 4px 0;
  border: 0;
  color: var(--vp-c-text-1);
  font-size: 14px;
  font-weight: 700;
  line-height: 24px;
}

.recipe-choice {
  display: flex;
  width: calc(100% + 16px);
  align-items: flex-start;
  justify-content: space-between;
  gap: 8px;
  margin-inline: -8px;
  padding: 4px 8px;
  border: 0;
  border-radius: 7px;
  background: transparent;
  color: var(--vp-c-text-2);
  cursor: pointer;
  font: inherit;
  font-size: 0.875rem;
  font-weight: 500;
  line-height: 24px;
  text-align: left;
}

a.recipe-choice {
  text-decoration: none;
}

.recipe-choice:hover {
  background: var(--vp-c-bg-mute);
}

.recipe-choice.active {
  background: var(--vp-c-brand-soft);
  color: var(--vp-c-brand-1);
  font-weight: 650;
}

.recipe-choice:focus-visible {
  outline: 2px solid var(--vp-c-brand-1);
  outline-offset: 1px;
}

.recipe-badge {
  flex: 0 0 auto;
  margin-left: auto;
  padding: 3px 6px;
  border: 1px solid color-mix(in srgb, var(--vp-c-warning-1, #a16207) 30%, transparent);
  border-radius: 999px;
  background: color-mix(in srgb, var(--vp-c-warning-1, #a16207) 10%, transparent);
  color: var(--vp-c-warning-1, #a16207);
  font-size: 0.6rem;
  font-weight: 700;
  letter-spacing: 0.05em;
  line-height: 1;
  text-transform: uppercase;
}

.recipe-view {
  min-width: 0;
  min-height: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border: 0;
  border-radius: 0;
  background: var(--vp-c-bg);
}

.recipe-example-scroll {
  min-width: 0;
  min-height: 0;
  flex: 1;
  overflow: auto;
  padding: 18px clamp(20px, 3vw, 40px) 48px;
}

.recipe-example-document {
  max-width: 1000px;
  margin: 0 auto;
}

.recipe-heading {
  flex: 0 0 auto;
  margin: 0;
  padding: 0 22px 14px;
  border-bottom: 1px solid var(--vp-c-divider);
}

.recipe-heading h2 {
  font-size: clamp(1.5rem, 3vw, 2rem);
  line-height: 1.2;
}

.recipe-run-label {
  margin: 10px 0 0 !important;
  font-size: 0.8rem;
}

.recipe-command-block {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  margin-top: 8px;
  padding: 8px 12px;
  border-radius: 8px;
  background: var(--vp-c-bg-soft);
  color: var(--vp-c-text-1);
  font-family: var(--vp-font-family-mono);
  font-size: 0.84rem;
}

.recipe-command-block code {
  min-width: 0;
  padding: 0;
  border: 0;
  background: transparent;
  color: inherit;
  overflow-wrap: anywhere;
  white-space: pre-wrap;
}

.recipe-command-block button {
  flex: 0 0 auto;
  display: grid;
  width: 28px;
  height: 28px;
  place-items: center;
  padding: 0;
  border: 1px solid var(--vp-c-divider);
  border-radius: 5px;
  background: var(--vp-c-bg);
  color: var(--vp-c-text-2);
  cursor: pointer;
  font-family: var(--vp-font-family-base);
  font-size: 0.72rem;
}

.recipe-copy-icon {
  display: block;
  width: 16px;
  height: 16px;
  background-color: currentColor;
  -webkit-mask: var(--vp-icon-copy) center / contain no-repeat;
  mask: var(--vp-icon-copy) center / contain no-repeat;
}

.recipe-copy-icon.copied {
  -webkit-mask-image: var(--vp-icon-copied);
  mask-image: var(--vp-icon-copied);
}

.recipe-command-block button:hover {
  border-color: var(--vp-c-brand-1);
  color: var(--vp-c-brand-1);
}

.recipe-command-block button:focus-visible {
  outline: 2px solid var(--vp-c-brand-1);
  outline-offset: 2px;
}

.recipe-editor {
  min-height: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
}

.recipe-source-editor {
  min-height: 0;
  flex: 1;
  display: flex;
  flex-direction: column;
}

.recipe-file-tabs {
  display: flex;
  flex: 0 0 auto;
  gap: 2px;
  overflow-x: auto;
  padding: 8px 12px 0;
  border-bottom: 1px solid var(--vp-c-divider);
  background: var(--vp-c-bg-soft);
}

.recipe-file-tabs button {
  flex: 0 0 auto;
  padding: 8px 12px;
  border: 0;
  border-bottom: 2px solid transparent;
  background: transparent;
  color: var(--vp-c-text-2);
  cursor: pointer;
  font-family: var(--vp-font-family-mono);
  font-size: 0.76rem;
}

.recipe-file-tabs button:hover {
  color: var(--vp-c-text-1);
}

.recipe-file-tabs button.active {
  border-bottom-color: var(--vp-c-brand-1);
  color: var(--vp-c-text-1);
}

.recipe-file-tabs button:focus-visible {
  outline: 2px solid var(--vp-c-brand-1);
  outline-offset: -2px;
}

.recipe-editor pre {
  min-height: 0;
  flex: 1;
  overflow: auto;
  margin: 0;
  padding: 18px 20px;
  background: var(--vp-c-bg-soft);
  color: var(--vp-c-text-1);
  font-size: 0.82rem;
  line-height: 1.55;
  tab-size: 4;
}

.recipe-highlight {
  min-height: 0;
  flex: 1;
  overflow: auto;
}

.recipe-highlight :deep(.shiki) {
  box-sizing: border-box;
  min-height: 100%;
  width: 100%;
  overflow: auto;
  margin: 0;
  padding: 18px 20px;
  background: var(--vp-c-bg-soft) !important;
  color: var(--vp-c-text-1);
  font-size: 0.82rem;
  line-height: 1.55;
  tab-size: 4;
}

.recipe-highlight :deep(.shiki span) {
  color: var(--shiki-light);
}

:global(.dark .recipe-highlight .shiki span) {
  color: var(--shiki-dark);
}

.recipe-editor code {
  font-family: var(--vp-font-family-mono);
}

@media (max-width: 960px) {
  .recipe-heading {
    padding: 0 16px 12px;
  }
}

@media (max-width: 720px) {
  .cookbook-page {
    height: calc(100vh - var(--vp-nav-height) - var(--vp-layout-top-height, 0px));
    min-height: 0;
    padding: 0;
  }

  .cookbook-browser {
    flex: 1;
    grid-template-columns: minmax(0, 1fr);
    grid-template-rows: minmax(0, 30%) minmax(0, 1fr);
  }

  .recipe-menu {
    height: 100%;
    border-right: 0;
    border-bottom: 1px solid var(--vp-c-divider);
  }

  .recipe-choice {
    font-size: 0.84rem;
  }

  .recipe-view {
    height: 100%;
    min-height: 0;
  }

  .recipe-heading {
    padding: 0 14px 10px;
  }

  .recipe-editor pre {
    padding: 14px;
    font-size: 0.75rem;
  }
}
</style>
