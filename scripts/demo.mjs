import { mkdirSync, readFileSync, copyFileSync, writeFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import { script } from './core.mjs'
const require = createRequire(import.meta.url)
const { GIFEncoder, quantize, applyPalette } = require('gifenc')
const { PNG } = require('pngjs')
if (!process.argv.includes('--use-captures')) {
  process.env.HARBOR_CAPTURE = '1'
  script('run', 'test:ui', 'ui.spec.ts', 'library.spec.ts')
}
const dest = 'docs/media/'
mkdirSync(dest, { recursive: true })
const path = (id) => 'build/screens/' + id + '.png'
for (const [id, file] of [
  ['light', 'overview'],
  ['overview', 'overview-zh'],
  ['english', 'dark'],
  ['diagnostics', 'doctor'],
  ['discover-1360', 'discover'],
  ['discover-760-dark', 'discover-compact'],
]) {
  copyFileSync(path(id), dest + file + '.png')
}
const gif = GIFEncoder()
const frames = [
  'first',
  'start',
  'discover',
  'servers',
  'input',
  'approval',
  'result',
  'diagnostics',
  'overview',
  'dark',
  'english',
  'light',
]
for (const id of frames) {
  const { data, width, height } = PNG.sync.read(readFileSync(path(id)))
  if (width !== 1360 || height !== 1000) throw Error('Viewport mismatch')
  const palette = quantize(data, 192)
  gif.writeFrame(applyPalette(data, palette), width, height, {
    palette,
    delay: ['result', 'diagnostics', 'overview'].includes(id) ? 2300 : 1550,
  })
}
gif.finish()
writeFileSync(dest + 'walkthrough.gif', gif.bytes())
console.log(frames.length, 'actual screenshots encoded into walkthrough.gif')
