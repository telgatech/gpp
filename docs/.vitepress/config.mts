import { defineConfig } from 'vitepress'
import { readFileSync, readdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const banner = 'https://gpp.telga.in/banner.png'
const title = 'Go, reimagined.'
const homeDescription = "An expressive programming language built for developer productivity, with full access to Go's standard library and package ecosystem."
const siteDescription = homeDescription

const guideSidebar = [
  {
    text: 'Start here',
    items: [
      { text: 'Installation', link: '/guide/installation' },
      { text: 'Tooling', link: '/guide/tooling' }
    ]
  },
  {
    text: 'Language',
    items: [
      { text: 'Classes', link: '/guide/classes' },
      { text: 'Polymorphism', link: '/guide/polymorphism' },
      { text: 'Overloading', link: '/guide/overloading' },
      { text: 'Class composition', link: '/guide/class-composition' },
      { text: 'Exception handling', link: '/guide/exceptions' },
      { text: 'Extension methods', link: '/guide/extensions' },
      { text: 'Static methods', link: '/guide/static-methods' },
      { text: 'Named arguments and defaults', link: '/guide/named-arguments' },
      { text: 'Anonymous structs', link: '/guide/structs' },
      { text: 'Enums', link: '/guide/enums' },
      { text: 'String interpolation', link: '/guide/interpolation' },
      { text: 'Lambdas', link: '/guide/lambdas' },
      { text: 'Regular expressions', link: '/guide/regular-expressions' },
      { text: 'Safe access', link: '/guide/safe-access' },
      { text: 'Lazy error fallback', link: '/guide/error-fallback' },
      { text: 'Conditional expressions', link: '/guide/conditional-expressions' },
      { text: 'Operators', link: '/guide/operators' },
      { text: 'Annotations and introspection', link: '/guide/annotations' },
      { text: 'Serialization', link: '/guide/serialization' }
    ]
  },
  {
    text: 'Standard Library',
    items: [
      { text: 'Typed templates', link: '/guide/templates' },
      { text: 'Embedded assets', link: '/guide/embedded-assets' },
      { text: 'HTTP servers and routes', link: '/guide/http' },
      { text: 'Typed SQL queries', link: '/guide/sql' },
      { text: 'ORM models', link: '/guide/orm' },
      { text: 'Suite-based tests', link: '/guide/testing' },
      { text: 'External template reloads', link: '/guide/template-reload' }
    ]
  },
  {
    text: 'Applications',
    items: [
      { text: 'OpenAPI, Swagger, and OAuth', link: '/guide/api-documentation' },
      { text: 'Program exit hook', link: '/guide/at-exit' }
    ]
  },
  {
    text: 'Tooling',
    items: [
      { text: 'Go compatibility', link: '/guide/packages' },
      { text: 'Go and GPP interop', link: '/guide/interop' },
      { text: 'Project CLI', link: '/guide/project-cli' },
      { text: 'Formatter', link: '/guide/formatter' },
      { text: 'Source documentation', link: '/guide/source-docs' },
      { text: 'Language server', link: '/guide/language-server' }
    ]
  }
]

const librarySidebar = [
  {
    text: 'Built-in library',
    items: [
      { text: 'Overview', link: '/library' },
      { text: 'Prelude (implicit)', link: '/library/prelude' },
      { text: 'gpp/csv', link: '/library/csv' },
      { text: 'gpp/cron', link: '/library/cron' },
      { text: 'gpp/sql', link: '/library/sql' },
      { text: 'gpp/orm', link: '/library/orm' },
      {
        text: 'gpp/http',
        link: '/library/http',
        items: [
          { text: 'Markdown blog', link: '/library/http/markdown-blog' },
          { text: 'OpenAPI and Swagger UI', link: '/library/http/openapi-swagger' },
          { text: 'OAuth and OIDC', link: '/library/http/oauth-oidc' }
        ]
      },
      {
        text: 'gpp/exp',
        link: '/library/exp',
        items: [
          { text: 'cache', link: '/library/exp-cache' },
          { text: 'http', link: '/library/exp-http' },
          { text: 'queue', link: '/library/exp-queue' },
          { text: 'workflow', link: '/library/exp-workflow' }
        ]
      },
      {
        text: 'gpp/encoding',
        items: [
          { text: 'Overview', link: '/library/encoding/' },
          { text: 'JSON', link: '/library/encoding/json' },
          { text: 'YAML', link: '/library/encoding/yaml' },
          { text: 'GOB', link: '/library/encoding/gob' }
        ]
      },
      { text: 'gpp/tpl', link: '/library/templates' },
      { text: 'gpp/test', link: '/library/testing' }
    ]
  }
]

const examplesIndex = readFileSync(fileURLToPath(new URL('./examples-source/index.md', import.meta.url)), 'utf8')
const exampleGroups = parseExampleGroups(examplesIndex)

function parseExampleGroups(source: string) {
  const result: { title: string; examples: { title: string; link: string }[] }[] = []
  let current: { title: string; examples: { title: string; link: string }[] } | undefined

  for (const line of source.split('\n')) {
    if (line.startsWith('## ')) {
      current = { title: line.slice(3), examples: [] }
      result.push(current)
      continue
    }

    const match = line.match(/^- \[(.+?)\]\((\/examples\/[^)]+)\)/)
    if (current && match) {
      current.examples.push({ title: match[1].replaceAll('`', ''), link: match[2] })
    }
  }

  return result
}

