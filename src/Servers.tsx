import { useState, useEffect } from 'react'
import {
  Server as Rack,
  Activity,
  TriangleAlert,
  ArrowUpCircle,
  Plus,
  ArrowRight,
  Play,
  Square,
  RefreshCw,
  Settings2,
  MoreHorizontal,
  Heart,
  Trash2,
  RotateCcw,
  Stethoscope,
  FlaskConical,
  Power,
  Network,
  Check,
  Terminal,
  ChevronRight,
  Clock,
  PlugZap,
  DownloadCloud,
  Cpu,
  MemoryStick,
  ExternalLink,
  Copy,
  History,
} from 'lucide-react'
import {
  api,
  brief,
  type Event,
  launch,
  memory,
  stamp,
  type Server,
  type State,
  transport,
  uptime,
} from './api'
import {
  Btn,
  IconBtn,
  useApp,
  Section,
  Empty,
  Heading,
  ServerName,
  StatusBadge,
  Spinner,
  SearchBox,
  Modal,
  Info,
  CheckBox,
} from './ui'
import { eventName, problem } from './i18n'

function UpdateButton() {
  const { view, t, updating, update } = useApp()
  const available = view.servers.some((s) => s.package?.slot && !s.review)
  return (
    <Btn
      onClick={update}
      disabled={!available || updating}
      title={
        available
          ? t('向包源查询版本', 'Query package registries')
          : t('尚未安装托管软件包', 'No managed packages')
      }
    >
      <RefreshCw className={updating ? 'spinner' : ''} />
      {t('检查更新', 'Check updates')}
    </Btn>
  )
}
export function EventList({ events, compact = false }: { events: Event[]; compact?: boolean }) {
  const { view, t } = useApp()
  if (!events.length)
    return (
      <Empty
        title={t('还没有记录', 'No events yet')}
        info={t(
          '启动服务或运行诊断后，记录会显示在这里。',
          'Start a server or run a diagnostic to see activity.',
        )}
        icon={<Clock />}
      />
    )
  return (
    <div className={compact ? 'timeline' : 'log-table'}>
      {events.map((e, i) => {
        const name = view.servers.find((x) => x.id === e.id)?.name
        const desc = e.code === 'error' && e.detail ? problem(e.detail, t) : e.detail
        const Icon =
          e.level === 'error'
            ? TriangleAlert
            : e.code === 'stop'
              ? Square
              : ['tool', 'resource', 'prompt'].includes(e.code)
                ? Terminal
                : e.code === 'doctor'
                  ? Stethoscope
                  : e.code === 'start'
                    ? Play
                    : e.code === 'save'
                      ? Settings2
                      : Check
        return (
          <div key={e.time + ':' + i} className={'event-row ' + e.level}>
            <span className="event-ico">
              <Icon />
            </span>
            <div className="event-info">
              <strong>{eventName(e.code, t)}</strong>
              <small title={desc}>{[name, desc].filter(Boolean).join(' · ') || 'MCP Harbor'}</small>
            </div>
            {!compact && (
              <>
                <span className={'level ' + e.level}>{e.level}</span>
                <span>{brief(e.ms)}</span>
              </>
            )}
            <time>{stamp(e.time, !compact)}</time>
          </div>
        )
      })}
    </div>
  )
}
function Resources() {
  const { t, samples, view } = useApp()
  const current = samples.at(-1)
  const n = Object.values(view.stats).filter((s) => !!s.pid).length
  function chart(kind: 'cpu' | 'memory') {
    const cpu = kind === 'cpu'
    const rows = samples.filter((v) => v[kind] != null)
    const max = Math.max(...rows.map((v) => v[kind]!), 1) * 1.18
    const end = current?.at ?? Date.now()
    const points = rows.map((v) => [(1 - (end - v.at) / 60000) * 320, 56 - (52 * v[kind]!) / max])
    const line = points.map((p) => p.join(',')).join(' ')
    const value = current?.[kind]
    return (
      <div className={'metric-chart ' + kind}>
        <div className="metric-name">
          {cpu ? <Cpu /> : <MemoryStick />}
          {cpu ? 'CPU' : t('内存', 'Memory')}
          <b>{value == null ? '—' : cpu ? value.toFixed(1) + '%' : memory(value)}</b>
        </div>
        <div className="plot">
          <svg preserveAspectRatio="none" viewBox="0 0 320 64" aria-hidden>
            <defs>
              <linearGradient id={kind} x1="0%" y1="0%" x2="0%" y2="100%">
                <stop offset="0%" stopColor="currentColor" stopOpacity=".19" />
                <stop offset="100%" stopColor="currentColor" stopOpacity=".01" />
              </linearGradient>
            </defs>
            {[4, 30, 56].map((y) => (
              <path key={y} d={'M0 ' + y + ' H320'} stroke="var(--line)" strokeDasharray="4 4" />
            ))}
            {points.length > 0 && (
              <>
                <polygon
                  points={points[0][0] + ',64 ' + line + ' ' + points.at(-1)![0] + ',64'}
                  fill={'url(#' + kind + ')'}
                />
                <polyline
                  vectorEffect="non-scaling-stroke"
                  points={line}
                  strokeWidth="2.2"
                  strokeLinejoin="round"
                  strokeLinecap="round"
                  stroke="currentColor"
                  fill="none"
                />
              </>
            )}
          </svg>
          {value == null && <small>{t('等待本地进程', 'No local process')}</small>}
        </div>
        <div className="axis">
          <span>−60 s</span>
          <span>{t('现在', 'Now')}</span>
        </div>
      </div>
    )
  }
  return (
    <Section
      title={t('资源监控', 'Resource usage')}
      action={
        <span className="muted mini">
          {n} {t('个本地进程', 'local processes')}
        </span>
      }
    >
      <div className="charts">
        {chart('cpu')}
        {chart('memory')}
      </div>
    </Section>
  )
}
export function Overview() {
  const { t, view, edit, navigate, doctor, doctorBusy, downloads, ask } = useApp()
  const states = Object.values(view.stats)
  const stats = [
    {
      title: t('已安装服务', 'Installed'),
      value: view.servers.length,
      Icon: Rack,
      key: 'all',
      color: 'blue',
    },
    {
      title: t('正常运行', 'Running'),
      value: states.filter((s) => s.state === 'running').length,
      Icon: Activity,
      key: 'running',
      color: 'green',
    },
    {
      title: t('服务异常', 'Errors'),
      value: states.filter((s) => s.state === 'error').length,
      Icon: TriangleAlert,
      key: 'error',
      color: 'orange',
    },
    {
      title: t('可用更新', 'Updates'),
      value: states.filter((s) => s.update).length,
      Icon: ArrowUpCircle,
      key: 'updates',
      color: 'purple',
    },
  ]
  const list = [...view.servers].sort((a, b) => Number(b.favorite) - Number(a.favorite)).slice(0, 5)
  return (
    <>
      <Heading
        title={t('概览', 'Overview')}
        sub={t('查看当前方案下的服务状态与运行情况。', 'Monitor servers and activity in this profile.')}
      >
        <UpdateButton />
        <Btn className="primary" onClick={() => edit()}>
          <Plus />
          {t('添加服务', 'Add server')}
        </Btn>
      </Heading>
      {list.length === 1 && list[0].builtin === 'toolbox' && !view.stats[list[0].id].checked && (
        <div className="first-tip">
          <div>
            <b>{t('第一次使用？试试内置工具', 'New here? Try a built-in tool')}</b>
            <p>
              {t(
                '免登录、免安装。先核对参数，再让助手统计一段文字。',
                'No account or downloads. Preview a text count, then approve the call.',
              )}
            </p>
          </div>
          <Btn onClick={() => ask(t('统计字数：你好 Harbor', 'Count words: Hello Harbor'))}>
            {t('试用助手', 'Try assistant')}
            <ArrowRight />
          </Btn>
        </div>
      )}
      <div className="stats">
        {stats.map(({ title, value, Icon, key, color }) => (
          <button
            className={'card stat ' + color}
            key={key}
            onClick={() => (key === 'updates' ? downloads() : navigate('servers', key))}
          >
            <div className="tile">
              <Icon />
            </div>
            <div>
              <p>{title}</p>
              <strong>{value}</strong>
            </div>
            <ChevronRight />
          </button>
        ))}
      </div>
      <div className="dashboard">
        <div className="column">
          <Section
            title={t('服务状态', 'Server status')}
            className="status-card"
            action={
              <Btn className="link" onClick={() => navigate('servers')}>
                {t('查看全部', 'View all')}
                <ArrowRight />
              </Btn>
            }
          >
            {list.length ? (
              <>
                <div className="table-head overview-row">
                  <span>{t('服务名称', 'Server')}</span>
                  <span>{t('状态', 'Status')}</span>
                  <span>{t('响应时间', 'Latency')}</span>
                  <span>{t('操作', 'Actions')}</span>
                </div>
                {list.map((s) => (
                  <Row key={s.id} s={s} compact />
                ))}
                <button className="add-row" onClick={() => navigate('discover')}>
                  <span>
                    <Plus />
                  </span>
                  {t('从发现中心添加更多服务', 'Explore the server registry')}
                  <ArrowRight />
                </button>
              </>
            ) : (
              <Welcome />
            )}
          </Section>
          <Resources />
        </div>
        <div className="column">
          <div className="doctor-banner">
            <h2>
              <Stethoscope /> MCP Doctor
            </h2>
            <p>{t('检测配置，排查连接问题', 'Check setup and connections')}</p>
            <Btn onClick={() => doctor()} disabled={doctorBusy}>
              {doctorBusy ? <Spinner /> : <Activity />}
              {doctorBusy ? t('诊断中', 'Checking') : t('运行诊断', 'Run diagnostics')}
            </Btn>
          </div>
          <Section
            title={t('最近活动', 'Recent activity')}
            className="recent"
            action={
              <Btn className="link" onClick={() => navigate('logs')}>
                {t('查看日志', 'All logs')}
                <ArrowRight />
              </Btn>
            }
          >
            <EventList events={view.events.slice(0, 5)} compact />
          </Section>
        </div>
      </div>
    </>
  )
}
function Welcome() {
  const { t, edit, navigate } = useApp()
  return (
    <Empty
      title={t('开始管理 MCP 服务', 'Add your first server')}
      info={t(
        '可从目录安装，或连接已有的本地程序及远程端点。',
        'Install from a registry or connect a local process or URL.',
      )}
    >
      <div className="actions">
        <Btn onClick={() => navigate('discover')}>{t('浏览目录', 'Browse registry')}</Btn>
        <Btn className="primary" onClick={() => edit()}>
          <Plus />
          {t('添加服务', 'Add server')}
        </Btn>
      </div>
    </Empty>
  )
}
function Row({
  s,
  compact = false,
  selected = false,
  toggle,
}: {
  s: Server
  compact?: boolean
  selected?: boolean
  toggle?: () => void
}) {
  const { t, view, run, navigate, edit, refresh, error } = useApp()
  const st = view.stats[s.id],
    running = st.state === 'running'
  const [menu, setMenu] = useState(false),
    [detail, setDetail] = useState(false)
  const [above, setAbove] = useState(false)
  useEffect(() => {
    if (!menu) return
    const escape = (e: KeyboardEvent) => {
      if (e.key === 'Escape') setMenu(false)
    }
    window.addEventListener('keydown', escape)
    return () => window.removeEventListener('keydown', escape)
  }, [menu])
  const favorite = async () => {
    try {
      await api('save', { server: { ...s, favorite: !s.favorite } })
      await refresh()
    } catch (e) {
      error(e)
    }
  }
  const start = (
    <IconBtn
      label={running ? t('停止', 'Stop') : t('启动', 'Start')}
      className={'launch-btn ' + (running ? 'stop' : 'play')}
      disabled={st.state === 'busy'}
      onClick={() => run(running ? 'stop' : 'start', s)}
    >
      {st.state === 'busy' ? <Spinner /> : running ? <Square /> : <Play />}
    </IconBtn>
  )
  const back = () => {
    setDetail(false)
    setMenu(false)
  }
  const update = () => {
    back()
    edit({
      server: { ...s, package: { ...s.package!, version: st.update || s.package!.version } },
      install: true,
    })
  }
  return (
    <div
      className={'server-row ' + (compact ? 'overview-row' : 'long-row') + (selected ? ' chosen' : '')}
    >
      <div className="server-col">
        {!compact && <input aria-label={s.name} type="checkbox" checked={selected} onChange={toggle} />}
        <button className="name-button" onClick={() => setDetail(true)}>
          <ServerName
            server={s}
            sub={[
              s.builtin ? t('内置', 'Built-in') : s.package?.kind,
              transport(s.transport),
              !compact && s.group,
            ]
              .filter(Boolean)
              .join(' · ')}
          />
        </button>
        {s.favorite && <Heart className="favorite" />}
      </div>
      <div>
        <button onClick={() => setDetail(true)} title={st.error ? problem(st.error, t) : st.protocol}>
          <StatusBadge state={st.state} />
        </button>
      </div>
      {!compact && (
        <div className="tagset">
          {s.tags.slice(0, 2).map((v) => (
            <span className="tag" key={v}>
              {v}
            </span>
          ))}
          {s.tags.length > 2 && <small>+{s.tags.length - 2}</small>}
          {st.update && (
            <button className="tag link" onClick={update}>
              {st.update} ↑
            </button>
          )}
        </div>
      )}
      <span className="latency">{brief(st.checked && !st.error ? st.ms : undefined)}</span>
      {!compact && <span className="duration">{uptime(st.started)}</span>}
      <div className="actions row-actions">
        {start}
        <IconBtn label={t('重启', 'Restart')} disabled={!running} onClick={() => run('restart', s)}>
          <RefreshCw />
        </IconBtn>
        <IconBtn
          label={t('更多操作', 'More actions')}
          aria-expanded={menu}
          onClick={(event) => {
            const { top, bottom } = event.currentTarget.getBoundingClientRect()
            setAbove(window.innerHeight - bottom < 380 && top > window.innerHeight - bottom)
            setMenu(!menu)
          }}
        >
          <MoreHorizontal />
        </IconBtn>
        {menu && (
          <>
            <div className="dismiss" onClick={back} />
            <div className={'menu row-menu' + (above ? ' above' : '')} onClick={() => setMenu(false)}>
              <button onClick={() => setDetail(true)}>
                <Rack />
                {t('服务详情', 'Details')}
              </button>
              <button onClick={() => edit({ server: s })}>
                <Settings2 />
                {t('编辑配置', 'Edit')}
              </button>
              <button onClick={favorite}>
                <Heart />
                {s.favorite ? t('取消收藏', 'Unfavorite') : t('收藏', 'Favorite')}
              </button>
              <button onClick={() => run('check', s)}>
                <PlugZap />
                {t('连接测试', 'Test connection')}
              </button>
              <button onClick={() => navigate('playground', s.id)}>
                <FlaskConical />
                {t('调试工作台', 'Playground')}
              </button>
              <button onClick={() => navigate('clients', s.id)}>
                <Network />
                {t('应用到客户端', 'Apply to clients')}
              </button>
              {s.package && (
                <button onClick={update}>
                  <DownloadCloud />
                  {st.update ? t('安装更新', 'Update') : t('重新安装', 'Reinstall')}
                </button>
              )}
              {!!st.previous && (
                <button onClick={() => run('rollback', s)}>
                  <RotateCcw />
                  {t('一键回滚', 'Roll back')}
                </button>
              )}
              <hr />
              <button className="red" onClick={() => run('remove', s)}>
                <Trash2 />
                {t('卸载', 'Uninstall')}
              </button>
            </div>
          </>
        )}
      </div>
      {detail && (
        <Modal
          title={s.name}
          subtitle={s.key}
          close={back}
          footer={
            <>
              <Btn
                onClick={() => {
                  back()
                  edit({ server: s })
                }}
              >
                <Settings2 />
                {t('编辑', 'Edit')}
              </Btn>
              <Btn
                onClick={async () => {
                  back()
                  await run('check', s)
                }}
              >
                <Activity />
                {t('连接测试', 'Test')}
              </Btn>
              <Btn className="primary" onClick={() => navigate('playground', s.id)}>
                <FlaskConical />
                {t('打开工作台', 'Playground')}
              </Btn>
            </>
          }
        >
          <div className="flex items-center justify-between">
            <ServerName server={s} />
            <div className="actions">
              <StatusBadge state={st.state} />
              {start}
            </div>
          </div>
          {st.error && <Info warn>{problem(st.error, t)}</Info>}
          {s.review && <Info warn>{problem('review', t)}</Info>}
          {st.missing?.length && (
            <Info warn>
              {problem('missing', t)} {st.missing.join(', ')}
            </Info>
          )}
          <code>{launch(s)}</code>
          <dl className="facts">
            {[
              [t('协议版本', 'Protocol'), st.protocol],
              [t('服务版本', 'Server version'), st.version || s.package?.version],
              [t('可用工具', 'Tools'), st.checked && !st.error ? st.count : null],
              [t('运行时长', 'Uptime'), uptime(st.started)],
              ['CPU', st.cpu == null ? '—' : st.cpu.toFixed(1) + '%'],
              [t('内存', 'Memory'), memory(st.rss)],
              ['PID', st.pid],
              [t('错误次数', 'Errors'), st.errors],
              [t('最近检查', 'Last check'), stamp(st.checked, true)],
              [t('受保护的变量', 'Protected variables'), s.vars.map((v) => v.name).join(', ') || '—'],
            ].map(([k, v]) => (
              <div key={k}>
                <dt>{k}</dt>
                <dd>{v ?? '—'}</dd>
              </div>
            ))}
          </dl>
          <div className="actions">
            <Btn onClick={() => navigate('clients', s.id)}>
              <ExternalLink />
              {t('分发配置', 'Apply to clients')}
            </Btn>
            <Btn onClick={() => navigate('logs', s.id)}>
              <History />
              {t('查看日志', 'Logs')}
            </Btn>
            {!s.builtin && !s.package && (
              <Btn
                onClick={() => {
                  back()
                  edit({
                    server: {
                      ...s,
                      id: '',
                      key: s.key.slice(0, 56) + '-copy',
                      vars: s.vars.map((v) => ({ ...v, set: false })),
                    },
                  })
                }}
              >
                <Copy />
                {t('复制配置', 'Duplicate')}
              </Btn>
            )}
          </div>
          {!!st.previous && (
            <Btn
              onClick={() => {
                back()
                void run('rollback', s)
              }}
            >
              <RotateCcw />
              {t('回滚至', 'Roll back to')} {stamp(st.previous, true)}
            </Btn>
          )}
          {s.package && (
            <Btn onClick={update}>
              <DownloadCloud />
              {st.update ? t('更新至', 'Update to') + ' ' + st.update : t('重装当前版本', 'Reinstall')}
            </Btn>
          )}
        </Modal>
      )}
    </div>
  )
}
export function Servers() {
  const { view, t, edit, focus, run, navigate, doctor, doctorBusy } = useApp()
  const [query, setQuery] = useState(''),
    [group, setGroup] = useState(''),
    [filter, setFilter] = useState<string>('all'),
    [picked, setPicked] = useState<string[]>([])
  useEffect(() => {
    if (focus) {
      const server = view.servers.find((s) => s.id === focus)
      setQuery(server?.key ?? '')
      setFilter(server ? 'all' : focus)
      setGroup('')
    }
  }, [focus])
  const cols = [
    ['all', t('全部', 'All')],
    ['running', t('运行中', 'Running')],
    ['stopped', t('已停止', 'Stopped')],
    ['error', t('异常', 'Errors')],
    ['updates', t('可用更新', 'Updates')],
    ['favorite', t('已收藏', 'Favorites')],
  ]
  function match(s: Server, f: string | State) {
    const st = view.stats[s.id]
    return (
      f === 'all' ||
      f === st.state ||
      (f === 'favorite' && s.favorite) ||
      (f === 'updates' && !!st.update)
    )
  }
  const list = view.servers
    .filter(
      (s) =>
        match(s, filter) &&
        (!group || s.group === group) &&
        [s.name, s.key, s.group, ...s.tags].join(' ').toLowerCase().includes(query.toLowerCase()),
    )
    .sort((a, b) => Number(b.favorite) - Number(a.favorite))
  const selected = list.filter((s) => picked.includes(s.id))
  const pendingReview = view.servers.filter((s) => s.review)
  return (
    <>
      <Heading
        title={t('我的服务', 'My Servers')}
        sub={t(
          '启动、分组和管理此配置方案中的服务。',
          'Start, organize and manage servers in this profile.',
        )}
      >
        <UpdateButton />
        <Btn className="primary" onClick={() => edit()}>
          <Plus />
          {t('添加服务', 'Add server')}
        </Btn>
      </Heading>
      {pendingReview.length > 0 && (
        <div className="card pad">
          <div className="flex items-center justify-between gap-3">
            <div>
              <h3>
                MCP Migration · {pendingReview.length} {t('个服务待确认', 'pending reviews')}
              </h3>
              <p>
                {t(
                  '核对路径、安装缺少的软件包并补全必填字段。导入的服务不会自动启动。',
                  'Review paths, reinstall missing packages and rebind required fields. Imported servers stay stopped.',
                )}
              </p>
            </div>
            <Btn onClick={() => edit({ server: pendingReview[0] })}>
              <Settings2 />
              {t('核对下一项', 'Review next')}
            </Btn>
          </div>
          <div className="checks mt-3">
            {pendingReview.map((s) => (
              <button key={s.id} className="tag link" onClick={() => edit({ server: s })}>
                {s.name}
                {s.package ? ' · ' + t('安装', 'Install') : ''}
                {view.stats[s.id].missing?.length ? ' · ' + t('缺少字段', 'Missing fields') : ''}
              </button>
            ))}
          </div>
        </div>
      )}
      <div className="toolbar">
        <SearchBox
          value={query}
          onChange={setQuery}
          placeholder={t('搜索名称、ID 或标签', 'Search name, ID or tags')}
        />
        <select aria-label={t('分组', 'Group')} value={group} onChange={(e) => setGroup(e.target.value)}>
          <option value="">{t('所有分组', 'All groups')}</option>
          {[...new Set(view.servers.map((s) => s.group).filter(Boolean))].map((g) => (
            <option key={g}>{g}</option>
          ))}
        </select>
      </div>
      <div className="filter-row">
        {cols.map(([k, title]) => (
          <button key={k} className={filter === k ? 'selected' : ''} onClick={() => setFilter(k)}>
            {title} <em>{view.servers.filter((s) => match(s, k)).length}</em>
          </button>
        ))}
      </div>
      {!!selected.length && (
        <div className="bulk">
          <b>
            {t('已选', 'Selected')} {selected.length}
          </b>
          <Btn onClick={() => run('start', selected)}>
            <Play />
            {t('启动', 'Start')}
          </Btn>
          <Btn onClick={() => run('stop', selected)}>
            <Power />
            {t('停止', 'Stop')}
          </Btn>
          <Btn onClick={() => run('restart', selected)}>
            <RefreshCw />
            {t('重启', 'Restart')}
          </Btn>
          <Btn disabled={doctorBusy} onClick={() => doctor(selected.map((x) => x.id))}>
            <Stethoscope />
            {t('诊断所选', 'Diagnose selected')}
          </Btn>
          <Btn onClick={() => navigate('clients', '', { serverIds: selected.map((x) => x.id) })}>
            <Network />
            {t('应用到客户端', 'Apply to clients')}
          </Btn>
          <Btn className="red" onClick={() => run('remove', selected)}>
            <Trash2 />
            {t('卸载', 'Remove')}
          </Btn>
          <Btn className="link" onClick={() => setPicked([])}>
            {t('取消选择', 'Clear selection')}
          </Btn>
        </div>
      )}
      <section className="card server-list">
        {!view.servers.length ? (
          <Welcome />
        ) : list.length ? (
          <>
            <div className="table-head long-row">
              <CheckBox
                checked={selected.length === list.length}
                change={(c) => setPicked(c ? list.map((v) => v.id) : [])}
              >
                {t('服务名称', 'Name')}
              </CheckBox>
              <span>{t('状态', 'Status')}</span>
              <span className="tagset">{t('标签', 'Tags')}</span>
              <span>{t('响应时间', 'Latency')}</span>
              <span className="duration">{t('运行时长', 'Uptime')}</span>
              <span>{t('操作', 'Actions')}</span>
            </div>
            {list.map((s) => (
              <Row
                key={s.id}
                s={s}
                selected={picked.includes(s.id)}
                toggle={() =>
                  setPicked((p) => (p.includes(s.id) ? p.filter((x) => x !== s.id) : [...p, s.id]))
                }
              />
            ))}
          </>
        ) : (
          <Empty title={t('没有符合条件的服务', 'No matching servers')}>
            <Btn
              onClick={() => {
                setQuery('')
                setFilter('all')
                setGroup('')
              }}
            >
              {t('清除筛选', 'Clear filters')}
            </Btn>
          </Empty>
        )}
      </section>
      <div className="actions mt-4">
        <Btn className="link" onClick={() => navigate('discover')}>
          {t('浏览发现中心', 'Browse registry')}
          <ArrowRight />
        </Btn>
      </div>
    </>
  )
}
