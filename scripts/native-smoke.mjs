// Run only in a clean, disposable GitHub-hosted account. No test endpoint,
// fake keyring, or testing switch is included in the desktop application.
import assert from 'node:assert/strict'
import { spawn, spawnSync } from 'node:child_process'
import { once } from 'node:events'
import { existsSync, mkdtempSync, mkdirSync } from 'node:fs'
import { join, resolve } from 'node:path'
import { setTimeout as delay } from 'node:timers/promises'
import { pathToFileURL } from 'node:url'
import { DatabaseSync } from 'node:sqlite'
import { win, mac } from './core.mjs'

function eventCount(file) {
  if (!existsSync(file)) return -1
  let db
  try {
    db = new DatabaseSync(file, { readOnly: true })
    return Number(db.prepare('SELECT COUNT(*) AS n FROM events').get().n)
  } catch {
    return -1
  } finally {
    db?.close()
  }
}

export async function checkDesktop(file) {
  assert.equal(process.env.GITHUB_ACTIONS, 'true')
  assert.equal(process.env.RUNNER_ENVIRONMENT, 'github-hosted')
  const bin = resolve(file)
  assert(existsSync(bin))
  const env = { ...process.env }
  const dir = mkdtempSync(join(env.RUNNER_TEMP, 'harbor-local-'))
  env.XDG_CONFIG_HOME = env.APPDATA = join(dir, 'config')
  env.LOCALAPPDATA = join(dir, 'local')
  mkdirSync(env.XDG_CONFIG_HOME)
  mkdirSync(env.LOCALAPPDATA)
  // macOS security must resolve the temporary runner's login keychain.
  const root = mac ? join(env.HOME, 'Library', 'Application Support') : env.XDG_CONFIG_HOME
  const db = join(root, 'MCP Harbor Desktop', 'harbor.db')
  assert(!existsSync(db), 'A clean runner account is required')
  for (let n = 1; n <= 2; n++) {
    const flags = { env, cwd: dir, stdio: ['ignore', 'ignore', 'inherit'] }
    const child = spawn(bin, [], flags)
    const end = once(child, 'exit')
    try {
      // First successful React view is acknowledged once per process by an
      // encrypted activity row. Count only. Never read the encryption key.
      for (let i = 0; i < 120 && child.exitCode === null && child.signalCode === null && eventCount(db) < n; i++) await delay(500)
      console.log(
        'Startup',
        n,
        'alive',
        child.exitCode === null,
        'catalog',
        existsSync(db),
        'events',
        eventCount(db),
      )
      assert.equal(child.signalCode, null, 'Desktop process terminated before opening the library')
      assert.equal(child.exitCode, null, 'Desktop process ended before opening the library')
      assert.equal(eventCount(db), n, 'Webview did not acknowledge the loaded library')
      const second = spawnSync(bin, [], { ...flags, timeout: 18000 })
      assert.equal(second.status, 0, 'A second instance did not yield to the first')
      assert.equal(child.exitCode, null)
      assert.equal(eventCount(db), n)
    } finally {
      // Exercise reopening after a terminated process, including SQLite
      // recovery and a second retrieval of the same OS-backed key.
      if (child.exitCode === null) child.kill()
      const timer = setTimeout(() => child.kill('SIGKILL'), 5000)
      await end
      clearTimeout(timer)
      await delay(1400)
    }
  }
  console.log(
    'Native library ready, single-instance handoff and encrypted reopen verified',
    process.platform,
    process.arch,
  )
}
if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  await checkDesktop(process.argv[2])
}
