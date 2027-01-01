import { spawn } from 'node:child_process'
import { createInterface } from 'node:readline'
import { once } from 'node:events'
import assert from 'node:assert/strict'
import { mkdtempSync, existsSync, writeFileSync, rmSync, rmdirSync } from 'node:fs'
import { resolve, join } from 'node:path'
import { name, version, execute, win, checksum } from './core.mjs'

async function checkBinary(path) {
  const child = spawn(path, ['--builtin', 'toolbox'], {
    windowsHide: true,
    stdio: ['pipe', 'pipe', 'ignore'],
  })
  const timeout = setTimeout(() => child.kill(), 15000)
  const closed = once(child, 'close')
  const lines = createInterface({ input: child.stdout })[Symbol.asyncIterator]()
  const send = (method, params, id) =>
    child.stdin.write(JSON.stringify({ jsonrpc: '2.0', id, method, params }) + '\n')
  async function result(id) {
    for (;;) {
      const { value, done } = await lines.next()
      assert(!done, 'unexpected end of stream')
      const response = JSON.parse(value)
      if (response.id === id) {
        assert(!response.error)
        return response.result
      }
    }
  }
  try {
    send(
      'initialize',
      {
        protocolVersion: '2025-11-25',
        capabilities: {},
        clientInfo: { name: 'harbor-release-check', version: '1' },
      },
      1,
    )
    const info = await result(1)
    assert(info.capabilities.tools)
    assert.equal(info.serverInfo.version, version)
    send('notifications/initialized', {})
    send('tools/list', {}, 2)
    const { tools } = await result(2)
    assert.equal(tools.length, 4)
    send('tools/call', { name: 'text_stats', arguments: { text: 'Hello 海' } }, 3)
    const answer = await result(3)
    assert.equal(JSON.parse(answer.content[0].text).characters, 7)
    child.stdin.end()
    const [code] = await closed
    assert.equal(code, 0)
    console.log(
      'MCP',
      info.protocolVersion,
      'tools/list',
      tools.length,
      'tools/call verified, graceful exit',
    )
  } finally {
    clearTimeout(timeout)
    if (child.exitCode === null) child.kill()
  }
}
if (process.argv[2]) await checkBinary(resolve(process.argv[2]))
else if (win) {
  const prefix = name + '-windows-' + process.arch
  const dest = mkdtempSync(resolve('build', '安装 smoke-'))
  const exe = join(dest, 'Harbor.exe')
  const uninstaller = join(dest, 'Uninstall.exe')
  const sentinel = join(dest, 'untouched.txt')
  writeFileSync(sentinel, 'User data')
  // NSIS requires an unquoted final /D= option, including when paths contain spaces.
  const opts = { windowsVerbatimArguments: true, timeout: 90000 }
  execute(resolve('release', prefix + '-setup.exe'), ['/S', '/ISOLATED', '/D=' + dest], opts)
  try {
    assert.equal(checksum(exe), checksum('build/Harbor.exe'))
    assert(existsSync(uninstaller))
    await checkBinary(exe)
    if (process.env.HARBOR_NATIVE_SMOKE === '1') {
      const { checkDesktop } = await import('./native-smoke.mjs')
      await checkDesktop(exe)
    }
  } finally {
    if (existsSync(uninstaller)) execute(uninstaller, ['/S', '_?=' + dest], opts)
  }
  for (const s of ['Harbor.exe', 'LICENSE.txt', 'THIRD-PARTY-NOTICES.txt'])
    assert(!existsSync(join(dest, s)))
  assert(existsSync(sentinel))
  rmSync(sentinel)
  rmSync(uninstaller, { force: true })
  rmdirSync(dest)
  console.log(
    'Isolated install, payload hash, execution and uninstall verified. Unrelated file preserved.',
  )
  const portable = mkdtempSync(resolve('build', 'portable-'))
  execute('tar', ['-xf', resolve('release', prefix + '-portable.zip'), '-C', portable])
  assert.equal(checksum(join(portable, 'Harbor.exe')), checksum('build/Harbor.exe'))
  await checkBinary(join(portable, 'Harbor.exe'))
  for (const s of ['Harbor.exe', 'LICENSE.txt', 'THIRD-PARTY-NOTICES.txt']) rmSync(join(portable, s))
  rmdirSync(portable)
  console.log('Portable archive verified')
} else throw Error('Pass the absolute path to a bundled executable.')
