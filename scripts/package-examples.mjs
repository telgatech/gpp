import { execFileSync } from 'node:child_process'
import { mkdir, rm } from 'node:fs/promises'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const publicDirectory = path.join(root, 'docs', 'public')
const archive = path.join(publicDirectory, 'gpp-examples.zip')

await mkdir(publicDirectory, { recursive: true })
await rm(archive, { force: true })
execFileSync('zip', [
  '-q', '-r', '-9', '-X', 'docs/public/gpp-examples.zip', 'examples',
  '-x', 'examples/.DS_Store', 'examples/**/.DS_Store',
], { cwd: root, stdio: 'inherit' })

console.log('Packaged examples into docs/public/gpp-examples.zip')
