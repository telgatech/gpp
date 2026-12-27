import { execFileSync } from 'node:child_process'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { readFileSync } from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { createMarkdownRenderer } from 'vitepress'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const tempDir = await mkdtemp(path.join(os.tmpdir(), 'gpp-library-api-'))
const executable = path.join(tempDir, process.platform === 'win32' ? 'gpp.exe' : 'gpp')
const startMarker = '<!-- generated-library-api:start -->'
const endMarker = '<!-- generated-library-api:end -->'
const markdown = await createMarkdownRenderer(path.join(root, 'docs'))

const packages = [
  { importPath: 'gpp/prelude', page: 'docs/library/prelude.md', title: 'Prelude (implicit)' },
  { importPath: 'gpp/container', page: 'docs/library/containers.md', title: 'gpp/container' },
  { importPath: 'gpp/cron', page: 'docs/library/cron.md', title: 'gpp/cron' },
  { importPath: 'gpp/csv', page: 'docs/library/csv.md', title: 'gpp/csv' },
  { importPath: 'gpp/encoding', page: 'docs/library/encoding/index.md', title: 'gpp/encoding' },
  { importPath: 'gpp/exp/cache', page: 'docs/library/exp-cache.md', title: 'gpp/exp/cache' },
  { importPath: 'gpp/exp/http', page: 'docs/library/exp-http.md', title: 'gpp/exp/http' },
  { importPath: 'gpp/exp/queue', page: 'docs/library/exp-queue.md', title: 'gpp/exp/queue' },
  { importPath: 'gpp/exp/workflow', page: 'docs/library/exp-workflow.md', title: 'gpp/exp/workflow' },
  {
    importPath: 'gpp/http',
    page: 'docs/library/http/index.md',
    title: 'gpp/http',
    featurePages: [
      {
        page: 'docs/library/http/markdown-blog.md',
        sourceFiles: ['blog.gpp']
      },
      {
        page: 'docs/library/http/openapi-swagger.md',
        sourceFiles: ['openapi.gpp'],
        symbols: ['OpenAPI', 'Swagger', 'Summary', 'Description', 'Tags', 'RequestBody', 'ResponseBody']
      },
      {
        page: 'docs/library/http/oauth-oidc.md',
        sourceFiles: ['oauth.gpp'],
        symbols: ['OAuth']
      }
    ]
  },
  { importPath: 'gpp/orm', page: 'docs/library/orm.md', title: 'gpp/orm' },
  { importPath: 'gpp/sql', page: 'docs/library/sql.md', title: 'gpp/sql' },
  { importPath: 'gpp/std', page: 'docs/library/std.md', title: 'gpp/std' },
  { importPath: 'gpp/test', page: 'docs/library/testing.md', title: 'gpp/test' },
  { importPath: 'gpp/tpl', page: 'docs/library/templates.md', title: 'gpp/tpl' }
]

function isExported(name) {
  return /^\p{Lu}/u.test(name)
}

