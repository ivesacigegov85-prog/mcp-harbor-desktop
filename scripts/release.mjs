// Assemble a private, offline delivery from the six native build directories.
// No network requests, signing, credential reads, tags or publishing.
import assert from 'node:assert/strict'
import {
  constants,
  copyFileSync,
  existsSync,
  lstatSync,
  mkdirSync,
  readFileSync,
  writeFileSync,
} from 'node:fs'
import { resolve, join } from 'node:path'
import { checksum, execute, name, output, version } from './core.mjs'

const platforms = {
  windows: ['-portable.zip', '-setup.exe'],
  linux: ['.deb', '.tar.gz'],
  macos: ['.dmg'],
}
const groups = new Map()
for (const [os, endings] of Object.entries(platforms)) {
  for (const arch of ['arm64', 'x64']) {
    const target = os + '-' + arch
    groups.set(
      target,
      endings.map((ext) => name + '-' + target + ext),
    )
  }
}
const source = name + '-source.zip'
const all = [...groups.values()].flat().concat(source).sort()
function fileAt(folder, file) {
  const path = join(folder, file)
  const st = lstatSync(path)
  assert(st.isFile() && !st.isSymbolicLink() && st.size > 0, 'Expected a regular file: ' + file)
  return path
}
function verify(folder, manifest, expected) {
  const entries = new Set(expected)
  for (const line of readFileSync(fileAt(folder, manifest), 'utf8').trimEnd().split(/\r?\n/)) {
    const hash = line.slice(0, 64),
      file = line.slice(66)
    assert(
      /^[a-f0-9]{64}$/.test(hash) && line.slice(64, 66) === '  ' && entries.delete(file),
      'Unexpected or duplicate checksum record in ' + manifest,
    )
    assert.equal(checksum(fileAt(folder, file)), hash, 'Checksum mismatch for ' + file)
  }
  assert.equal(entries.size, 0, 'Incomplete manifest ' + manifest)
}
function assemble(dir, out) {
  assert(!existsSync(out), 'Use a new output directory. Existing deliveries are never replaced.')
  assert.equal(
    output('git', 'status', '--porcelain'),
    '',
    'Commit reviewed changes before archiving source',
  )
  const files = output('git', 'ls-files', '-z').split('\0')
  assert(files.includes('LICENSE') && files.includes('README.md') && files.includes('go.mod'))
  assert(
    !files.some((f) =>
      /^(?:\.work|build|release|dist|node_modules)\/|\.(?:exe|dmg|deb|pfx|pem|db|key)$/i.test(f),
    ),
    'Unexpected source payload',
  )
  for (const [target, names] of groups) verify(dir, 'SHA256SUMS-' + target + '.txt', names)
  mkdirSync(out, { recursive: true })
  for (const file of all) {
    if (file !== source) copyFileSync(fileAt(dir, file), join(out, file), constants.COPYFILE_EXCL)
  }
  execute('git', [
    'archive',
    '--format=zip',
    '--prefix=mcp-harbor-desktop-' + version + '/',
    '-o',
    join(out, source),
    'HEAD',
  ])
  const hashes = all.map((f) => checksum(fileAt(out, f)) + '  ' + f + '\n').join('')
  writeFileSync(join(out, 'SHA256SUMS.txt'), hashes, { flag: 'wx' })
  // Verify after copying as well. Never treat a partial transfer as complete.
  for (const [target, names] of groups) verifyCopy(dir, out, target, names)
  console.log('Source tree', output('git', 'rev-parse', 'HEAD^{tree}'))
}
function verifyCopy(dir, out, target, names) {
  verify(dir, 'SHA256SUMS-' + target + '.txt', names)
  for (const file of names) assert.equal(checksum(fileAt(out, file)), checksum(fileAt(dir, file)))
}
const [mode, dir, outputDir] = process.argv.slice(2)
assert(mode === 'assemble' || mode === 'verify', 'Use assemble <input> [output] or verify [directory]')
const dest = resolve((mode === 'assemble' ? outputDir : dir) || join('release', version))
if (mode === 'assemble') {
  assert(dir, 'Supply one folder with all six native manifests and ten distributions')
  assemble(resolve(dir), dest)
}
verify(dest, 'SHA256SUMS.txt', all)
console.log('Verified all ' + all.length + ' files for MCP Harbor Desktop ' + version)
