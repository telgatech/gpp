import { mkdir, readFile, readdir, rm, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const sourceDir = path.join(root, 'examples')
const destinationDir = path.join(root, 'docs', '.vitepress', 'examples-source')

const readme = await readFile(path.join(sourceDir, 'README.md'), 'utf8')
const descriptions = new Map()
let currentDescription = ''
let currentName = ''
for (const line of readme.split('\n')) {
  const match = line.match(/^- `([^`]+)` — (.*)$/)
  if (match) {
    if (currentName) descriptions.set(currentName, currentDescription.trim())
    currentName = match[1]
    currentDescription = match[2]
  } else if (currentName && /^\s{2,}\S/.test(line)) {
    currentDescription += ` ${line.trim()}`
  } else if (line.trim() && currentName) {
    descriptions.set(currentName, currentDescription.trim())
    currentName = ''
    currentDescription = ''
  }
}
if (currentName) descriptions.set(currentName, currentDescription.trim())

const companionFiles = new Map([
  ['foo.gpp', ['foo.bar.gpp']],
  ['embed.gpp', ['embed_assets/index.html', 'embed_schema.sql']],
  ['tpl.gpp', ['tpl_external.gpp.tpl']],
])

const exampleTitles = new Map([
  ['accounts.gpp', 'User accounts'],
  ['annotation_inheritance.gpp', 'Annotation inheritance'],
  ['annotations.gpp', 'Annotations'],
  ['assignments.gpp', 'Compound assignments'],
  ['cache.gpp', 'Typed cache'],
  ['classes.gpp', 'Classes and inheritance'],
  ['composition_conflicts.gpp', 'Resolve composition conflicts'],
  ['constructors.gpp', 'Constructors'],
  ['containers.gpp', 'Generic containers'],
  ['cron.gpp', 'Scheduled jobs'],
  ['csv.gpp', 'CSV parsing'],
  ['embed.gpp', 'Embedded assets'],
  ['enums.gpp', 'Enums'],
  ['exceptions.gpp', 'Exception handling'],
  ['expr_catch.gpp', 'Catch errors in expressions'],
  ['extension_methods.gpp', 'Extension methods'],
  ['foo.gpp', 'Import a dotted GPP package'],
  ['generics.gpp', 'Generics'],
  ['hello.gpp', 'Hello, GPP'],
  ['html_template.gpp', 'HTML templates'],
  ['http_basic.gpp', 'HTTP server'],
  ['http.gpp', 'Advanced HTTP server'],
  ['imports.gpp', 'Go imports'],
  ['inheritance.gpp', 'Class composition'],
  ['init_constructors.gpp', 'Constructor overloading'],
  ['interfaces.gpp', 'Interfaces'],
  ['introspection.gpp', 'Annotation introspection'],
  ['lambdas.gpp', 'Lambdas'],
  ['multi_error_fallback.gpp', 'Error fallback with multiple results'],
  ['multi_extension.gpp', 'Multi-type extension methods'],
  ['oauth.gpp', 'OAuth and OIDC'],
  ['operators.gpp', 'Operators'],
  ['or_assignment.gpp', 'Conditional defaults'],
  ['orm.gpp', 'ORM models'],
  ['overloading.gpp', 'Function and method overloading'],
  ['polymorphism.gpp', 'Polymorphism'],
  ['prelude.gpp', 'GPP prelude'],
  ['queue.gpp', 'Durable work queue'],
  ['regexp.gpp', 'Regular expressions'],
  ['safe_access.gpp', 'Safe access'],
  ['serialization.gpp', 'Serialization'],
  ['slices.gpp', 'Slices and arrays'],
  ['sql.gpp', 'Typed SQL queries'],
  ['sse.gpp', 'Server-sent events'],
  ['static_methods.gpp', 'Static methods'],
  ['string_interpolation.gpp', 'String interpolation'],
  ['structs.gpp', 'Structs'],
  ['testing.gpp', 'Suite-based tests'],
  ['todo-app.gpp', 'Todo application'],
  ['tpl.gpp', 'Typed templates'],
  ['workflow.gpp', 'Durable workflows'],
])

const cookbookRecipeTopics = new Map([
  ['typed-resultsets', 'Strongly typed result sets'],
  ['user-accounts', 'Add user accounts'],
  ['markdown-blog', 'Add a Markdown blog'],
  ['go-interop', 'Use Go and GPP together'],
  ['durable-jobs', 'Process durable background jobs'],
  ['workflow', 'Build a multi-step order workflow'],
  ['scheduled-work', 'Run scheduled cleanup or reports'],
  ['cache', 'Cache expensive results'],
  ['classes', 'Model a domain with classes'],
  ['enums', 'Represent a process with enums'],
  ['exceptions', 'Handle errors where you can recover'],
  ['fallbacks', 'Provide fallbacks for failed operations'],
  ['optional-data', 'Work safely with optional data'],
  ['regular-expressions', 'Match text with regular expressions'],
  ['generics', 'Write reusable generic code'],
  ['metadata', 'Add metadata to models and routes'],
  ['serialization', 'Serialize application data'],
])

function slug(value) {
  return value.toLowerCase().replace(/[^a-z0-9]+/g, '-').replace(/^-|-$/g, '')
}

function titleFromFile(file) {
  return file
    .replace(/\.gpp$/, '')
    .replace(/[._-]+/g, ' ')
    .replace(/\b\w/g, (letter) => letter.toUpperCase())
}

function codeFence(source, language) {
  const ticks = Math.max(3, ...[...source.matchAll(/^(`{3,})/gm)].map((match) => match[1].length + 1))
  const fence = '`'.repeat(ticks)
  return `${fence}${language}\n${source.replace(/\n?$/, '\n')}${fence}`
}

