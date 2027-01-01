import { readFileSync, writeFileSync, readdirSync, realpathSync } from 'node:fs'
import { resolve, join, dirname } from 'node:path'
import { output } from './core.mjs'
const text = (f) => readFileSync(f, 'utf8').trim()
const modules = output(
  'go',
  'list',
  '-deps',
  '-tags',
  process.argv[2] === '--cross' ? 'production,purego' : 'production',
  '-f',
  '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}::{{.Dir}}{{end}}{{end}}',
  '.',
).split(/\r?\n/)
const entries = new Map()
function record(name, dir) {
  const files = readdirSync(dir, { withFileTypes: true }).filter(
    (f) => f.isFile() && /^(?:license|licence|notice|copying|copyright)(?:$|[._-])/i.test(f.name),
  )
  if (!files.length) throw Error('Missing license for ' + name)
  entries.set(name, files.map((f) => text(join(dir, f.name))).join('\n\n'))
}
record('Go standard library ' + output('go', 'env', 'GOVERSION'), output('go', 'env', 'GOROOT'))
for (const entry of new Set(modules.filter(Boolean))) {
  const [name, dir] = entry.split('::')
  record(name, dir)
}
function web(dir) {
  const pkg = JSON.parse(text(join(dir, 'package.json')))
  const k = pkg.name + '@' + pkg.version
  if (entries.has(k)) return
  if (pkg.name === '@wailsio/runtime') {
    const wails = [...entries.keys()].find((k) => k.startsWith('github.com/wailsapp/wails/v3@'))
    if (!wails) throw Error('Missing Wails module')
    entries.set(k, entries.get(wails))
  } else record(k, dir)
}
for (const dep of [
  'react',
  'react-dom',
  'lucide-react',
  '@wailsio/runtime',
  '@fontsource-variable/inter',
  'tailwindcss',
]) {
  web(resolve('node_modules', dep))
}
web(realpathSync(join(dirname(realpathSync('node_modules/react-dom')), 'scheduler')))
const sections = [...entries.keys()].sort().map((k) => k + '\n\n' + entries.get(k))
writeFileSync(
  process.argv[2] === '--cross'
    ? 'build/cross/' + process.env.GOOS + '-' + process.env.GOARCH + '.txt'
    : 'build/THIRD-PARTY-NOTICES.txt',
  ['MCP Harbor Desktop — third-party notices', ...sections].join(
    '\n\n----------------------------------------\n\n',
  ) + '\n',
)
console.log('Collected', entries.size, 'dependency notices')