const examplesSidebar = [
  {
    text: 'Examples',
    items: [
      { text: 'Start here', link: '/examples/' },
    ]
  },
  ...exampleGroups.map((group) => ({
    text: group.title,
    items: group.examples.map((example) => ({ text: example.title, link: example.link }))
  }))
]

const specificationsIndex = readFileSync(fileURLToPath(new URL('../reference/specifications.md', import.meta.url)), 'utf8')
const referenceGroups = parseSpecificationGroups(specificationsIndex)
const indexedSpecificationLinks = new Set(referenceGroups.flatMap((group) => group.specifications.map((specification) => specification.link)))
const specificationsDirectory = fileURLToPath(new URL('../reference/specifications', import.meta.url))
const additionalSpecifications = readdirSync(specificationsDirectory)
  .filter((filename) => filename.endsWith('.md'))
  .sort()
  .map((filename) => {
    const link = `/reference/specifications/${filename.replace(/\.md$/, '')}`
    const source = readFileSync(fileURLToPath(new URL(`../reference/specifications/${filename}`, import.meta.url)), 'utf8')
    const heading = source.match(/^#\s+(.+)$/m)?.[1] ?? filename.replace(/\.md$/, '')
    const title = heading.replace(/^GPP\s+/, '').replace(/\s+Specification$/, '')
    return { title, link }
  })
  .filter((specification) => !indexedSpecificationLinks.has(specification.link))

function parseSpecificationGroups(source: string) {
  const result: { title: string; specifications: { title: string; link: string }[] }[] = []
  let current: { title: string; specifications: { title: string; link: string }[] } | undefined

  for (const line of source.split('\n')) {
    if (line.startsWith('## ')) {
      current = { title: line.slice(3), specifications: [] }
      result.push(current)
      continue
    }

    const match = line.match(/^- \[(.+?)\]\((\.\/[^)]+)\)/)
    if (current && match) {
      const path = match[2].replace(/^\.\//, '').replace(/\.md$/, '')
      current.specifications.push({ title: match[1], link: `/reference/${path}` })
    }
  }

  return result
}

const referenceSidebar = [
  {
    text: 'Reference',
    items: [
      { text: 'Overview', link: '/reference/' },
      { text: 'Specifications', link: '/reference/specifications' },
      { text: 'Compiler architecture', link: '/reference/compiler-architecture' }
    ]
  },
  ...referenceGroups.map((group) => ({
    text: group.title,
    items: group.specifications.map((specification) => ({
      text: specification.title,
      link: specification.link
    }))
  })),
  ...(additionalSpecifications.length > 0
    ? [{
        text: 'Additional specifications',
        items: additionalSpecifications.map((specification) => ({
          text: specification.title,
          link: specification.link
        }))
      }]
    : [])
]

export default defineConfig({
  lang: 'en-US',
  title,
  description: siteDescription,
  base: '/',
  cleanUrls: true,
  lastUpdated: false,
  ignoreDeadLinks: true,
  markdown: {
    languageAlias: { gpp: 'go' }
  },
  head: [
    ['link', { rel: 'icon', type: 'image/png', href: '/favicon.png' }],
    [
      'script',
      {
        type: 'module',
        src: 'https://static.cloudflareinsights.com/beacon.min.js',
        'data-cf-beacon': '{"token":"e077fd4b577243b9a7c9fdeed275427d"}'
      }
    ]
  ],
  transformHead({ pageData }) {
    const relativePath = pageData.relativePath
      .replace(/(^|\/)index\.md$/, '$1')
      .replace(/\.md$/, '')
    const redirectPath = relativePath.startsWith('learn/')
      ? relativePath.replace(/^learn\//, 'guide/')
      : undefined
    const pageUrl = new URL(redirectPath ?? relativePath, 'https://gpp.telga.in/').href
    const pageTitle = redirectPath
      ? 'Guide | GPP'
      : relativePath ? (pageData.title ? `${pageData.title} | GPP` : title) : title
    const description = relativePath
      ? pageData.description || siteDescription
      : homeDescription
    const imageUrl = banner

    return [
      ...(redirectPath
        ? [['meta', { 'http-equiv': 'refresh', content: `0;url=${pageUrl}` }], ['link', { rel: 'canonical', href: pageUrl }]]
        : []),
      ['meta', { property: 'og:type', content: 'website' }],
      ['meta', { property: 'og:site_name', content: 'GPP' }],
      ['meta', { property: 'og:title', content: pageTitle }],
      ['meta', { property: 'og:description', content: description }],
      ['meta', { property: 'og:url', content: pageUrl }],
      ['meta', { property: 'og:image', content: imageUrl }],
      ['meta', { property: 'og:image:alt', content: "Go, reimagined. An expressive programming language built for developer productivity, with full access to Go's standard library and package ecosystem." }],
      ['meta', { property: 'og:image:width', content: '1731' }],
      ['meta', { property: 'og:image:height', content: '909' }],
      ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
      ['meta', { name: 'twitter:title', content: pageTitle }],
      ['meta', { name: 'twitter:description', content: description }],
      ['meta', { name: 'twitter:image', content: imageUrl }],
      ['meta', { name: 'twitter:image:alt', content: "Go, reimagined. An expressive programming language built for developer productivity, with full access to Go's standard library and package ecosystem." }]
    ]
  },
  themeConfig: {
    aside: false,
    docFooter: {
      prev: false,
      next: false
    },
    logo: {
      src: '/logo.png',
      alt: 'GPP logo'
    },
    siteTitle: false,
    nav: [
      {
        text: 'Guide',
        link: '/guide/',
        activeMatch: '^/guide/',
        items: [
          { text: 'Installation', link: '/guide/installation' },
          { text: 'Feature guides', link: '/guide/guides' },
          { text: 'Tooling', link: '/guide/tooling' }
        ]
      },
      {
        text: 'Examples',
        link: '/examples/',
        activeMatch: '^/examples/'
      },
      { text: 'Library', link: '/library/', activeMatch: '^/library/' },
      {
        text: 'More',
        activeMatch: '^/reference/',
        items: [
          { text: 'Reference', link: '/reference/' },
          { text: 'Changelog', link: 'https://github.com/telgatech/gpp/blob/main/CHANGELOG.md' },
          { text: 'About', link: '/about' }
        ]
      }
    ],
    sidebar: {
      '/library/': librarySidebar,
      '/guide/': guideSidebar,
      '/examples/': examplesSidebar,
      '/reference/': referenceSidebar
    },
    outline: 'deep',
    socialLinks: [
      { icon: 'github', link: 'https://github.com/telgatech/gpp' }
    ],
    search: {
      provider: 'local',
      options: {
        _render(src, env, md) {
          const html = md.render(src, env)
          if (env.frontmatter?.search === false) return ''
          if (!env.relativePath.startsWith('examples/')) return html

          const title = env.frontmatter?.title
          if (typeof title !== 'string') return html

          // Example pages render through a Vue component, so index their frontmatter title explicitly.
          return `${md.render(`# ${title}`)}${html}`
        },
        miniSearch: {
          options: {
            tokenize: (text: string) => text.match(/\?\?|[\p{L}\p{N}_]+/gu) ?? []
          },
          _splitIntoSections(file: string, html: string) {
            const pathParts = file.replaceAll('\\', '/').split('/')
            const sectionName = pathParts.find((part) => ['examples', 'guide', 'library', 'reference'].includes(part))
            const area = ({
              examples: 'Examples',
              guide: 'Guide',
              library: 'Library',
              reference: 'Reference'
            } as Record<string, string>)[sectionName ?? '']
            const sections = html.split(/<h(\d*).*?>(.*?<a.*? href="#.*?".*?>.*?<\/a>)<\/h\1>/gi)
            sections.shift()

            const results: { anchor: string; titles: string[]; text: string }[] = []
            let parentTitles: string[] = []
            for (let index = 0; index < sections.length; index += 3) {
              const level = Number.parseInt(sections[index], 10) - 1
              const heading = sections[index + 1]
              const headingContent = heading.match(/(.*?)<a.*? href="#(.*?)".*?>.*?<\/a>/i)
              const title = (headingContent?.[1] ?? '').replace(/<[^>]*>/g, '').trim()
              const anchor = headingContent?.[2] ?? ''
              const text = (sections[index + 2] ?? '').replace(/<[^>]*>/g, '')
              if (!title || !text) continue

              let titles = parentTitles.slice(0, level)
              titles[level] = title
              titles = titles.filter(Boolean)
              if (area && titles[0] !== area) titles.unshift(area)
              results.push({ anchor, titles, text })

              if (level === 0) parentTitles = [title]
              else parentTitles[level] = title
            }
            return results
          },
          searchOptions: {
            filter: (result: { id: string }) => {
              const selectedArea = (globalThis as typeof globalThis & { __gppSearchArea?: string }).__gppSearchArea ?? 'all'
              if (selectedArea === 'all') return true

              const section = result.id.split('#')[0].split('/').filter(Boolean)[0]
              return section === selectedArea
            },
            boostDocument: (documentId: string) => {
              const path = documentId.split('#')[0]
              // Apply large tier gaps so section priority dominates text relevance.
              if (path.startsWith('/examples/')) return 1_000_000_000_000
              if (path.startsWith('/guide/')) return 1_000_000_000
              if (path.startsWith('/library/')) return 1_000_000
              if (path.startsWith('/reference/')) return 1_000
              return 1
            }
          }
        }
      }
    },
  }
})
