import { useEffect, useState, useRef, useCallback, type ReactNode } from 'react'
import {
  Sparkles,
  LayoutDashboard,
  Compass,
  Server,
  PanelsTopLeft,
  FlaskConical,
  Stethoscope,
  ScrollText,
  Settings as Gear,
  ChevronRight,
  Plus,
  PanelLeft,
  Search,
  Sun,
  Moon,
  Languages,
  Check,
  ShieldCheck,
  ChevronsUpDown,
  CircleAlert,
  ArrowUpRight,
  CornerDownLeft,
  X,
  CheckCircle2,
} from 'lucide-react'
import {
  api,
  empty,
  type Server as Item,
  type Page,
  type View,
  type Report,
  type Sample,
  type Prefs,
  launch,
} from './api'
import { type Action, type Editor, type AppState, type Callout } from './workspace'
import { Context, IconBtn, logo, Modal, ServerName, Btn, Confirm, Spinner, Info } from './ui'
import { problem, translate } from './i18n'
import { Overview, Servers } from './Servers'
import { Assistant } from './Assistant'
import type { RouteHint } from './workspace'
import { Discover } from './Discover'
import { Playground } from './Playground'
import { Clients } from './Clients'
import { Diagnostics, Logs, Settings } from './Settings'
import { ServerEditor } from './Editor'
import { useDownloads, Downloads, TransfersButton } from './Downloads'

const sections = [
  ['overview', LayoutDashboard, '概览', 'Overview'],
  ['discover', Compass, '发现', 'Discover'],
  ['servers', Server, '我的服务', 'My Servers'],
  ['clients', PanelsTopLeft, '客户端', 'Clients'],
  ['playground', FlaskConical, '调试工作台', 'Playground'],
  ['diagnostics', Stethoscope, '诊断', 'Diagnostics'],
  ['logs', ScrollText, '日志', 'Logs'],
  ['settings', Gear, '设置', 'Settings'],
] as const
const screens: Record<Page, () => ReactNode> = {
  overview: Overview,
  discover: Discover,
  servers: Servers,
  clients: Clients,
  playground: Playground,
  diagnostics: Diagnostics,
  logs: Logs,
  settings: Settings,
}

