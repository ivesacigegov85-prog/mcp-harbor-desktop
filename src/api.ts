export type Locale = string
export type Page =
  | 'overview'
  | 'discover'
  | 'servers'
  | 'clients'
  | 'playground'
  | 'diagnostics'
  | 'logs'
  | 'settings'
export type Transport = 'stdio' | 'http' | 'sse'
export type State = 'running' | 'stopped' | 'busy' | 'error'
export type Prefs = { language: Locale; theme: 'light' | 'system' | 'dark'; tray: boolean }
export interface Variable {
  name: string
  value?: string
  required?: boolean
  set?: boolean
  hint?: string
}
export interface Package {
  kind: 'npm' | 'pypi' | 'oci'
  name: string
  version: string
  entry?: string
  origin?: string
  slot?: string
}
export interface Server {
  id: string
  key: string
  name: string
  group: string
  favorite: boolean
  tags: string[]
  transport: Transport
  command: string
  args: string[]
  url: string
  vars: Variable[]
  builtin?: string
  package?: Package
  origin?: string
  review?: boolean
  legacy?: boolean
}
export const empty: Server = {
  id: '',
  key: '',
  name: '',
  group: '',
  tags: [],
  favorite: false,
  transport: 'stdio',
  command: '',
  url: '',
  args: [],
  vars: [],
}
export interface Status {
  state: State
  started?: number
  checked?: number
  protocol?: string
  version?: string
  count: number
  ms: number
  error?: string
  errors: number
  pid?: number
  cpu?: number
  rss?: number
  previous?: number
  update?: string
  updateIssue?: string
  updateChecked?: number
  previousVersion?: string
  missing?: string[]
}
export interface Event {
  time: number
  id: string
  code: string
  level: string
  detail?: string
  ms?: number
}
export type Bookmark = { source: string; name: string }
export interface Profile {
  saved?: Bookmark[]
  id: string
  name: string
}
export interface Snapshot extends Profile {
  when: number
}
export type Change = { key: string; before?: Server; after?: Server; secretsChanged: boolean }
export type View = {
  revision: number
  savedSearches?: string[]
  assistantKeySet: boolean
  version: string
  platform: string
  active: string
  profiles: Profile[]
  snapshots: Snapshot[]
  servers: Server[]
  stats: Record<string, Status>
  events: Event[]
  prefs: Prefs
}
export type Runtime = { name: string; version: string; arch?: string; path: string; available: boolean }
export type Client = {
  id: string
  name: string
  path: string
  detected: boolean
  exists: boolean
  keys: string[]
  problem?: string
  format: string
  transports: Transport[]
}
export type Backup = {
  id: string
  when: number
  client: string
  path: string
  existed: boolean
  removal?: boolean
  changed?: boolean
  added: string
}
export type Diff = {
  id: string
  name: string
  path: string
  added: string
  created: boolean
  problem?: string
}
export type Plan = { token: string; changes: Diff[]; ready: boolean }
export type Schema = {
  type?: string
  properties?: Record<string, Schema>
  required?: string[]
  description?: string
  enum?: unknown[]
  default?: unknown
  items?: Schema
  [key: string]: unknown
}
export type Cap = {
  name: string
  description?: string
  uri?: string
  schema?: Schema
  readOnly?: boolean
}
export type Inspection = {
  tools: Cap[]
  resources: Cap[]
  prompts: Cap[]
  protocol: string
  version: string
  name: string
  ms: number
  checked: number
  hasTools: boolean
}
export type ResponseBody = { body: string; ms: number; failed: boolean }
export type Finding = {
  id: string
  problem: string
  missing: string[]
  transport: string
  protocol: string
  version: string
  tools: number
  hasTools: boolean
  ms: number
}
export type Report = {
  when: number
  platform: string
  version: string
  results: Finding[]
  runtimes: Runtime[]
  clients: Record<string, string>
}
export type Field = {
  name: string
  valueHint: string
  description: string
  isRequired: boolean
  isSecret: boolean
  type: string
  value: string
}
export type Artifact = {
  identifier: string
  version: string
  registryType: string
  registryBaseUrl: string
  transport: { type: string }
  environmentVariables: Field[]
  packageArguments: Field[]
  runtimeArguments: Field[]
}
export type Remote = { type: string; url: string; headers: Field[] }
export type Listing = {
  page?: { cached: boolean; fetched: number; source: string }
  name: string
  title: string
  description: string
  version: string
  repository: { url: string }
  packages: Artifact[]
  remotes: Remote[]
  license?: string
  stars?: number
}
export type Catalog = {
  items: Listing[]
  source: string
  cursor: string
  link: string
  cached: boolean
  fetched: number
}
export type Requirements = {
  source: string
  engine: string
  platforms: string[]
  architectures: string[]
  npmEngine?: string
  license: string
  latest: string
}
export type InstallPlan = {
  commands: { file: string; args: string[] }[]
  token: string
  folder: string
  meta: Requirements
  runtimes: Runtime[]
  issues: string[]
  server: Server
}
export type Migration = {
  saved?: Bookmark[]
  servers: Server[]
  name: string
  from: string
  checks: Record<string, string[]>
}
export type Sample = { at: number; cpu?: number; memory?: number }
const harness =
  import.meta.env.MODE === 'harness'
    ? document.querySelector<HTMLMetaElement>('meta[name="harbor-harness"]')?.content
    : undefined
