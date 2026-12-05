<script setup>
import { computed, onMounted, ref, shallowRef, watch } from 'vue'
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
import http from '../../../examples/http.gpp?raw'
import operators from '../../../examples/operators.gpp?raw'
import queue from '../../../examples/queue.gpp?raw'
import regexp from '../../../examples/regexp.gpp?raw'
import safeAccess from '../../../examples/safe_access.gpp?raw'
import serialization from '../../../examples/serialization.gpp?raw'
import slices from '../../../examples/slices.gpp?raw'
import sqlExample from '../../../examples/sql.gpp?raw'
import todoApp from '../../../examples/todo-app.gpp?raw'
import workflow from '../../../examples/workflow.gpp?raw'
import examplesIndex from '../../build/examples/index.md?raw'

const examplePageLoaders = import.meta.glob('../../build/examples/*.md')

const groups = [
  {
    title: 'Build an app',
    recipes: [
      {
        id: 'http-server',
        title: 'Build an HTTP server',
        description: 'A server with routes, templates, and lifecycle hooks.',
        command: 'gpp run examples/http.gpp',
        files: [{ name: 'examples/http.gpp', source: http }],
      },
      {
        id: 'todo-application',
        title: 'Build a todo application',
        description: 'A server-rendered todo app with a JSON API, SQLite persistence, and scheduled cleanup.',
        command: 'gpp run examples/todo-app.gpp',
        files: [{ name: 'examples/todo-app.gpp', source: todoApp }],
      },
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
})
const recipes = groups.flatMap(group => group.recipes.map(recipe => ({ ...recipe, group: group.title })))
const initialExampleLoader = props.initialTopic
  ? examplePageLoaders[`../../build/examples/${props.initialTopic}.md`]
  : null
const initialRecipe = recipes.find(recipe => recipe.id === props.initialTopic)
const selectedId = ref(initialRecipe?.id ?? recipes[0]?.id ?? '')
const selectedFileIndex = ref(0)
const selectedExampleSlug = ref(initialExampleLoader ? props.initialTopic : '')
const selectedExampleComponent = shallowRef(null)
const selectedExampleLoading = ref(Boolean(initialExampleLoader))
const moreExampleGroups = parseExampleGroups(examplesIndex)
const selectedRecipe = computed(() => recipes.find(recipe => recipe.id === selectedId.value) ?? recipes[0])
const selectedFile = computed(() => selectedRecipe.value.files[selectedFileIndex.value] ?? selectedRecipe.value.files[0])
const highlightedSource = ref('')
let highlighter

function highlightSelectedFile() {
  if (!highlighter) return

  const extension = selectedFile.value.name.split('.').pop()?.toLowerCase()
  const lang = ({ gpp: 'go', go: 'go', html: 'html', css: 'css', md: 'markdown' })[extension] ?? 'text'
  highlightedSource.value = highlighter.codeToHtml(selectedFile.value.source, {
    lang,
    themes: { light: 'github-light', dark: 'github-dark' },
    defaultColor: false,
  })
}

onMounted(async () => {
  if (initialExampleLoader) loadExample(props.initialTopic)

  try {
    const { createHighlighter } = await import('shiki')
    highlighter = await createHighlighter({
      themes: ['github-light', 'github-dark'],
      langs: ['go', 'html', 'css', 'markdown'],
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

async function loadExample(slug) {
  selectedExampleSlug.value = slug
  selectedExampleComponent.value = null
  selectedExampleLoading.value = true

  const loadPage = examplePageLoaders[`../../build/examples/${slug}.md`]
  if (!loadPage) {
    selectedExampleLoading.value = false
    return
  }

  try {
    const page = await loadPage()
    if (selectedExampleSlug.value === slug) {
      selectedExampleComponent.value = page.default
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

    const match = line.match(/^- \[(.+?)\]\((\/build\/[^)]+)\)/)
    if (current && match) {
      const slug = match[2].split('/').pop()
      if (slug === 'todo-app-gpp') continue

      current.examples.push({
        title: match[1].replaceAll('`', ''),
        link: match[2],
        slug
      })
    }
  }

  return result
}
</script>

<template>
  <main class="cookbook-page">
    <div class="cookbook-browser">
      <nav class="recipe-menu" aria-label="Cookbook recipes">
        <section v-for="group in groups" :key="group.title" class="recipe-group">
          <h2>{{ group.title }}</h2>
          <a
            v-for="recipe in group.recipes"
            :key="recipe.id"
            :href="`/build/${recipe.id}`"
            class="recipe-choice"
            :class="{ active: selectedId === recipe.id && !selectedExampleSlug }"
            :aria-current="selectedId === recipe.id && !selectedExampleSlug ? 'page' : undefined"
          >
            <span>{{ recipe.title }}</span>
          </a>
        </section>
        <section class="recipe-group more-examples">
          <h2>More examples</h2>
          <div v-for="group in moreExampleGroups" :key="group.title" class="more-example-group">
            <h3>{{ group.title }}</h3>
            <a
              v-for="example in group.examples"
              :key="example.link"
              :href="`/build/${example.slug}`"
              class="recipe-choice"
              :class="{ active: selectedExampleSlug === example.slug }"
              :aria-current="selectedExampleSlug === example.slug ? 'page' : undefined"
            >{{ example.title }}</a>
          </div>
        </section>
      </nav>

      <section class="recipe-view">
        <div v-if="selectedExampleSlug" class="recipe-example-scroll">
          <div class="vp-doc recipe-example-document">
            <p v-if="selectedExampleLoading" role="status">Loading example…</p>
            <component v-else-if="selectedExampleComponent" :is="selectedExampleComponent" />
          </div>
        </div>
        <template v-else>
          <header class="recipe-heading" aria-live="polite">
            <div class="recipe-title-row">
              <h2>{{ selectedRecipe.title }}</h2>
              <span v-if="selectedRecipe.experimental" class="recipe-badge">Experimental</span>
            </div>
            <p>{{ selectedRecipe.description }}</p>
            <p class="recipe-command">Run: <code>{{ selectedRecipe.command }}</code></p>
          </header>

          <div class="recipe-editor">
            <div class="recipe-file-tabs" role="group" aria-label="Recipe source files">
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

.more-example-group {
  margin-top: 10px;
}

.more-example-group h3 {
  margin: 8px 0 4px;
  color: var(--vp-c-text-3);
  font-size: 0.72rem;
  font-weight: 700;
  line-height: 20px;
  text-transform: uppercase;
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

.recipe-command {
  overflow-wrap: anywhere;
  font-size: 0.84rem;
}

.recipe-editor {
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
