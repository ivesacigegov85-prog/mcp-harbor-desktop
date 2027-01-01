// Local, read-only release guard. Only rule labels and abbreviated object IDs
// appear in diagnostics. Never print a matching line or copy it to an artifact.
import { execFileSync } from 'node:child_process'
import { createHash } from 'node:crypto'
import assert from 'node:assert/strict'
const git = (...args) => execFileSync('git', args, { windowsHide: true, maxBuffer: 96 * 1024 * 1024 })
const output = (...args) =>
  git(...args)
    .toString('utf8')
    .trimEnd()
const rules = [
  ['private key', /-----BEGIN (?:(?:RSA|EC|DSA|OPENSSH|ENCRYPTED) )?PRIVATE KEY-----/],
  ['GitHub credential', /\b(?:gh[pousr]_[a-zA-Z0-9_]{24,}|github_pat_[a-zA-Z0-9_]{30,})/],
  [
    'API credential',
    /\b(?:sk-[a-zA-Z0-9_-]{18,}|AKIA[A-Z0-9]{16}|AIza[a-zA-Z0-9_-]{35}|xox[bpar]-[a-zA-Z0-9-]{18,}|npm_[a-zA-Z0-9]{32,})/,
  ],
  ['JWT', /\beyJ[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{10,}\.[A-Za-z0-9_-]{15,}/],
  ['URL credential', /https?:\/\/[^\s/:@]{1,60}:[^\s/@]{5,}@/i],
  [
    'literal credential',
    /(?:\b(?:api[_-]?key|secret|access[_-]?token|password)\s*[:=]\s*["']|authorization:\s*bearer\s+)[a-z0-9_./+=-]{18,}/i,
  ],
  [
    'local workspace',
    /(?:[A-Za-z]:[\\/]Users[\\/]Administrator[\\/]Documents[\\/]Codex[\\/]|\/Users\/[^/ \n]+\/Documents\/Codex\/)/i,
  ],
]
const reject =
  /(?:^|\/)(?:\.env(?:\..+)?|\.npmrc|\.pypirc|\.netrc|\.ssh|\.work|node_modules|credentials\.json|id_rsa)(?:\/|$)|\.(?:sqlite3?|db(?:-wal|-shm)?|key|pfx|pem|p12|harbor\.json|prof)$/i
const rulesHit = (s) => rules.filter(([, r]) => r.test(s)).map(([k]) => k)
assert(rulesHit('gh' + 'p_' + 'a'.repeat(37)).length)
assert(rulesHit('----' + '-BEGIN PRIVATE KEY-----').length)
assert(rulesHit('authorization: Bearer ' + 'c'.repeat(25)).length)
assert(reject.test('nested/.env.local'))
const commits = output('rev-list', '--all').split('\n')
const refs = output(
  'for-each-ref',
  '--format=%(refname)',
  'refs/remotes',
  'refs/heads',
  'refs/tags',
).split('\n')
const ids = output('rev-list', '--objects', '--all').split('\n')
const assets = new Set(),
  scanned = new Set(),
  problems = new Set()
function scan(key, s) {
  for (const rule of rulesHit(s)) problems.add(key.slice(0, 10) + ' ' + rule)
}
let textBytes = 0
for (const row of ids) {
  const idx = row.indexOf(' ')
  if (idx < 0) continue
  const id = row.slice(0, idx),
    path = row.slice(idx + 1)
  if (!path) continue
  if (reject.test(path)) problems.add(id.slice(0, 10) + ' private path')
  if (/\.(?:png|gif|ico|webp|icns|zip|gz|exe|dmg|deb)$/i.test(path)) {
    assets.add(id)
    continue
  }
  if (output('cat-file', '-t', id) !== 'blob') continue
  const raw = git('cat-file', 'blob', id)
  if (raw.includes(0)) problems.add(id.slice(0, 10) + ' unexpected binary')
  scan(id, raw.toString('utf8'))
  scanned.add(id)
  textBytes += raw.length
}
let releases = 0
for (const rev of commits) {
  scan(rev, output('show', '-s', '--format=%B', rev))
  const paths = output('ls-tree', '-r', '--name-only', rev).split('\n')
  if (paths.some((path) => reject.test(path))) problems.add(rev.slice(0, 10) + ' private filename')
  if (!paths.includes('SHA256SUMS.txt')) continue
  for (const path of paths.filter((x) => /^SHA256SUMS.*\.txt$/.test(x))) {
    for (const record of output('show', rev + ':' + path).split(/\r?\n/)) {
      const match = record.match(/^([a-f0-9]{64})  (MCP-Harbor-Desktop-[a-zA-Z0-9_.-]+)$/i)
      assert(match && paths.includes(match[2]), 'Invalid historical release record ' + rev.slice(0, 10))
      const actual = createHash('sha256')
        .update(git('show', rev + ':' + match[2]))
        .digest('hex')
      assert.equal(actual, match[1].toLowerCase(), 'Release checksum mismatch ' + rev.slice(0, 10))
      releases++
    }
  }
}
for (const f of output('ls-files', '.github/workflows').split('\n')) {
  if (!f) continue
  const yaml = output('show', 'HEAD:' + f)
  assert(
    !/pull_request_target|secrets\.|permissions:\s*write-all|contents:\s*write/.test(yaml),
    'Inspect privilege change in ' + f,
  )
  for (const [, ref] of yaml.matchAll(/\buses:\s*([^\s]+)/g))
    assert(/@[a-f0-9]{40}$/.test(ref), 'Unpinned action in ' + f)
}
console.log(
  JSON.stringify({
    refs: refs.length,
    commits: commits.length,
    textBlobs: scanned.size,
    textBytes,
    binaryBlobs: assets.size,
    releaseRecords: releases,
    findings: problems.size,
  }),
)
for (const e of problems) console.error(e)
if (problems.size) process.exitCode = 1
