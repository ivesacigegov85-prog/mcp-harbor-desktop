import {
  existsSync,
  mkdirSync,
  readFileSync,
  writeFileSync,
  copyFileSync,
  readdirSync,
  chmodSync,
  rmSync,
  symlinkSync,
  cpSync,
  mkdtempSync,
} from 'node:fs'
import { resolve } from 'node:path'
import { Resvg } from '@resvg/resvg-js'
import { buildUI, execute, output, win, mac, version, name, checksum } from './core.mjs'

if (!readFileSync('internal/harbor/model.go', 'utf8').includes('"' + version + '"'))
  throw Error('Mismatched versions')
const arch = output('go', 'env', 'GOARCH')
const platform = win ? 'windows' : mac ? 'macos' : 'linux'
const label = arch === 'amd64' ? 'x64' : arch
const prefix = name + '-' + platform + '-' + label
const stage = resolve('build', prefix)
const release = resolve('release')
mkdirSync(stage, { recursive: true })
mkdirSync(release, { recursive: true })
buildUI()
await import('./notices.mjs')
const docs = (dest) => {
  mkdirSync(dest, { recursive: true })
  for (const [src, file] of [
    ['LICENSE', 'LICENSE.txt'],
    ['build/THIRD-PARTY-NOTICES.txt', 'THIRD-PARTY-NOTICES.txt'],
  ])
    copyFileSync(src, dest + '/' + file)
}
function compile(path) {
  execute('go', [
    'build',
    '-trimpath',
    '-tags',
    'production',
    '-ldflags',
    win ? '-s -w -H=windowsgui' : '-s -w',
    '-o',
    path,
    '.',
  ])
}
if (win) {
  if (!['amd64', 'arm64'].includes(arch)) throw Error('Supported Windows targets are x64 and arm64')
  const tool = output('go', 'env', 'GOPATH') + '/bin/go-winres.exe'
  execute(existsSync(tool) ? tool : 'go-winres', [
    'make',
    '--in',
    'packaging/windows/winres.json',
    '--arch',
    arch,
    '--file-version',
    version + '.0',
    '--product-version',
    version + '.0',
  ])
  try {
    compile('build/Harbor.exe')
  } finally {
    rmSync('rsrc_windows_' + arch + '.syso', { force: true })
  }
  docs(stage)
  copyFileSync('build/Harbor.exe', stage + '/Harbor.exe')
  const nsis = process.env.MAKENSIS || 'makensis.exe'
  execute(nsis, [
    '/V2',
    '/INPUTCHARSET',
    'UTF8',
    '/DVERSION=' + version,
    '/DARCH=' + label,
    'packaging/windows/harbor.nsi',
  ])
  execute('tar', [
    '-a',
    '-cf',
    release + '/' + prefix + '-portable.zip',
    '-C',
    stage,
    'Harbor.exe',
    'LICENSE.txt',
    'THIRD-PARTY-NOTICES.txt',
  ])
} else if (mac) {
  const app = stage + '/MCP Harbor Desktop.app'
  const res = app + '/Contents/Resources'
  const bundle = app + '/Contents/MacOS'
  mkdirSync(bundle, { recursive: true })
  docs(res)
  compile(bundle + '/Harbor')
  writeFileSync(
    app + '/Contents/Info.plist',
    readFileSync('packaging/macos/Info.plist', 'utf8').replaceAll('@VERSION@', version),
  )
  const icons = stage + '/Harbor.iconset'
  mkdirSync(icons, { recursive: true })
  for (const s of [16, 32, 128, 256, 512])
    for (const scale of [1, 2]) {
      const image = new Resvg(readFileSync('assets/harbor.svg'), {
        fitTo: { mode: 'width', value: s * scale },
      })
        .render()
        .asPng()
      writeFileSync(icons + '/icon_' + s + 'x' + s + (scale === 2 ? '@2x' : '') + '.png', image)
    }
  execute('iconutil', ['-c', 'icns', icons, '-o', res + '/Harbor.icns'])
  execute('plutil', ['-lint', app + '/Contents/Info.plist'])
  execute('codesign', ['--force', '--sign', '-', app])
  execute('codesign', ['--verify', '--deep', '--strict', app])
  const dmg = release + '/' + prefix + '.dmg'
  const disk = mkdtempSync(resolve('build', 'dmg-'))
  try {
    cpSync(app, disk + '/MCP Harbor Desktop.app', { recursive: true })
    symlinkSync('/Applications', disk + '/Applications')
    execute('hdiutil', [
      'create',
      '-ov',
      '-format',
      'UDZO',
      '-fs',
      'HFS+',
      '-volname',
      'MCP Harbor Desktop',
      '-srcfolder',
      disk,
      dmg,
    ])
    execute('hdiutil', ['verify', dmg])
  } finally {
    rmSync(disk, { recursive: true, force: true })
  }
} else if (process.platform === 'linux') {
  const usr = stage + '/usr'
  const bin = usr + '/bin'
  const meta = stage + '/DEBIAN'
  const icons = usr + '/share/icons/hicolor/256x256/apps'
  const apps = usr + '/share/applications'
  for (const dir of [bin, meta, icons, apps]) mkdirSync(dir, { recursive: true })
  compile(bin + '/mcp-harbor')
  chmodSync(bin + '/mcp-harbor', 0o755)
  docs(usr + '/share/doc/mcp-harbor')
  copyFileSync('LICENSE', usr + '/share/doc/mcp-harbor/copyright')
  copyFileSync('assets/harbor.png', icons + '/mcp-harbor.png')
  copyFileSync('packaging/linux/mcp-harbor.desktop', apps + '/mcp-harbor.desktop')
  execute('tar', ['-czf', release + '/' + prefix + '.tar.gz', '-C', stage, 'usr'])
  if (existsSync('/usr/bin/dpkg-deb')) {
    const policy = stage + '/etc/apparmor.d'
    mkdirSync(policy, { recursive: true })
    copyFileSync('packaging/linux/mcp-harbor.apparmor', policy + '/mcp-harbor')
    writeFileSync(meta + '/conffiles', '/etc/apparmor.d/mcp-harbor\n')
    for (const file of ['postinst', 'prerm']) {
      copyFileSync('packaging/linux/' + file, meta + '/' + file)
      chmodSync(meta + '/' + file, 0o755)
    }
    writeFileSync(
      meta + '/control',
      readFileSync('packaging/linux/control', 'utf8')
        .replaceAll('@VERSION@', version)
        .replaceAll('@ARCH@', arch),
    )
    execute('dpkg-deb', ['--root-owner-group', '--build', stage, release + '/' + prefix + '.deb'])
  }
} else throw Error('Unsupported host')
const files = readdirSync(release)
  .filter((n) => n.startsWith(prefix))
  .sort()
writeFileSync(
  release + '/SHA256SUMS-' + platform + '-' + label + '.txt',
  files.map((n) => checksum(release + '/' + n) + '  ' + n + '\n').join(''),
)
console.log(files.join('\n'))