function escapeMarkdown(source) {
  let fenced = false
  let fenceChar = ''
  return source
    .split('\n')
    .map((line) => {
      const fence = line.match(/^\s*(`{3,}|~{3,})/)
      if (fence) {
        if (!fenced) {
          fenced = true
          fenceChar = fence[1][0]
        } else if (fence[1][0] === fenceChar) {
          fenced = false
          fenceChar = ''
        }
        return line
      }
      if (fenced) return line

      return line
        .replaceAll('<', '&lt;')
        .replaceAll('{{', '&#123;&#123;')
        .replaceAll('}}', '&#125;&#125;')
    })
    .join('\n')
}

function renderDescription(doc) {
  return doc?.trim() ? `${escapeMarkdown(doc.trim())}\n\n` : ''
}

function renderSignature(symbol, fallback) {
  let signature = symbol.signature || symbol.source || fallback
  if (symbol.kind === 'annotation') signature = signature.replace(/\s+on\s*$/, '')
  return signature ? `\n\`\`\`gpp\n${signature.trim()}\n\`\`\`\n` : ''
}

function renderHeading(symbol, duplicateNames) {
  if (symbol.kind === 'extension') {
    return (symbol.signature || symbol.name).replace(/^extension func\s+/, '')
  }
  if (duplicateNames > 1 && (symbol.kind === 'function' || symbol.kind === 'value')) {
    return symbol.signature || symbol.name
  }
  return symbol.name
}

function sourceLink(importPath, symbol) {
  if (!symbol.sourceFile) return ''
  const sourcePath = importPath === 'gpp/prelude'
    ? `compiler/${symbol.sourceFile}`
    : `compiler/stdlib/${importPath}/${symbol.sourceFile}`
  const line = symbol.sourceLine > 0 ? `#L${symbol.sourceLine}` : ''
  return `[${symbol.sourceFile}${symbol.sourceLine > 0 ? `:${symbol.sourceLine}` : ''}](https://github.com/telgatech/gpp/blob/main/${sourcePath}${line})`
}

function completeClassSignature(symbol, importPath) {
  if (symbol.kind !== 'class' || symbol.signature?.includes('[') || !symbol.sourceFile) return symbol
  const sourcePath = importPath === 'gpp/prelude'
    ? path.join(root, 'compiler', symbol.sourceFile)
    : path.join(root, 'compiler', 'stdlib', importPath, symbol.sourceFile)
  const line = readFileSync(sourcePath, 'utf8').split(/\r?\n/)[symbol.sourceLine - 1] ?? ''
  const match = line.match(new RegExp(`^\\s*class\\s+${symbol.name}(\\[[^\\]]+\\])?`))
  return match?.[1] ? { ...symbol, signature: `class ${symbol.name}${match[1]}` } : symbol
}

function receiverBase(parent = '') {
  const receiver = parent.trim().replace(/^\*+/, '').replace(/\[[^\]]*\]/g, '')
  return receiver.split('.').at(-1) ?? receiver
}

function extensionReceiver(symbol) {
  const signature = symbol.signature || symbol.source || ''
  const prefix = 'extension func '
  if (!signature.startsWith(prefix)) return ''
  const parameterStart = signature.indexOf('(')
  const separator = signature.lastIndexOf('.', parameterStart < 0 ? signature.length : parameterStart)
  return separator < prefix.length ? '' : signature.slice(prefix.length, separator).trim()
}

function extensionHeader(symbol, importPath) {
  if (symbol.sourceFile && symbol.sourceLine > 0) {
    const sourcePath = importPath === 'gpp/prelude'
      ? path.join(root, 'compiler', symbol.sourceFile)
      : path.join(root, 'compiler', 'stdlib', importPath, symbol.sourceFile)
    const lines = readFileSync(sourcePath, 'utf8').split(/\r?\n/)
    for (let index = Math.min(symbol.sourceLine - 1, lines.length - 1); index >= 0; index--) {
      const match = lines[index].match(/^\s*(extend\s+.+?)\s*\{\s*$/)
      if (match) return match[1].trim()
    }
  }
  const receiver = extensionReceiver(symbol)
  return receiver ? `extend ${receiver}` : 'extend (unknown type)'
}

function renderTableCell(value) {
  return escapeMarkdown(String(value ?? '')).replaceAll('|', '\\|').replaceAll('\n', ' ')
}

function formatLongSignature(signature, maxWidth = 92) {
  if (signature.length <= maxWidth) return signature

  const open = signature.indexOf('(')
  if (open < 0) return signature
  let close = -1
  let depth = 0
  let quote = ''
  let escaped = false
  for (let index = open; index < signature.length; index++) {
    const char = signature[index]
    if (quote) {
      if (escaped) escaped = false
      else if (char === '\\') escaped = true
      else if (char === quote) quote = ''
      continue
    }
    if (char === '"' || char === "'" || char === '`') {
      quote = char
      continue
    }
    if (char === '(') depth++
    if (char === ')' && --depth === 0) {
      close = index
      break
    }
  }
  if (close < 0) return signature

  const params = []
  let start = open + 1
  let parens = 0
  let brackets = 0
  let braces = 0
  quote = ''
  escaped = false
  for (let index = start; index < close; index++) {
    const char = signature[index]
    if (quote) {
      if (escaped) escaped = false
      else if (char === '\\') escaped = true
      else if (char === quote) quote = ''
      continue
    }
    if (char === '"' || char === "'" || char === '`') {
      quote = char
      continue
    }
    if (char === '(') parens++
    else if (char === ')') parens--
    else if (char === '[') brackets++
    else if (char === ']') brackets--
    else if (char === '{') braces++
    else if (char === '}') braces--
    else if (char === ',' && parens === 0 && brackets === 0 && braces === 0) {
      params.push(signature.slice(start, index).trim())
      start = index + 1
    }
  }
  const finalParam = signature.slice(start, close).trim()
  if (finalParam) params.push(finalParam)
  if (params.length < 2) return signature

  const prefix = signature.slice(0, open + 1)
  const suffix = signature.slice(close)
  const lines = []
  let line = ''
  for (const param of params) {
    const candidate = line ? `${line}, ${param}` : param
    if (line && prefix.length + candidate.length + 4 > maxWidth) {
      lines.push(`${line},`)
      line = param
    } else {
      line = candidate
    }
  }
  if (line) lines.push(line)
  return `${prefix}\n${lines.map((item) => `    ${item}`).join('\n')}\n${suffix}`
}

function formatEntrySignature(method) {
  let sourceSignature = method.signature || method.source || `${method.kind} ${method.name}`
  if (method.kind === 'annotation') sourceSignature = sourceSignature.replace(/\s+on\s*$/, '')
  if (method.kind === 'extension') {
    const receiver = extensionReceiver(method)
    if (receiver) sourceSignature = sourceSignature.replace(`extension func ${receiver}.`, 'func ')
  }
  if (method.kind === 'method') sourceSignature = sourceSignature.replace(/^func\s+\([^)]*\)\s+/, 'func ')
  if (method.kind === 'type' && (method.methods ?? []).length > 0) {
    sourceSignature = sourceSignature.replace(/\s+interface\s*\{[\s\S]*\}\s*$/, ' interface')
  }
  const signature = ['function', 'extension', 'method', 'annotation'].includes(method.kind)
    ? formatLongSignature(sourceSignature)
    : sourceSignature
  return signature
    .split('\n')
    .map(escapeMarkdown)
    .join('<br>&nbsp;&nbsp;')
}

function renderDescriptionBlock(symbol, className) {
  if (!symbol.doc?.trim()) return ''
  return `<div class="${className}">\n${markdown.render(escapeMarkdown(symbol.doc.trim()))}</div>\n`
}

function renderSignatureEntry(method) {
  const signatureMarkup = formatEntrySignature(method)
  const description = renderDescriptionBlock(method, 'api-signature-description')
  return `<div class="api-signature-entry">\n<p class="api-signature"><code>${signatureMarkup}</code></p>\n${description}</div>\n\n`
}

function normalizedMethodSignature(method) {
  return (method.signature || '').replace(/^func\s+\([^)]*\)\s+/, 'func ')
}

function renderDeclarationCard(symbol, memberSymbol = symbol, extraClass = '') {
  const signatureMarkup = formatEntrySignature(symbol)
  const description = renderDescriptionBlock(symbol, 'api-declaration-description')
  const memberSource = renderMembers(memberSymbol)
  const members = memberSource.trim() ? markdown.render(memberSource) : ''
  const cardClass = ['api-declaration-card', extraClass].filter(Boolean).join(' ')
  return `<div class="${cardClass}">\n<div class="api-declaration-header">\n<p class="api-signature"><code>${signatureMarkup}</code></p>\n${description}</div>\n${members ? `<div class="api-declaration-members">\n${members}</div>\n` : ''}</div>\n\n`
}

function renderExtensionCard(receiver, methods) {
  const unique = new Map()
  for (const method of methods) {
    const key = `${method.name}:${formatEntrySignature(method)}`
    if (!unique.has(key)) unique.set(key, method)
  }
  const entries = [...unique.values()]
    .sort((left, right) => `${left.name}:${left.signature}`.localeCompare(`${right.name}:${right.signature}`))
    .map(renderSignatureEntry)
    .join('')
  return `<div class="api-declaration-card api-extension-card">\n<div class="api-declaration-header">\n<p class="api-signature"><code>${escapeMarkdown(`extend ${receiver}`)}</code></p>\n</div>\n<div class="api-declaration-members">\n<p><strong>Methods</strong></p>\n${entries}</div>\n</div>\n\n`
}

function splitExtensionTargets(header) {
  if (/\bwhere\b/.test(header)) return null
  const targets = []
  let target = ''
  let depth = 0
  for (const char of header.replace(/^extend\s+/, '')) {
    if (char === '[' || char === '(' || char === '<') depth++
    if (char === ']' || char === ')' || char === '>') depth--
    if (char === ',' && depth === 0) {
      targets.push(target.trim())
      target = ''
    } else {
      target += char
    }
  }
  if (target.trim()) targets.push(target.trim())
  return targets.length > 0 ? targets : null
}

function extensionApiKey(methods) {
  return [...methods]
    .map((method) => `${method.name}:${formatEntrySignature(method)}:${method.doc?.trim() ?? ''}`)
    .sort()
    .join('\n')
}

function isFieldedStruct(symbol) {
  const signature = symbol.signature || symbol.source || ''
  return symbol.kind === 'type' && /\bstruct\s*\{/.test(signature) && (symbol.fields ?? []).some((field) => isExported(field.name))
}

function renderStructEntry(symbol) {
  const signature = (symbol.signature || symbol.source || `type ${symbol.name}`)
    .replace(/^type\s+/, 'struct ')
    .replace(/\s+struct\s*\{[\s\S]*\}\s*$/, '')
    .trim()
  return renderDeclarationCard({ ...symbol, signature }, symbol, 'api-struct-card')
}

function hasVisibleMembers(symbol) {
  return (symbol.fields ?? []).some((field) => isExported(field.name)) ||
    (symbol.methods ?? []).some((method) => method.exported || method.name === 'init') ||
    (symbol.staticMethods ?? []).some((method) => method.exported || method.name === 'init') ||
    (symbol.values ?? []).some((value) => isExported(value.name))
}

function renderMembers(symbol) {
  let output = ''
  const fields = (symbol.fields ?? []).filter((field) => isExported(field.name))
  if (fields.length > 0) {
    output += '\n**Fields**\n\n| Name | Type | Description |\n| --- | --- | --- |\n'
    for (const field of fields) {
      output += `| \`${field.name}\` | \`${field.type}\` | ${renderTableCell(field.doc)} |\n`
    }
    output += '\n'
  }

  const methods = (symbol.methods ?? []).filter((method) => method.exported || method.name === 'init')
  const staticMethods = (symbol.staticMethods ?? []).filter((method) => method.exported || method.name === 'init')
  if (methods.length > 0) {
    output += '\n**Methods**\n\n'
    for (const method of methods) {
      output += renderSignatureEntry(method)
    }
  }
  if (staticMethods.length > 0) {
    output += '\n**Static methods**\n\n'
    for (const method of staticMethods) {
      output += renderSignatureEntry(method)
    }
  }

  const values = (symbol.values ?? []).filter((value) => isExported(value.name))
  if (values.length > 0) {
    output += '\n**Values**\n\n'
    for (const value of values) {
      output += `- \`${value.name}${value.value ? ` = ${value.value}` : ''}\`${value.doc ? ` — ${escapeMarkdown(value.doc)}` : ''}\n`
    }
    output += '\n'
  }
  return output
}

function renderApi(pkg, importPath, title) {
  const symbols = (pkg.symbols ?? []).filter((symbol) => symbol.exported)
  const declarations = symbols.filter((symbol) => symbol.kind !== 'method')
  const methodsByReceiver = new Map()
  for (const method of symbols.filter((symbol) => symbol.kind === 'method')) {
    const receiver = receiverBase(method.parent)
    const target = declarations.find((symbol) => ['class', 'type'].includes(symbol.kind) && symbol.name === receiver)
    if (!target) continue
    const methods = methodsByReceiver.get(target.name) ?? []
    methods.push(method)
    methodsByReceiver.set(target.name, methods)
  }
  const rootSymbols = declarations.map((symbol) => {
    const attached = methodsByReceiver.get(symbol.name) ?? []
    if (attached.length === 0) return symbol
    const existing = [...(symbol.methods ?? []), ...(symbol.staticMethods ?? [])]
    const unique = attached.filter((method) => !existing.some((member) =>
      member.name === method.name && normalizedMethodSignature(member) === normalizedMethodSignature(method)))
    return unique.length > 0
      ? { ...symbol, methods: [...(symbol.methods ?? []), ...unique] }
      : symbol
  })
  const groups = [
    ['Classes', rootSymbols.filter((symbol) => symbol.kind === 'class')],
    ['Types', rootSymbols.filter((symbol) => symbol.kind === 'type')],
    ['Enums', rootSymbols.filter((symbol) => symbol.kind === 'enum')],
    ['Functions', rootSymbols.filter((symbol) => symbol.kind === 'function')],
    ['Extensions', rootSymbols.filter((symbol) => symbol.kind === 'extension')],
    ['Annotations', rootSymbols.filter((symbol) => symbol.kind === 'annotation')],
    ['Values', rootSymbols.filter((symbol) => symbol.kind === 'value')]
  ]

  let output = `${startMarker}\n\n## API reference\n\n`
  output += `Generated from the bundled source for \`${title}\`. This section lists exported declarations and their source signatures.\n\n`

  let count = 0
  for (const [groupName, groupSymbols] of groups) {
    if (groupSymbols.length === 0) continue
    output += `### ${groupName}\n\n`
    if (groupName === 'Extensions') {
      const byReceiver = new Map()
      for (const symbol of groupSymbols) {
        const header = extensionHeader(symbol, importPath)
        const methods = byReceiver.get(header) ?? []
        methods.push(symbol)
        byReceiver.set(header, methods)
      }
      const byApi = new Map()
      for (const [header, methods] of byReceiver) {
        const targets = splitExtensionTargets(header)
        if (!targets) {
          const group = byApi.get(header) ?? { targets: [], methods, key: `header:${header}` }
          group.targets.push(header.replace(/^extend\s+/, ''))
          byApi.set(header, group)
          continue
        }
        const key = extensionApiKey(methods)
        const group = byApi.get(key) ?? { targets: [], methods, key }
        group.targets.push(...targets)
        byApi.set(key, group)
      }
      for (const group of [...byApi.values()].sort((left, right) => left.targets.join(', ').localeCompare(right.targets.join(', ')))) {
        const targets = [...new Set(group.targets)].sort((left, right) => left.localeCompare(right))
        count += group.methods.length
        output += renderExtensionCard(targets.join(', '), group.methods)
      }
      continue
    }
    groupSymbols.sort((left, right) => left.name.localeCompare(right.name))
    const nameCounts = new Map()
    for (const symbol of groupSymbols) nameCounts.set(symbol.name, (nameCounts.get(symbol.name) ?? 0) + 1)
    for (const symbol of groupSymbols) {
      const declaration = completeClassSignature(symbol, importPath)
      count++
      const card = declaration.kind === 'class' || isFieldedStruct(declaration) ||
        (['type', 'enum'].includes(declaration.kind) && hasVisibleMembers(declaration))
      const boxed = card || ['type', 'enum', 'function', 'extension', 'annotation', 'value'].includes(declaration.kind)
      const source = sourceLink(importPath, declaration)
      if (declaration.kind === 'class') {
        output += renderDeclarationCard(declaration, declaration, 'api-class-card')
      } else if (isFieldedStruct(declaration)) {
        output += renderStructEntry(declaration)
      } else if (['type', 'enum'].includes(declaration.kind) && card) {
        output += renderDeclarationCard(declaration)
      } else if (boxed) {
        output += renderSignatureEntry(declaration)
      } else {
        output += `#### \`${renderHeading(declaration, nameCounts.get(symbol.name))}\`\n\n`
        output += renderDescription(declaration.doc)
        output += renderSignature(declaration, `${declaration.kind} ${declaration.name}`)
      }
      if (!card) output += renderMembers(declaration)
      if (source && !boxed) output += `Defined in ${source}.\n\n`
    }
  }

  if (count === 0) output += 'No exported declarations are currently documented for this package.\n\n'
  output += `${endMarker}\n`
  return output
}

function belongsToFeaturePage(symbol, page) {
  return page.sourceFiles?.includes(symbol.sourceFile) || page.symbols?.includes(symbol.name)
}

async function updatePage(pagePath, section) {
  const page = await readFile(pagePath, 'utf8')
  const start = page.indexOf(startMarker)
  const end = page.indexOf(endMarker)
  let updated
  if (start >= 0 && end >= start) {
    const suffix = page.slice(end + endMarker.length).trimStart()
    updated = `${page.slice(0, start)}${section.trimEnd()}\n${suffix}`
  } else {
    updated = `${page.trimEnd()}\n\n${section.trimEnd()}\n`
  }
  const apiStart = updated.indexOf(startMarker)
  const apiEnd = updated.indexOf(endMarker, apiStart) + endMarker.length
  const apiSection = updated.slice(apiStart, apiEnd)
  const beforeApi = updated.slice(0, apiStart).trimEnd()
  const afterApi = updated.slice(apiEnd).trimStart()
  const readingIndex = beforeApi.search(/^## Further reading\s*$/m)
  if (readingIndex >= 0) {
    updated = `${beforeApi.slice(0, readingIndex).trimEnd()}\n\n${apiSection}\n\n${beforeApi.slice(readingIndex).trimStart()}${afterApi ? `\n\n${afterApi}` : ''}\n`
  }
  await writeFile(pagePath, updated)
}

try {
  const goEnv = { ...process.env, GOCACHE: path.join(tempDir, 'gocache') }
  execFileSync('go', ['build', '-o', executable, '.'], { cwd: root, env: goEnv, stdio: 'inherit' })

  for (const entry of packages) {
    const raw = execFileSync(executable, ['doc', '--json', entry.importPath], {
      cwd: root,
      env: goEnv,
      encoding: 'utf8',
      maxBuffer: 32 * 1024 * 1024
    })
    const pkg = JSON.parse(raw)
    const featurePages = entry.featurePages ?? []
    const mainPackage = {
      ...pkg,
      symbols: (pkg.symbols ?? []).filter((symbol) => !featurePages.some((page) => belongsToFeaturePage(symbol, page)))
    }
    await updatePage(path.join(root, entry.page), renderApi(mainPackage, entry.importPath, entry.title))

    for (const featurePage of featurePages) {
      const featurePackage = {
        ...pkg,
        symbols: (pkg.symbols ?? []).filter((symbol) => belongsToFeaturePage(symbol, featurePage))
      }
      await updatePage(path.join(root, featurePage.page), renderApi(featurePackage, entry.importPath, entry.title))
    }
  }
} finally {
  await rm(tempDir, { recursive: true, force: true })
}

console.log(`Synced API references for ${packages.length} GPP packages`)