async function native<T>(name: string, ...args: unknown[]): Promise<T> {
  const { Call } = await import('@wailsio/runtime')
  return Call.ByName('main.Bridge.' + name, ...args)
}
export async function api<T = void>(action: string, args: Record<string, unknown> = {}): Promise<T> {
  const response: { value: T; error?: string } = harness
    ? await fetch('/__testRPC', {
        method: 'POST',
        headers: { 'X-Harbor-Test': harness, 'Content-Type': 'application/json' },
        body: JSON.stringify({ action, args }),
      }).then((r) => r.json())
    : await native('Invoke', action, JSON.stringify(args))
  if (response.error) throw new Error(response.error)
  return response.value
}
export function openLink(url: string) {
  if (!url.startsWith('https://')) return
  if (harness) window.open(url, '_blank', 'noopener,noreferrer')
  else void native('OpenLink', url)
}
export async function saveDocument(kind: 'profile' | 'doctor', data: string) {
  if (!harness) {
    const answer = await native<string>('SaveDocument', kind, data)
    if (answer === 'cancel') return false
    if (answer !== 'ok') throw Error(answer)
  } else {
    const link = document.createElement('a')
    link.href = URL.createObjectURL(new Blob([data], { type: 'application/json' }))
    link.download = 'harbor-' + kind + '.json'
    link.click()
    setTimeout(() => URL.revokeObjectURL(link.href), 800)
  }
  return true
}
export const pretty = (obj: unknown) => JSON.stringify(obj, null, 2)
export const words = (list: string[]) =>
  list.map((p) => (/[\s"']/.test(p) ? JSON.stringify(p) : p)).join(' ')
export function launch(s: Server) {
  if (s.builtin) return 'MCP Harbor Desktop --builtin ' + s.builtin
  if (s.transport !== 'stdio') return s.url
  if (s.package)
    return words([s.package.kind + ':' + s.package.name + '@' + s.package.version, ...(s.args ?? [])])
  return words([s.command, ...(s.args ?? [])])
}
export function uid(name: string) {
  return name
    .toLowerCase()
    .replace(/[^a-z0-9_-]+/g, '-')
    .replace(/^[-_]+|[-_]+$/g, '')
    .slice(0, 64)
}
export const brief = (ms?: number) => (ms === undefined ? '—' : (ms === 0 ? '<1' : ms) + ' ms')
export const memory = (bytes?: number) =>
  bytes === undefined ? '—' : (bytes / 1048576).toFixed(1) + ' MiB'
export function uptime(start?: number) {
  if (!start) return '—'
  const s = Math.floor((Date.now() - start) / 1000)
  if (s < 60) return s + 's'
  if (s < 3600) return Math.floor(s / 60) + 'm ' + (s % 60) + 's'
  return Math.floor(s / 3600) + 'h ' + Math.floor((s % 3600) / 60) + 'm'
}
export function stamp(time?: number, full = false) {
  if (!time) return '—'
  const date = new Date(time)
  return (
    (full ? date.toLocaleDateString() + ' ' : '') + date.toLocaleTimeString('en-GB', { hour12: false })
  )
}
export const transport = (t: Transport) => ({ stdio: 'stdio', http: 'Streamable HTTP', sse: 'SSE' })[t]