function languageFor(file) {
  if (file.endsWith('.sql')) return 'sql'
  if (file.endsWith('.html')) return 'html'
  return 'go'
}

async function writeExamplePage({ name, title, summary, command, files, notes = [] }) {
  const pageSlug = slug(name)
  let page = `# ${title}\n\n${summary}\n\nRun it from the repository root:\n\n\`\`\`bash\n${command}\n\`\`\`\n`
  for (const note of notes) page += `\n${note}\n`
  for (const relativeFile of files) {
    const source = await readFile(path.join(sourceDir, relativeFile), 'utf8')
    page += `\n## \`${relativeFile}\`\n\n${codeFence(source, languageFor(relativeFile))}\n`
  }
  await writeFile(path.join(destinationDir, `${pageSlug}.md`), page)
  return { slug: pageSlug, title, summary }
}

async function writeCookbookTopicPage(topic, title) {
  const page = [
    '---',
    `title: ${JSON.stringify(title)}`,
    'sidebar: false',
    'aside: false',
    '---',
    '',
    '<script setup>',
    "import Cookbook from '../.vitepress/theme/Cookbook.vue'",
    '</script>',
    '',
    `<Cookbook initial-topic="${topic}" />`,
    '',
  ].join('\n')
  await writeFile(path.join(root, 'docs', 'examples', `${topic}.md`), page)
}

async function clearCookbookTopicPages() {
  const examplesDir = path.join(root, 'docs', 'examples')
  for (const name of await readdir(examplesDir)) {
    if (!name.endsWith('.md') || name === 'index.md') continue
    const page = await readFile(path.join(examplesDir, name), 'utf8')
    if (page.includes('<Cookbook initial-topic=')) await rm(path.join(examplesDir, name))
  }
}

await rm(destinationDir, { recursive: true, force: true })
await mkdir(destinationDir, { recursive: true })

const entries = []
const rootFiles = (await readdir(sourceDir))
  .filter((name) => name.endsWith('.gpp') && name !== 'main.gpp' && name !== 'foo.bar.gpp')
  .sort((left, right) => left.localeCompare(right))

