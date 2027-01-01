import { spawn, spawnSync } from 'node:child_process'
import { setTimeout as delay } from 'node:timers/promises'
import { createInterface } from 'node:readline'
import { once } from 'node:events'
import assert from 'node:assert/strict'
import { mkdtempSync, existsSync, writeFileSync, rmSync, rmdirSync } from 'node:fs'
import { resolve, join } from 'node:path'
import { name, version, execute, win, checksum } from './core.mjs'

async function checkBinary(path) {
  for (const protocol of ['2026-07-28', '2025-11-25']) await checkProtocol(path, protocol)
}
async function checkProtocol(path, protocol) {
  const modern = protocol === '2026-07-28'
  const clientInfo = { name: 'harbor-release-check', version: '1' }
  const meta = {
    'io.modelcontextprotocol/clientInfo': clientInfo,
    'io.modelcontextprotocol/clientCapabilities': {},
    'io.modelcontextprotocol/protocolVersion': protocol,
  }
  const child = spawn(path, ['--builtin', 'toolbox'], {
    windowsHide: true,
    stdio: ['pipe', 'pipe', 'ignore'],
  })
  const timeout = setTimeout(() => child.kill(), 15000)
  const closed = once(child, 'close')
  const lines = createInterface({ input: child.stdout })[Symbol.asyncIterator]()
  const send = (method, params, id) =>
    child.stdin.write(
      JSON.stringify({
        jsonrpc: '2.0',
        id,
        method,
        params: modern ? { ...params, _meta: meta } : params,
      }) + '\n',
    )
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
    if (modern) {
      send('server/discover', {}, 1)
      const info = await result(1)
      assert(info.supportedVersions.includes(protocol))
      assert.equal(info._meta['io.modelcontextprotocol/serverInfo'].version, version)
      assert(info.capabilities.tools && info.capabilities.resources && info.capabilities.prompts)
    } else {
      send('initialize', { protocolVersion: protocol, capabilities: {}, clientInfo }, 1)
      const info = await result(1)
      assert.equal(info.protocolVersion, protocol)
      assert(info.capabilities.tools)
      assert.equal(info.serverInfo.version, version)
      send('notifications/initialized', {})
    }
    send('tools/list', {}, 2)
    const { tools } = await result(2)
    assert.equal(tools.length, 4)
    send('tools/call', { name: 'text_stats', arguments: { text: 'Hello 海' } }, 3)
    const answer = await result(3)
    assert.equal(JSON.parse(answer.content[0].text).characters, 7)
    send('resources/list', {}, 4)
    assert.equal((await result(4)).resources[0].uri, 'harbor://about')
    send('resources/read', { uri: 'harbor://about' }, 5)
    assert((await result(5)).contents[0].text.includes(version))
    send('prompts/list', {}, 6)
    assert.equal((await result(6)).prompts[0].name, 'explain_result')
    send('prompts/get', { name: 'explain_result', arguments: { result: 'roundtrip-海' } }, 7)
    assert((await result(7)).messages[0].content.text.includes('roundtrip-海'))
    child.stdin.end()
    const [code] = await closed
    assert.equal(code, 0)
    console.log(
      'MCP',
      protocol,
      'tools/list',
      tools.length,
      'tools/call, resources/read, prompts/get verified, graceful exit',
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
    const conflict = spawnSync(
      resolve('release', prefix + '-setup.exe'),
      ['/S', '/ISOLATED', '/D=' + dest],
      opts,
    )
    assert.equal(conflict.status, 4, 'Must refuse to replace an unregistered installation')
    await checkBinary(exe)
    if (process.env.HARBOR_NATIVE_SMOKE === '1') {
      const { checkDesktop } = await import('./native-smoke.mjs')
      await checkDesktop(exe)
    }
  } finally {
    if (existsSync(uninstaller)) {
      // Use the normal NSIS handoff to a temporary copy. _?= would keep
      // the executable locked while the installer is still running.
      execute(uninstaller, ['/S'], opts)
      for (let i = 0; i < 240 && existsSync(uninstaller); i++) await delay(125)
      assert(!existsSync(uninstaller), 'The uninstaller did not remove itself')
    }
  }
  for (const s of ['Harbor.exe', 'LICENSE.txt', 'THIRD-PARTY-NOTICES.txt'])
    assert(!existsSync(join(dest, s)))
  assert(existsSync(sentinel))
  rmSync(sentinel)
  for (let i = 0; ; i++) {
    try {
      rmdirSync(dest)
      break
    } catch (e) {
      if (i >= 30 || !['EPERM', 'EBUSY', 'ENOTEMPTY'].includes(e.code)) throw e
      await delay(150)
    }
  }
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
