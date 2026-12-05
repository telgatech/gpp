import { defineConfig } from 'vitepress'
import { readFileSync, readdirSync } from 'node:fs'
import { fileURLToPath } from 'node:url'

const banner = 'https://gpp.telga.in/banner.png'
const title = 'Write less. Do more.'
const homeDescription = 'A superset of Go that helps you get more done and ship faster.'
const siteDescription = 'A superset of Go with modern language features including classes, inheritance, generics, function overloading, named arguments, exceptions, extension methods, annotations, records, enums and more!'

const learnSidebar = [
  {
    text: 'Start here',
    items: [
      { text: 'Installation', link: '/learn/installation' },
      { text: 'Tooling', link: '/learn/tooling' }
    ]
  },
  {
    text: 'Language',
    items: [
      { text: 'Classes', link: '/learn/classes' },
      { text: 'Polymorphism', link: '/learn/polymorphism' },
      { text: 'Overloading', link: '/learn/overloading' },
      { text: 'Multiple inheritance', link: '/learn/multiple-inheritance' },
      { text: 'Exception handling', link: '/learn/exceptions' },
      { text: 'Extension methods', link: '/learn/extensions' },
      { text: 'Static methods', link: '/learn/static-methods' },
      { text: 'Named arguments and defaults', link: '/learn/named-arguments' },
      { text: 'Anonymous structs', link: '/learn/structs' },
      { text: 'Enums', link: '/learn/enums' },
      { text: 'String interpolation', link: '/learn/interpolation' },
      { text: 'Lambdas', link: '/learn/lambdas' },
      { text: 'Regular expressions', link: '/learn/regular-expressions' },
      { text: 'Safe access', link: '/learn/safe-access' },
      { text: 'Lazy error fallback', link: '/learn/error-fallback' },
      { text: 'Conditional expressions', link: '/learn/conditional-expressions' },
      { text: 'Operators', link: '/learn/operators' },
      { text: 'Annotations and introspection', link: '/learn/annotations' }
    ]
  },
  {
    text: 'Build applications',
    items: [
      { text: 'Serialization', link: '/learn/serialization' },
      { text: 'Typed templates', link: '/learn/templates' },
      { text: 'Embedded assets', link: '/learn/embedded-assets' },
      { text: 'HTTP servers and routes', link: '/learn/http' },
      { text: 'OpenAPI, Swagger, and OAuth', link: '/learn/api-documentation' },
      { text: 'Typed SQL queries', link: '/learn/sql' },
      { text: 'ORM models', link: '/learn/orm' },
      { text: 'Suite-based tests', link: '/learn/testing' },
      { text: 'External template reloads', link: '/learn/template-reload' },
      { text: 'Program exit hook', link: '/learn/at-exit' }
    ]
  },
  {
    text: 'Go and tooling',
    items: [
      { text: 'Go compatibility', link: '/learn/packages' },
      { text: 'Go and GPP interop', link: '/learn/interop' },
      { text: 'Project CLI', link: '/learn/project-cli' },
      { text: 'Formatter', link: '/learn/formatter' },
      { text: 'Source documentation', link: '/learn/source-docs' },
      { text: 'Language server', link: '/learn/language-server' }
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
          { text: 'Markdown blog', link: '/library/http#markdown-blog' },
          { text: 'OpenAPI and Swagger UI', link: '/library/http#openapi-and-swagger-ui' },
          { text: 'OAuth and OIDC', link: '/library/http#oauth-and-oidc' }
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

const examplesIndex = readFileSync(fileURLToPath(new URL('../build/examples/index.md', import.meta.url)), 'utf8')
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

    const match = line.match(/^- \[(.+?)\]\((\/build\/[^)]+)\)/)
    if (current && match) {
      current.examples.push({ title: match[1].replaceAll('`', ''), link: match[2] })
    }
  }

  return result
}

const buildSidebar = [
  {
    text: 'Build with GPP',
    items: [
      { text: 'Cookbook', link: '/build/' }
    ]
  },
  {
    text: 'More examples',
    collapsed: true,
    items: [
      { text: 'All runnable examples', link: '/build/examples/' },
      ...exampleGroups.map((group) => ({
        text: group.title,
        collapsed: true,
        items: group.examples.map((example) => ({ text: example.title, link: example.link }))
      }))
    ]
  }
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
    const pageUrl = new URL(relativePath, 'https://gpp.telga.in/').href
    const pageTitle = relativePath ? (pageData.title ? `${pageData.title} | GPP` : title) : title
    const description = relativePath
      ? pageData.description || siteDescription
      : homeDescription
    const imageUrl = banner

    return [
      ['meta', { property: 'og:type', content: 'website' }],
      ['meta', { property: 'og:site_name', content: 'GPP' }],
      ['meta', { property: 'og:title', content: pageTitle }],
      ['meta', { property: 'og:description', content: description }],
      ['meta', { property: 'og:url', content: pageUrl }],
      ['meta', { property: 'og:image', content: imageUrl }],
      ['meta', { property: 'og:image:alt', content: 'Write less. Do more. A superset of Go that helps you get more done and ship faster.' }],
      ['meta', { property: 'og:image:width', content: '1731' }],
      ['meta', { property: 'og:image:height', content: '909' }],
      ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
      ['meta', { name: 'twitter:title', content: pageTitle }],
      ['meta', { name: 'twitter:description', content: description }],
      ['meta', { name: 'twitter:image', content: imageUrl }],
      ['meta', { name: 'twitter:image:alt', content: 'Write less. Do more. A superset of Go that helps you get more done and ship faster.' }]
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
        text: 'Learn',
        link: '/learn/',
        activeMatch: '^/learn/',
        items: [
          { text: 'Installation', link: '/learn/installation' },
          { text: 'Feature guides', link: '/learn/guides' },
          { text: 'Tooling', link: '/learn/tooling' }
        ]
      },
      {
        text: 'Build',
        link: '/build/',
        activeMatch: '^/build/',
        items: [
          { text: 'More examples', link: '/build/examples/' }
        ]
      },
      { text: 'Library', link: '/library/' },
      {
        text: 'Reference',
        link: '/reference/specifications',
        activeMatch: '^/reference/',
        items: [
          { text: 'Specifications', link: '/reference/specifications' },
          { text: 'Compiler architecture', link: '/reference/compiler-architecture' }
        ]
      },
      {
        text: 'More',
        items: [
          { text: 'Changelog', link: 'https://github.com/telgatech/gpp/blob/main/CHANGELOG.md' },
          { text: 'About', link: '/about' }
        ]
      }
    ],
    sidebar: {
      '/library/': librarySidebar,
      '/learn/': learnSidebar,
      '/build/': buildSidebar,
      '/build/examples/': buildSidebar,
      '/reference/': referenceSidebar
    },
    outline: 'deep',
    socialLinks: [
      { icon: 'github', link: 'https://github.com/telgatech/gpp' }
    ],
    search: {
      provider: 'local',
      options: {
        miniSearch: {
          options: {
            tokenize: (text: string) => text.match(/\?\?|[\p{L}\p{N}_]+/gu) ?? []
          }
        }
      }
    },
  }
})