for (const file of rootFiles) {
  const relatedFiles = [file, ...(companionFiles.get(file) ?? [])]
  const extra = companionFiles.get(file) ?? []
  const relatedDescription = extra.length
    ? ` The page also includes its companion resource files: ${extra.map((name) => `\`${name}\``).join(', ')}.`
    : ''
  const title = exampleTitles.get(file) ?? titleFromFile(file)
  const summary = descriptions.get(file) ?? `A runnable GPP example named ${title}.`
  const notes = file === 'serialization.gpp'
    ? ['The YAML portion requires `gopkg.in/yaml.v3`; run `go get gopkg.in/yaml.v3` in the generated module before running the example.']
    : []
  const command = file === 'foo.gpp'
    ? 'gpp run examples/foo.gpp examples/foo.bar.gpp'
    : file === 'testing.gpp'
      ? 'gpp test examples/testing.gpp'
      : `gpp run examples/${file}`
  entries.push(await writeExamplePage({
    name: file,
    title,
    summary: `${summary}${relatedDescription}`,
    command,
    files: relatedFiles,
    notes,
  }))
}

entries.push(await writeExamplePage({
  name: 'packages',
  title: 'Dotted packages',
  summary: 'A two-file example of logical dotted packages and a qualified cross-package class constructor.',
  command: 'gpp examples/packages/people.gpp examples/packages/main.gpp\n(cd .gpp && go run .)',
  files: ['packages/people.gpp', 'packages/main.gpp'],
  notes: ['Pass `-module` if the example imports a generated package under a different module path.'],
}))

async function listProjectFiles(directory, relative = '') {
  const entries = await readdir(path.join(sourceDir, directory, relative), { withFileTypes: true })
  const files = []
  for (const entry of entries) {
    if (entry.name.startsWith('.') || entry.name === 'README.md') continue
    const child = path.join(relative, entry.name)
    if (entry.isDirectory()) files.push(...await listProjectFiles(directory, child))
    else files.push(`${directory}/${child}`)
  }
  return files.sort((left, right) => left.localeCompare(right))
}

for (const project of ['go_project', 'go_from_gpp', 'go_imports_gpp']) {
  const directory = `interop/${project}`
  const files = project === 'go_project'
    ? await listProjectFiles(directory)
    : (await readdir(path.join(sourceDir, directory)))
      .filter((name) => !name.startsWith('.'))
      .sort((left, right) => left.localeCompare(right))
      .map((name) => `${directory}/${name}`)
  const command = project === 'go_from_gpp'
    ? `# Runs main.gpp with native.go compiled alongside it.\ngpp run examples/interop/${project}`
    : project === 'go_imports_gpp'
      ? `# Compiles greeting.gpp, then runs the Go main.go entry point.\ngpp run examples/interop/${project}`
      : 'cd examples/interop/go_project\ngo test ./...\ngpp test ./...\ngo build -o /tmp/go-project ./cmd/shop\ngpp build -o /tmp/gpp-go-project ./cmd/shop\ngo run ./cmd/shop\ngpp run ./cmd/shop'
  const summary = project === 'go_from_gpp'
    ? 'Call native Go functions from GPP and catch a Go error as a GPP exception.'
    : project === 'go_imports_gpp'
      ? 'Import a GPP package from Go, use its Greeting class, and handle returned errors in Go.'
      : 'A Go-only reference project for checking that gpp build handles an existing multi-package Go project unchanged, with matching build, run, and test commands through Go and GPP.'
  entries.push(await writeExamplePage({
    name: directory,
    title: project === 'go_project' ? 'Build a Go-only project with GPP' : project === 'go_from_gpp' ? 'GPP calling Go' : 'Go importing GPP',
    summary,
    command,
    files,
  }))
}