export function App() {
  const [assistant, setAssistant] = useState<string>()
  const [hint, setHint] = useState<RouteHint>()
  const [visit, setVisit] = useState(0)
  const [view, setView] = useState<View>()
  const preferenceWrites = useRef<Promise<Prefs | undefined>>(Promise.resolve(undefined))
  const [page, setPage] = useState<Page>('overview'),
    [focus, setFocus] = useState('')
  const [compact, setCompact] = useState(false),
    [profileOpen, setProfileOpen] = useState(false)
  const [searchOpen, setSearchOpen] = useState(false),
    [query, setQuery] = useState('')
  const [editor, setEditor] = useState<Editor>()
  const [toast, setToast] = useState<{ text: string; bad: boolean }>()
  const [question, setQuestion] = useState<Callout>()
  const [samples, setSamples] = useState<Sample[]>([])
  const [report, setReport] = useState<Report>(),
    [doctorBusy, setDoctorBusy] = useState(false)
  const [updating, setUpdating] = useState(false),
    [offline, setOffline] = useState<Error>()
  const [prefersDark, setPrefersDark] = useState(() => matchMedia('(prefers-color-scheme:dark)').matches)
  const scroll = useRef<HTMLElement>(null),
    request = useRef<(ok: boolean) => void>(() => {}),
    seq = useRef(0),
    lastActive = useRef(''),
    lastSample = useRef(0)
  const opened = !!view
  useEffect(() => {
    if (!opened) return
    const frame = requestAnimationFrame(() => void api('opened').catch(() => {}))
    return () => cancelAnimationFrame(frame)
  }, [opened])
  const lang = view?.prefs.language ?? 'zh',
    t = translate(lang)
  const dark = view?.prefs.theme === 'dark' || (view?.prefs.theme === 'system' && prefersDark)
  const notify = (text: string, bad = false) => setToast({ text, bad })
  const error = (e: unknown) => notify(problem(e, t), true)
  const confirm = (data: Callout) =>
    new Promise<boolean>((resolve) => {
      request.current = resolve
      setQuestion(data)
    })
  const refresh = useCallback(async () => {
    const version = ++seq.current
    try {
      const state = await api<View>('view')
      if (version !== seq.current) return
      setView(state)
      setOffline(undefined)
      if (lastActive.current !== state.active) {
        lastActive.current = state.active
        setSamples([])
        setHint(undefined)
        setAssistant(undefined)
        setReport(undefined)
        setFocus('')
        lastSample.current = 0
      }
      const at = Date.now()
      if (at - lastSample.current > 1300) {
        lastSample.current = at
        const local = Object.values(state.stats).filter((s) => s.pid)
        const cpu =
          local.length && local.every((s) => s.cpu != null)
            ? local.reduce((a, s) => a + s.cpu!, 0)
            : undefined
        const memory =
          local.length && local.every((s) => s.rss != null)
            ? local.reduce((a, s) => a + s.rss!, 0)
            : undefined
        setSamples((prev) => [...prev.filter((x) => at - x.at <= 60_000), { at, cpu, memory }])
      }
    } catch (e) {
      if (version === seq.current) setOffline(e instanceof Error ? e : new Error('internal'))
    }
  }, [])
  const transfers = useDownloads(t, view?.active ?? '', refresh, notify)
  useEffect(() => {
    void refresh()
    const timer = setInterval(() => {
      if (!document.hidden) void refresh()
    }, 2000)
    const change = () => void refresh()
    const media = matchMedia('(prefers-color-scheme:dark)')
    const theme = () => setPrefersDark(media.matches)
    media.addEventListener('change', theme)
    document.addEventListener('visibilitychange', change)
    return () => {
      clearInterval(timer)
      document.removeEventListener('visibilitychange', change)
      media.removeEventListener('change', theme)
    }
  }, [refresh])
  useEffect(() => {
    document.documentElement.dataset.theme = dark ? 'dark' : 'light'
    document.documentElement.lang = lang === 'zh' ? 'zh-CN' : lang
  }, [dark, lang])
  useEffect(() => {
    if (toast) {
      const id = setTimeout(() => setToast(undefined), toast.bad ? 6200 : 2900)
      return () => clearTimeout(id)
    }
  }, [toast])
  useEffect(() => {
    const key = (e: KeyboardEvent) => {
      if (e.key === 'Escape') {
        setProfileOpen(false)
        return
      }
      if (!(e.ctrlKey || e.metaKey) || document.querySelector('dialog[open]')) return
      const k = e.key.toLowerCase()
      if (k === 'i') {
        e.preventDefault()
        setAssistant('')
      }
      if (k === 'j') {
        e.preventDefault()
        transfers.show()
      }
      if (k === 'k') {
        e.preventDefault()
        setQuery('')
        setSearchOpen(true)
      }
      if (k === 'n') {
        e.preventDefault()
        setEditor({ server: { ...empty } })
      }
      if (k === ',') {
        e.preventDefault()
        setFocus('')
        setHint(undefined)
        setPage('settings')
      }
      if (/^[1-8]$/.test(k)) {
        e.preventDefault()
        setFocus('')
        setHint(undefined)
        setPage(sections[Number(k) - 1][0])
      }
    }
    window.addEventListener('keydown', key)
    return () => window.removeEventListener('keydown', key)
  }, [])
  useEffect(() => {
    scroll.current?.scrollTo(0, 0)
  }, [page])
  if (!view)
    return (
      <div className="startup">
        <img src={logo} />
        <h1>MCP Harbor</h1>
        {offline ? (
          <>
            <p>{problem(offline, t)}</p>
            <p>{problem(offline, translate('en'))}</p>
            <Btn onClick={refresh}>{t('重试', 'Retry')}</Btn>
          </>
        ) : (
          <Spinner />
        )}
      </div>
    )
  const active = view.profiles.find((x) => x.id === view.active)!
  const navigate = (p: Page, id = '', next?: RouteHint) => {
    setHint(next)
    if (next || hint || (p === page && id !== focus)) setVisit((x) => x + 1)
    setToast(undefined)
    setFocus(id)
    setPage(p)
    setSearchOpen(false)
    setProfileOpen(false)
  }
  const edit = (args?: Editor) => {
    setEditor(args ?? { server: { ...empty } })
    setSearchOpen(false)
  }
  async function prefs(change: Partial<Prefs>) {
    // The bridge stores a complete record. Merge each edit into the last successful
    // write, even when another control is clicked before the next view arrives.
    const current = view!.prefs
    preferenceWrites.current = preferenceWrites.current.then(async (saved) => {
      const next = { ...(saved ?? current), ...change }
      try {
        await api('preferences', { prefs: next })
        return next
      } catch (e) {
        error(e)
        return saved
      }
    })
    await preferenceWrites.current
    await refresh()
  }
  async function changeProfile(id: string) {
    setProfileOpen(false)
    if (id === view!.active) return
    if (
      Object.values(view!.stats).some((x) => x.state === 'running') &&
      !(await confirm({
        title: t('切换配置方案？', 'Switch profile?'),
        body: t(
          '切换会停止当前方案中由 Harbor 启动的服务。不会更改客户端文件。',
          'Harbor will stop its running servers. Client files remain unchanged.',
        ),
      }))
    )
      return
    try {
      await api('profile', { id })
      await refresh()
      navigate('overview')
    } catch (e) {
      error(e)
    }
  }
  async function run(action: Action, server: Item | Item[]) {
    const list = Array.isArray(server) ? server : [server]
    const names: Record<Action, string> = {
      start: t('启动', 'Start'),
      restart: t('重启', 'Restart'),
      stop: t('停止', 'Stop'),
      check: t('连接测试', 'Test connection'),
      remove: t('卸载', 'Uninstall'),
      rollback: t('回滚', 'Roll back'),
    }
    const label = names[action]
    const remove = action === 'remove',
      rollback = action === 'rollback'
    const risky = list.some(
      (x) =>
        (!x.builtin || x.review) &&
        action !== 'stop' &&
        (action !== 'check' || view!.stats[x.id].state !== 'running'),
    )
    if (remove || rollback || risky) {
      const content = remove
        ? t(
            '将从此方案移除所选服务及其专属安装目录。外部程序、Docker 镜像和客户端文件保留。',
            'Remove the selected servers and their private install folders. External programs, Docker images and client files stay intact.',
          )
        : rollback
          ? t(
              '恢复到上一个通过协议检查的版本，包括当时的凭据。需重新启动服务。',
              'Restore the previous verified version and its protected variables. Start the server again afterward.',
            )
          : t(
              '本地命令以当前用户权限运行，可能下载软件。远程连接会发送已配置的请求头。请只运行你信任的服务。',
              'Local commands run as your user and may download software. Remote endpoints receive configured headers. Run trusted servers only.',
            )
      if (
        !(await confirm({
          title: label + ' · ' + (list.length === 1 ? list[0].name : list.length),
          label,
          danger: remove,
          body: (
            <>
              <Info warn>{content}</Info>
              {list.map((x) => (
                <div key={x.id} className="review-row">
                  <b>{x.name}</b>
                  <code>{launch(x)}</code>
                  {x.vars.length > 0 && <small>{x.vars.map((v) => v.name).join(', ')}</small>}
                </div>
              ))}
            </>
          ),
        }))
      )
        return false
    }
    let done = 0,
      reason: unknown
    for (const s of list) {
      try {
        await api(action, { id: s.id, confirmed: true })
        done++
      } catch (e) {
        reason = e
      }
    }
    await refresh()
    if (reason) {
      notify((list.length > 1 ? done + '/' + list.length + ' · ' : '') + problem(reason, t), true)
      return false
    }
    notify(label + ' · ' + (list.length === 1 ? list[0].name : done) + ' ✓')
    return true
  }
  async function doctor() {
    if (doctorBusy) return
    const servers = view!.servers.filter(
      (x) => !x.builtin && !x.review && view!.stats[x.id].state !== 'running',
    )
    if (
      servers.length &&
      !(await confirm({
        title: t('运行 MCP Doctor', 'Run MCP Doctor'),
        label: t('运行诊断', 'Run checks'),
        body: (
          <>
            <Info warn>
              {t(
                '会临时启动这些服务并查询能力，随后关闭测试连接。不会调用工具。',
                'Starts these servers temporarily and lists capabilities, then closes test connections. No tools are called.',
              )}
            </Info>
            {servers.map((s) => (
              <code key={s.id}>{launch(s)}</code>
            ))}
          </>
        ),
      }))
    )
      return
    navigate('diagnostics')
    setDoctorBusy(true)
    try {
      const data = await api<Report>('doctor', { confirmed: true })
      setReport(data)
      await refresh()
    } catch (e) {
      error(e)
    } finally {
      setDoctorBusy(false)
    }
  }
  async function update() {
    if (updating) return
    transfers.show()
    setUpdating(true)
    try {
      const issues = await api<Record<string, string>>('updates')
      await refresh()
      const count = Object.keys(issues).length
      notify(
        count
          ? t('有 ' + count + ' 个版本需手动核对。', 'Check ' + count + ' versions manually.')
          : t('已检查托管软件包的版本。', 'Managed package versions checked.'),
        !!count,
      )
    } catch (e) {
      error(e)
    } finally {
      setUpdating(false)
    }
  }
  const ctx: AppState = {
    hint,
    ask: (draft = '') => setAssistant(draft),
    t,
    view,
    page,
    navigate,
    focus,
    setFocus,
    notify,
    error,
    confirm,
    edit,
    prefs,
    changeProfile,
    run,
    doctor,
    update,
    updating,
    install: transfers.install,
    downloads: transfers.show,
    samples,
    refresh,
    report,
    doctorBusy,
  }
  const Current = screens[page]
  const sec = sections.find((x) => x[0] === page)!
  const title = t(sec[2], sec[3])
  const nav = (x: (typeof sections)[number]) => {
    const [key, Icon, zh, en] = x
    return (
      <button
        key={key}
        className={'nav-btn ' + (page === key ? 'active' : '')}
        aria-current={page === key ? 'page' : undefined}
        onClick={() => navigate(key)}
        title={t(zh, en)}
      >
        <Icon />
        <span>{t(zh, en)}</span>
        {key === 'servers' && <em>{view.servers.length}</em>}
      </button>
    )
  }
  const results = view.servers.filter((s) =>
    (s.name + ' ' + s.tags.join(' ') + ' ' + s.key).toLowerCase().includes(query.toLowerCase()),
  )
  const pages = sections.filter((s) => s.slice(2).join(' ').toLowerCase().includes(query.toLowerCase()))
  return (
    <Context.Provider value={ctx}>
      <div className={'shell ' + (compact ? 'compact' : '')}>
        <aside>
          <button className="brand" onClick={() => navigate('overview')}>
            <img src={logo} />
            <span>MCP Harbor</span>
          </button>
          <div className="profile-wrap">
            <button
              className="profile-btn"
              onClick={() => setProfileOpen(!profileOpen)}
              aria-expanded={profileOpen}
              title={active.name}
            >
              <b>{active.name.slice(0, 1).toUpperCase()}</b>
              <span>{active.name}</span>
              <ChevronsUpDown />
            </button>
            {profileOpen && (
              <>
                <div className="dismiss" onClick={() => setProfileOpen(false)} />
                <div className="menu profile-list">
                  {view.profiles.map((p) => (
                    <button key={p.id} onClick={() => changeProfile(p.id)}>
                      {p.name}
                      {view.active === p.id && <Check />}
                    </button>
                  ))}
                  <hr />
                  <button onClick={() => navigate('settings')}>
                    <Plus />
                    {t('管理配置方案', 'Manage profiles')}
                  </button>
                </div>
              </>
            )}
          </div>
          <nav>
            <div className="nav-cap">{t('工作空间', 'Workspace')}</div>
            {sections.slice(0, 4).map(nav)}
            <div className="nav-cap">{t('开发工具', 'Developer')}</div>
            {sections.slice(4, 7).map(nav)}
          </nav>
          <div className="rail-bottom">
            {nav(sections[7])}
            <div className="local-status">
              <ShieldCheck />
              <div>
                <strong>{t('本地存储', 'Local storage')}</strong>
                <small>v{view.version}</small>
              </div>
            </div>
          </div>
        </aside>
        <div className="body">
          <header className="topbar">
            <IconBtn label={t('切换侧栏', 'Toggle sidebar')} onClick={() => setCompact(!compact)}>
              <PanelLeft />
            </IconBtn>
            <i className="divider" />
            <span className="crumb">{active.name}</span>
            <ChevronRight className="chev" />
            <strong>{title}</strong>
            <div className="flex-1" />
            <button
              className="search-trigger"
              onClick={() => {
                setQuery('')
                setSearchOpen(true)
              }}
            >
              <Search />
              {t('搜索服务与页面', 'Search servers & pages')}
              <kbd>{view.platform.startsWith('darwin') ? '⌘ K' : 'Ctrl K'}</kbd>
            </button>
            <Btn
              className="assistant-open"
              aria-label={t('AI 助手', 'AI assistant')}
              title={
                t('AI 助手', 'AI assistant') +
                ' · ' +
                (view.platform.startsWith('darwin') ? '⌘ I' : 'Ctrl I')
              }
              onClick={() => setAssistant('')}
            >
              <Sparkles />
              <span>{t('AI 助手', 'Ask Harbor')}</span>
            </Btn>
            <TransfersButton center={transfers} />
            <IconBtn
              label={t('Switch to English', '切换到中文')}
              onClick={() => prefs({ language: lang === 'zh' ? 'en' : 'zh' })}
            >
              <Languages />
            </IconBtn>
            <IconBtn
              label={t('切换主题', 'Toggle theme')}
              onClick={() => prefs({ theme: dark ? 'light' : 'dark' })}
            >
              {dark ? <Sun /> : <Moon />}
            </IconBtn>
          </header>
          <main ref={scroll}>
            <div className="container-inner" key={page + view.active + visit}>
              {offline && <Info warn>{problem(offline, t)}</Info>}
              <Current />
            </div>
          </main>
        </div>
        {assistant !== undefined && (
          <Assistant key={view.active} draft={assistant} close={() => setAssistant(undefined)} />
        )}
        {transfers.open && <Downloads center={transfers} />}
        {editor && <ServerEditor data={editor} close={() => setEditor(undefined)} />}
        {searchOpen && (
          <Modal title={t('快速查找', 'Quick search')} close={() => setSearchOpen(false)} size="small">
            <input
              autoFocus
              value={query}
              onChange={(e) => setQuery(e.target.value)}
              placeholder={t('输入服务名称或页面…', 'Type a server or page…')}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && !e.nativeEvent.isComposing) {
                  if (results[0]) navigate('servers', results[0].id)
                  else if (pages[0]) navigate(pages[0][0])
                }
              }}
            />
            <div className="palette">
              {results.slice(0, 6).map((x) => (
                <button key={x.id} onClick={() => navigate('servers', x.id)}>
                  <ServerName server={x} />
                  <CornerDownLeft />
                </button>
              ))}
              {pages.map(([k, Icon, zh, en]) => (
                <button key={k} onClick={() => navigate(k)}>
                  <Icon />
                  {t(zh, en)}
                  <ArrowUpRight />
                </button>
              ))}
              <button onClick={() => edit()}>
                <Plus />
                {t('添加服务', 'Add server')}
                <kbd>{view.platform.startsWith('darwin') ? '⌘ N' : 'Ctrl N'}</kbd>
              </button>
            </div>
          </Modal>
        )}
        {question && (
          <Confirm
            data={question}
            done={(ok) => {
              setQuestion(undefined)
              request.current(ok)
            }}
          />
        )}
        {toast && (
          <div className={'toast ' + (toast.bad ? 'bad' : '')} role="status">
            {toast.bad ? <CircleAlert /> : <CheckCircle2 />}
            <span>{toast.text}</span>
            <IconBtn label={t('关闭', 'Dismiss')} onClick={() => setToast(undefined)}>
              <X />
            </IconBtn>
          </div>
        )}
      </div>
    </Context.Provider>
  )
}
