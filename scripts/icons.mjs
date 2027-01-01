import { readFileSync, writeFileSync } from 'node:fs'
import { Resvg } from '@resvg/resvg-js'
const svg = readFileSync('assets/harbor.svg', 'utf8')
const render = (width) => new Resvg(svg, { fitTo: { mode: 'width', value: width } }).render().asPng()
writeFileSync('assets/harbor.png', render(256))
const sizes = [16, 24, 32, 48, 64, 128, 256]
const header = Buffer.alloc(6 + sizes.length * 16)
header.writeUInt16LE(1, 2)
header.writeUInt16LE(sizes.length, 4)
let offset = header.length
const images = sizes.map((n, i) => {
  const buffer = render(n)
  const p = 6 + 16 * i
  header[p] = header[p + 1] = n % 256
  header.writeUInt16LE(1, p + 4)
  header.writeUInt16LE(32, p + 6)
  header.writeUInt32LE(buffer.length, p + 8)
  header.writeUInt32LE(offset, p + 12)
  offset += buffer.length
  return buffer
})
writeFileSync('assets/harbor.ico', Buffer.concat([header, ...images]))