const entrySlugs = new Set(entries.map((entry) => entry.slug))
for (const [slug, title] of cookbookRecipeTopics) {
  if (!entrySlugs.has(slug)) entries.push({ slug, title, summary: `${title}.` })
}

let index = `# Runnable examples\n\nThe example pages show complete source files and the command to run each example from a repository checkout.\n\n`
const sections = [
  // Keep the same topic groups used by the Guide sidebar, then order examples within each group.
  {
    title: 'Language',
    slugs: [
      'hello-gpp', 'structs-gpp', 'classes-gpp', 'constructors-gpp', 'slices-gpp',
      'assignments-gpp', 'or-assignment-gpp', 'operators-gpp', 'string-interpolation-gpp',
      'enums-gpp', 'interfaces-gpp',
      'classes', 'enums',
      'safe-access-gpp', 'exceptions-gpp', 'expr-catch-gpp', 'multi-error-fallback-gpp',
      'optional-data', 'exceptions', 'fallbacks',
      'regexp-gpp', 'extension-methods-gpp', 'generics-gpp', 'lambdas-gpp',
      'regular-expressions', 'generics',
      'overloading-gpp', 'inheritance-gpp', 'composition-conflicts-gpp', 'init-constructors-gpp', 'polymorphism-gpp',
      'multi-extension-gpp', 'static-methods-gpp', 'annotations-gpp', 'introspection-gpp',
      'annotation-inheritance-gpp', 'metadata', 'serialization',
    ],
  },
  {
    title: 'Standard Library',
    slugs: [
      'http-basic-gpp', 'http-gpp',
      'prelude-gpp', 'csv-gpp', 'embed-gpp', 'html-template-gpp', 'tpl-gpp', 'sql-gpp',
      'typed-resultsets', 'containers-gpp', 'cache-gpp', 'cache', 'cron-gpp', 'scheduled-work',
      'queue-gpp', 'sse-gpp', 'serialization-gpp', 'orm-gpp', 'testing-gpp',
    ],
  },
  {
    title: 'Applications',
    slugs: [
      'markdown-blog', 'oauth-gpp', 'workflow-gpp', 'workflow', 'durable-jobs',
      'accounts-gpp', 'user-accounts', 'todo-app-gpp',
    ],
  },
  {
    title: 'Tooling',
    slugs: [
      'imports-gpp', 'foo-gpp', 'packages', 'interop-go-project', 'interop-go-from-gpp', 'interop-go-imports-gpp', 'go-interop',
    ],
  },
]
const entriesBySlug = new Map(entries.map((entry) => [entry.slug, entry]))
const groupedSlugs = new Set()
for (const section of sections) {
  index += `## ${section.title}\n\n`
  for (const slug of section.slugs) {
    const entry = entriesBySlug.get(slug)
    if (!entry) throw new Error(`Example ${slug} is missing from the generated entries`)
    if (groupedSlugs.has(slug)) throw new Error(`Example ${slug} appears in multiple index sections`)
    groupedSlugs.add(slug)
    index += `- [${entry.title}](/examples/${entry.slug}) — ${entry.summary}\n`
  }
}
const ungrouped = entries
  .filter((entry) => !groupedSlugs.has(entry.slug))
  .sort((left, right) => left.title.localeCompare(right.title))
if (ungrouped.length > 0) {
  index += '\n## Additional examples\n\n'
  for (const entry of ungrouped) {
    index += `- [${entry.title}](/examples/${entry.slug}) — ${entry.summary}\n`
  }
}
await clearCookbookTopicPages()
for (const entry of entries) await writeCookbookTopicPage(entry.slug, entry.title)
for (const [topic, title] of cookbookRecipeTopics) {
  if (!entrySlugs.has(topic)) await writeCookbookTopicPage(topic, title)
}
await writeFile(path.join(destinationDir, 'index.md'), index)

console.log(`Generated documentation for ${entries.length} examples`)
