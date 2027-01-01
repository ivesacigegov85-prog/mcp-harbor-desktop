import { execFileSync } from 'node:child_process'
import { readFileSync, mkdirSync } from 'node:fs'
import { createHash } from 'node:crypto'

export const win = process.platform === 'win32'
export const mac = process.platform === 'darwin'
export const { version } = JSON.parse(readFileSync('package.json'))
export const name = 'MCP-Harbor-Desktop-' + version
export const execute = (command, args, options = {}) =>
  execFileSync(command, args, { stdio: 'inherit', windowsHide: true, ...options })
export const output = (command, ...args) =>
  execute(command, args, {
    encoding: 'utf8',
    stdio: ['ignore', 'pipe', 'inherit'],
    maxBuffer: 16 * 1024 * 1024,
  }).trim()
export const checksum = (file) => createHash('sha256').update(readFileSync(file)).digest('hex')
export const script = (...args) => execute(process.execPath, [process.env.npm_execpath, ...args])
export const buildUI = () => script('build')
mkdirSync('build', { recursive: true })
