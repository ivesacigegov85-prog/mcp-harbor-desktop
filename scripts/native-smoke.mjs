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

// Only compare encrypted bytes in this disposable home. Never retrieve OS
// credentials or print database contents.
function catalog(file) {
  if (!existsSync(file)) return null
  let db
  try {
    db = new DatabaseSync(file, { readOnly: true })
    const row = db.prepare("SELECT v FROM records WHERE k = 'catalog'").get()
    return row?.v ? Buffer.from(row.v) : null
  } catch {
    return null
  } finally {
    db?.close()
  }
}

export async function checkDesktop(file, previous) {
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
  const flags = { env, cwd: dir, stdio: ['ignore', 'ignore', 'inherit'] }
  let original
  if (previous) {
    assert(win && process.arch === 'x64')
    const old = spawn(resolve(previous), [], flags)
    const end = once(old, 'exit')
    try {
      for (let i = 0; i < 90 && old.exitCode === null && eventCount(db) < 1; i++) await delay(300)
      original = catalog(db)
      assert(original && original.length > 32, 'Previous app did not create a catalog')
      assert.equal(eventCount(db), 1, 'Previous 1.0.0 app did not finish rendering')
    } finally {
      if (old.exitCode === null) old.kill()
      await end
      await delay(1500)
    }
  }
  for (let n = 1; n <= 2; n++) {
    const expected = n + (original ? 1 : 0)
    const child = spawn(bin, [], flags)
    const end = once(child, 'exit')
    try {
      // First successful React view is acknowledged once per process by an
      // encrypted activity row. Count only. Never read the encryption key.
      for (
        let i = 0;
        i < 120 && child.exitCode === null && child.signalCode === null && eventCount(db) < expected;
        i++
      )
        await delay(500)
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
      assert.equal(eventCount(db), expected, 'Webview did not acknowledge the loaded library')
      if (original) assert(original.equals(catalog(db)), 'Existing catalog was replaced')
      const second = spawnSync(bin, [], { ...flags, timeout: 18000 })
      assert.equal(second.status, 0, 'A second instance did not yield to the first')
      assert.equal(child.exitCode, null)
      assert.equal(eventCount(db), expected)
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
  if (original) console.log('Encrypted 1.0.0 catalog opened twice without replacement')
  console.log(
    'Native library ready, single-instance handoff and encrypted reopen verified',
    process.platform,
    process.arch,
  )
}
if (process.argv[1] && import.meta.url === pathToFileURL(resolve(process.argv[1])).href) {
  await checkDesktop(process.argv[2], process.argv[3])
}
