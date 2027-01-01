import { readFileSync, writeFileSync, mkdirSync, readdirSync } from 'node:fs'
import { Resvg } from '@resvg/resvg-js'
import { execute, buildUI, version, checksum, name } from './core.mjs'

// Experimental Wails purego builds. Do not run or describe them as tested on a different host.
mkdirSync('build/cross', { recursive: true })
mkdirSync('release', { recursive: true })
buildUI()
function icnsPart(id, buf) {
  const header = Buffer.alloc(8)
  header.write(id)
  header.writeUInt32BE(buf.length + 8, 4)
  return Buffer.concat([header, buf])
}
const parts = []
for (const [code, size] of Object.entries({
  icp4: 16,
  icp5: 32,
  icp6: 64,
  ic07: 128,
  ic08: 256,
  ic09: 512,
  ic10: 1024,
})) {
  const png = new Resvg(readFileSync('assets/harbor.svg'), { fitTo: { mode: 'width', value: size } })
    .render()
    .asPng()
  parts.push(icnsPart(code, png))
}
writeFileSync('build/cross/Harbor.icns', icnsPart('icns', Buffer.concat(parts)))
const defaults = ['linux-amd64', 'linux-arm64', 'darwin-arm64', 'darwin-amd64']
const targets = process.argv.length > 2 ? process.argv.slice(2) : defaults
for (const target of targets) {
  if (!defaults.includes(target)) throw Error('Unsupported target ' + target)
  const [GOOS, GOARCH] = target.split('-')
  const env = { ...process.env, GOOS, GOARCH, CGO_ENABLED: '0' }
  console.log('Cross-compiling', target)
  execute(
    'go',
    [
      'build',
      '-tags',
      'production,purego',
      '-trimpath',
      '-ldflags',
      '-s -w',
      '-o',
      'build/cross/' + target,
      '.',
    ],
    { env },
  )
  execute(process.execPath, ['scripts/notices.mjs', '--cross'], { env })
  execute('go', ['run', 'scripts/package-cross.go', version, target])
}
const files = readdirSync('release')
  .filter((f) => f.startsWith(name + '-') && f.includes('-experimental.'))
  .sort()
writeFileSync(
  'release/SHA256SUMS-experimental.txt',
  files.map((f) => checksum('release/' + f) + '  ' + f + '\n').join(''),
)
