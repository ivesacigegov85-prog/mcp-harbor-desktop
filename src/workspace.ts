import type { ReactNode, RefObject } from 'react'
import type { Filters } from './Store'
import type { Catalog, Listing } from './api'
import {
  type View,
  type Page,
  type Prefs,
  type Sample,
  type Server,
  type Report,
  type InstallPlan,
} from './api'
import type { Translate } from './i18n'
export interface Callout {
  title: string
  body: ReactNode
  danger?: boolean
  label?: string
}
export interface Editor {
  server: Server
  install?: boolean
  requirements?: string
  source?: string
  requiredArgs?: number
}
export type Action = 'start' | 'restart' | 'stop' | 'check' | 'remove' | 'rollback'
export type RouteHint = {
  query?: string
  tab?: 'saved' | 'local' | 'offline'
  clients?: string[]
  serverIds?: string[]
  tool?: { id: string; name: string }
  task?: 'export' | 'import' | 'backups'
}
export interface BrowseSession {
  source: string
  term: string
  result?: Catalog
  compare: Listing[]
  filter: string
  filters: Filters
  scroll: number
}
export interface AppState {
  browse: RefObject<BrowseSession | undefined>
  hint?: RouteHint
  ask: (draft?: string) => void
  t: Translate
  view: View
  page: Page
  samples: Sample[]
  report?: Report
  doctorBusy: boolean
  focus: string
  setFocus: (id: string) => void
  navigate: (page: Page, id?: string, hint?: RouteHint) => void
  notify: (text: string, bad?: boolean) => void
  error: (e: unknown) => void
  confirm: (data: Callout) => Promise<boolean>
  edit: (args?: Editor) => void
  refresh: () => Promise<void>
  prefs: (prefs: Partial<Prefs>) => Promise<void>
  changeProfile: (id: string) => Promise<void>
  run: (action: Action, s: Server | Server[]) => Promise<boolean>
  doctor: (ids?: string[]) => Promise<void>
  update: () => Promise<void>
  updating: boolean
  install: (plan: InstallPlan) => Promise<void>
  downloads: () => void
}
