import { execFileSync } from 'node:child_process'
import { mkdtemp, readFile, rm, writeFile } from 'node:fs/promises'
import { readFileSync } from 'node:fs'
import os from 'node:os'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const tempDir = await mkdtemp(path.join(os.tmpdir(), 'gpp-library-api-'))
const executable = path.join(tempDir, process.platform === 'win32' ? 'gpp.exe' : 'gpp')
const startMarker = '<!-- generated-library-api:start -->'
const endMarker = '<!-- generated-library-api:end -->'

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
  { importPath: 'gpp/http', page: 'docs/library/http/index.md', title: 'gpp/http' },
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
  return parent.replace(/^\*+/, '').split(/[.\[]/, 1)[0]
}

function renderTableCell(value) {
  return escapeMarkdown(String(value ?? '')).replaceAll('|', '\\|').replaceAll('\n', ' ')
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
      output += `- \`${method.signature || method.name}\`${method.doc ? ` — ${escapeMarkdown(method.doc)}` : ''}\n`
    }
    output += '\n'
  }
  if (staticMethods.length > 0) {
    output += '\n**Static methods**\n\n'
    for (const method of staticMethods) {
      output += `- \`${method.signature || method.name}\`${method.doc ? ` — ${escapeMarkdown(method.doc)}` : ''}\n`
    }
    output += '\n'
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
  const symbols = pkg.symbols ?? []
  const rootSymbols = symbols.filter((symbol) => {
    if (!symbol.exported) return false
    if (symbol.kind !== 'method') return true
    const receiver = receiverBase(symbol.parent)
    return isExported(receiver)
  })
  const classNames = new Set(rootSymbols.filter((symbol) => symbol.kind === 'class').map((symbol) => symbol.name))
  const groups = [
    ['Classes', rootSymbols.filter((symbol) => symbol.kind === 'class')],
    ['Types', rootSymbols.filter((symbol) => symbol.kind === 'type')],
    ['Enums', rootSymbols.filter((symbol) => symbol.kind === 'enum')],
    ['Functions', rootSymbols.filter((symbol) => symbol.kind === 'function')],
    ['Extensions', rootSymbols.filter((symbol) => symbol.kind === 'extension')],
    ['Annotations', rootSymbols.filter((symbol) => symbol.kind === 'annotation')],
    ['Values', rootSymbols.filter((symbol) => symbol.kind === 'value')]
  ]
  const standaloneMethods = rootSymbols.filter((symbol) => symbol.kind === 'method' && !classNames.has(receiverBase(symbol.parent)))

  let output = `${startMarker}\n\n## API reference\n\n`
  output += `Generated from the bundled source for \`${title}\`. This section lists exported declarations and their source signatures.\n\n`

  let count = 0
  for (const [groupName, groupSymbols] of groups) {
    if (groupSymbols.length === 0) continue
    output += `### ${groupName}\n\n`
    groupSymbols.sort((left, right) => left.name.localeCompare(right.name))
    const nameCounts = new Map()
    for (const symbol of groupSymbols) nameCounts.set(symbol.name, (nameCounts.get(symbol.name) ?? 0) + 1)
    for (const symbol of groupSymbols) {
      const declaration = completeClassSignature(symbol, importPath)
      count++
      output += `#### \`${renderHeading(declaration, nameCounts.get(symbol.name))}\`\n\n`
      output += renderDescription(declaration.doc)
      output += renderSignature(declaration, `${declaration.kind} ${declaration.name}`)
      output += renderMembers(declaration)
      const source = sourceLink(importPath, declaration)
      if (source) output += `Defined in ${source}.\n\n`
    }
  }

  if (standaloneMethods.length > 0) {
    output += '### Methods on Go types\n\n'
    standaloneMethods.sort((left, right) => `${left.parent}.${left.name}`.localeCompare(`${right.parent}.${right.name}`))
    for (const symbol of standaloneMethods) {
      count++
      output += `#### \`${symbol.signature || `${symbol.parent}.${symbol.name}`}\`\n\n`
      output += renderDescription(symbol.doc)
      output += renderSignature(symbol, `func ${symbol.parent}.${symbol.name}`)
      const source = sourceLink(importPath, symbol)
      if (source) output += `Defined in ${source}.\n\n`
    }
  }

  if (count === 0) output += 'No exported declarations are currently documented for this package.\n\n'
  output += `${endMarker}\n`
  return output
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
    const pagePath = path.join(root, entry.page)
    const page = await readFile(pagePath, 'utf8')
    const section = renderApi(pkg, entry.importPath, entry.title)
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
} finally {
  await rm(tempDir, { recursive: true, force: true })
}

console.log(`Synced API references for ${packages.length} GPP packages`)
