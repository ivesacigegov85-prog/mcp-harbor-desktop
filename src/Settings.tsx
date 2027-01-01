import { useEffect, useState, useRef } from 'react'
import {
  Download,
  Upload,
  ShieldCheck,
  Plus,
  History,
  Stethoscope,
  CheckCircle2,
  AlertTriangle,
  RefreshCw,
  ArrowRight,
  FileClock,
  Sun,
  Moon,
  Monitor,
  Globe,
  Keyboard,
  HardDrive,
  Server as Rack,
  ChevronRight,
  Activity,
} from 'lucide-react'
import {
  api,
  pretty,
  type Runtime,
  type Migration,
  type Event,
  type Change,
  type Snapshot,
  saveDocument,
  stamp,
  brief,
  launch,
  type Prefs,
  transport,
} from './api'
import {
  Btn,
  useApp,
  Heading,
  Section,
  Spinner,
  Info,
  Empty,
  Field,
  CheckBox,
  SearchBox,
  Tabs,
  Modal,
  ErrorBox,
  ServerName,
} from './ui'
import { eventName, problem, translate } from './i18n'
import { EventList } from './Servers'
import { translations } from './extensions'

export function Diagnostics() {
  const { t, view, report, doctor, doctorBusy, notify, error, edit, navigate, run } = useApp()
  const [runtimes, setRuntimes] = useState<Runtime[]>(),
    [loading, setLoading] = useState(false)
  async function detect() {
    setLoading(true)
    try {
      setRuntimes(await api<Runtime[]>('runtimes'))
    } catch (e) {
      error(e)
    } finally {
      setLoading(false)
    }
  }
  useEffect(() => {
    if (!report && !doctorBusy) void detect()
  }, [])
  async function save() {
    if (!report) return
    const results = report.results.map((row, index) => ({
      ...row,
      id: 'server-' + (index + 1),
      version: /^[v\d][\w.+-]{0,46}$/.test(row.version) ? row.version : undefined,
      missing: row.missing?.length || 0,
      advice: row.problem
        ? { zh: problem(row.problem, translate('zh')), en: problem(row.problem, translate('en')) }
        : undefined,
    }))
    const data = {
      ...report,
      results,
      runtimes: report.runtimes.map((r) => ({
        name: r.name,
        available: r.available,
        version: r.version.match(/\d+\.\d+(\.\d+)?/)?.[0],
      })),
    }
    try {
      if (await saveDocument('doctor', pretty(data)))
        notify(t('已保存脱敏报告', 'Redacted report saved'))
    } catch (e) {
      error(e)
    }
  }
  const failed = report?.results.filter((r) => !!r.problem).length ?? 0
  const clientNames: Record<string, string> = Object.fromEntries([
    ['codex', 'OpenAI Codex'],
    ['cursor', 'Cursor'],
    ['desktop', 'Claude Desktop'],
    ['claude', 'Claude Code'],
    ['vscode', 'VS Code'],
    ['vscode-local', 'VS Code · Local'],
    ['gemini', 'Gemini CLI'],
  ])
  return (
    <>
      <Heading
        title="MCP Doctor"
        sub={t(
          '检查运行时、连接、协议能力和客户端文件。',
          'Check runtimes, connectivity, capabilities and client files.',
        )}
      >
        {report && (
          <Btn onClick={save}>
            <Download />
            {t('导出报告', 'Export report')}
          </Btn>
        )}
        <Btn className="primary" onClick={() => doctor()} disabled={doctorBusy}>
          {doctorBusy ? <Spinner /> : <Stethoscope />}
          {doctorBusy
            ? t('诊断中…', 'Checking…')
            : report
              ? t('重新诊断', 'Run again')
              : t('运行诊断', 'Run diagnostics')}
        </Btn>
      </Heading>
      {doctorBusy && (
        <div className="loading card">
          <Spinner />
          {t('正在检查本机环境和服务能力…', 'Checking dependencies and MCP capabilities…')}
        </div>
      )}
      {!report && !doctorBusy && (
        <div className="doctor-banner wide">
          <h2>{t('一键检查当前方案', 'Check this profile')}</h2>
          <p>
            {t(
              '逐个验证 MCP 连接，给出具体修复步骤。不会调用工具或修改客户端。',
              'Validate each connection and get actionable repairs. No tools are called or client files changed.',
            )}
          </p>
          <Btn onClick={() => doctor()}>
            <Activity />
            {t('开始检查', 'Start check')}
          </Btn>
        </div>
      )}
      {report && (
        <>
          <Section title={t('诊断结果', 'Results')} action={<small>{stamp(report.when, true)}</small>}>
            <div className="report-summary">
              <span className="positive">
                <CheckCircle2 />
                {report.results.length - failed} {t('项通过', 'passed')}
              </span>
              <span className={failed ? 'red' : 'muted'}>
                <AlertTriangle />
                {failed} {t('项需处理', 'need attention')}
              </span>
              <small>
                {report.results.length !== view.servers.length
                  ? t('部分服务', 'Selected servers') + ' · '
                  : ''}
                {view.platform}
              </small>
            </div>
            {report.results.map((r) => {
              const s = view.servers.find((x) => x.id === r.id)
              return (
                <div className="finding" key={r.id}>
                  <div className="flex items-center gap-3">
                    {r.problem ? (
                      <AlertTriangle className="red" />
                    ) : (
                      <CheckCircle2 className="positive" />
                    )}
                    <div className="flex-1">
                      <h3>{s?.name ?? t('已移除的服务', 'Removed server')}</h3>
                      <small>
                        {[
                          transport(r.transport as 'stdio' | 'http' | 'sse'),
                          r.version,
                          r.protocol && 'MCP ' + r.protocol,
                          !r.problem &&
                            (r.hasTools
                              ? r.tools + ' ' + t('个工具', 'tools')
                              : t('未声明工具能力', 'No tools capability')),
                          brief(r.ms),
                        ]
                          .filter(Boolean)
                          .join(' · ')}
                      </small>
                    </div>
                    {s &&
                      (r.problem ? (
                        <Btn
                          onClick={() => edit({ server: s, install: !!s.package && !s.package.slot })}
                        >
                          {t('修复配置', 'Fix setup')}
                        </Btn>
                      ) : (
                        <Btn className="link" onClick={() => navigate('playground', s.id)}>
                          {t('调试', 'Inspect')}
                          <ChevronRight />
                        </Btn>
                      ))}
                  </div>
                  {r.problem && (
                    <div className="fix">
                      <p>
                        {problem(r.problem, t)} {r.missing?.join(', ')}
                      </p>
                      <small>
                        {problem(r.problem, translate(view.prefs.language === 'en' ? 'zh' : 'en'))}
                      </small>
                      {s && !!view.stats[s.id]?.previous && (
                        <Btn onClick={() => run('rollback', s)}>{t('回滚配置', 'Roll back')}</Btn>
                      )}
                    </div>
                  )}
                </div>
              )
            })}
            {!report.results.length && (
              <p className="pad">{t('此方案没有服务。', 'No servers in this profile.')}</p>
            )}
          </Section>
          <Section title={t('客户端文件', 'Client files')}>
            <div className="runtime-grid">
              {Object.entries(report.clients).map(([key, v]) => (
                <div key={key}>
                  <strong>{clientNames[key] || key}</strong>
                  <small className={v === 'ok' ? 'positive' : v === 'absent' ? '' : 'red'}>
                    {v === 'ok'
                      ? t('结构正常', 'Valid')
                      : v === 'absent'
                        ? t('未创建', 'No file')
                        : problem(v, t)}
                  </small>
                </div>
              ))}
            </div>
          </Section>
        </>
      )}
      <Section
        title={t('运行环境', 'Runtime environment')}
        action={
          <Btn className="link" onClick={detect} disabled={loading}>
            {loading ? <Spinner /> : <RefreshCw />}
            {t('检测', 'Scan')}
          </Btn>
        }
      >
        <div className="runtime-grid">
          {(runtimes ?? report?.runtimes ?? []).map((v) => (
            <div key={v.name} title={v.path}>
              <strong>{v.name}</strong>
              <small className={v.available ? 'positive' : ''}>
                {v.available ? v.version : t('未检测到', 'Not detected')}
              </small>
            </div>
          ))}
        </div>
        <p className="pad footnote">
          {t(
            '运行时按需安装。未安装与当前服务无关的程序不会计为错误。',
            'Install only what your servers require. Missing optional runtimes are not errors.',
          )}
        </p>
      </Section>
    </>
  )
}

export function Logs() {
  const { t, view, focus, error } = useApp()
  const [rows, setRows] = useState<Event[]>([]),
    [query, setQuery] = useState(''),
    [id, setId] = useState(focus),
    [level, setLevel] = useState('')
  const refresh = () => api<Event[]>('events').then(setRows).catch(error)
  useEffect(() => {
    void refresh()
  }, [view.events[0]?.time])
  const filtered = rows.filter(
    (x) =>
      (!id || x.id === id) &&
      (!level || x.level === level) &&
      [
        x.detail,
        x.level,
        x.code,
        eventName(x.code, t),
        view.servers.find((s) => s.id === x.id)?.name,
        stamp(x.time, true),
      ]
        .join(' ')
        .toLowerCase()
        .includes(query.toLowerCase()),
  )
  return (
    <>
      <Heading
        title={t('日志', 'Logs')}
        sub={t(
          '本机最近 1,000 条事件。只记录操作和状态，不保存请求内容。',
          'Latest 1,000 events on this device. Only operation metadata is retained.',
        )}
      >
        <Btn onClick={refresh}>
          <RefreshCw />
          {t('刷新', 'Refresh')}
        </Btn>
      </Heading>
      <div className="toolbar">
        <SearchBox
          value={query}
          onChange={setQuery}
          placeholder={t('搜索服务、操作或错误代码', 'Search servers, actions or error codes')}
        />
        <select
          value={id}
          aria-label={t('按服务筛选', 'Server filter')}
          onChange={(e) => setId(e.target.value)}
        >
          <option value="">{t('所有服务', 'All servers')}</option>
          {view.servers.map((x) => (
            <option key={x.id} value={x.id}>
              {x.name}
            </option>
          ))}
        </select>
        <select
          value={level}
          aria-label={t('按级别筛选', 'Level filter')}
          onChange={(e) => setLevel(e.target.value)}
        >
          <option value="">{t('所有级别', 'All levels')}</option>
          <option value="ok">{t('成功', 'Success')}</option>
          <option value="info">{t('信息', 'Info')}</option>
          <option value="error">{t('错误', 'Error')}</option>
        </select>
      </div>
      <Section
        title={t('事件记录', 'Events')}
        action={
          <small>
            {filtered.length} / {rows.length}
          </small>
        }
      >
        <EventList events={filtered} />
      </Section>
    </>
  )
}

export function Settings() {
  const { t, view, hint, prefs, refresh, notify, navigate, error, changeProfile } = useApp()
  const [name, setName] = useState(''),
    [dialog, setDialog] = useState<'profile' | 'snapshot' | 'export' | 'import' | 'restore'>(),
    [raw, setRaw] = useState('')
  const [migrate, setMigrate] = useState<Migration>(),
    [diff, setDiff] = useState<Change[]>(),
    [snapshot, setSnapshot] = useState<Snapshot>(),
    [previewRevision, setPreviewRevision] = useState<number>()
  const [err, setErr] = useState<unknown>(),
    [busy, setBusy] = useState(false)
  const ref = useRef<HTMLInputElement>(null)
  const active = view.profiles.find((p) => p.id === view.active)!
  const titles = {
    profile: t('新建配置方案', 'Create profile'),
    snapshot: t('保存快照', 'Save snapshot'),
    export: t('导出配置', 'Export profile'),
    import: t('导入配置', 'Import profile'),
    restore: t('版本对比', 'Compare versions'),
  }
  function open(k: typeof dialog) {
    setDialog(k)
    setErr(undefined)
    setName('')
  }
  useEffect(() => {
    if (hint?.task === 'export') void showExport()
    if (hint?.task === 'import') ref.current?.click()
  }, [])
  async function showExport() {
    try {
      const str = await api<string>('export')
      setRaw(str)
      open('export')
    } catch (e) {
      error(e)
    }
  }
  async function showImport(file: File) {
    try {
      if (file.size > 4 * 1024 * 1024) throw Error('limit')
      const input = await file.text()
      setMigrate(await api<Migration>('import', { input }))
      setRaw(input)
      open('import')
    } catch (e) {
      error(e)
    }
  }
  async function showRestore(s: Snapshot) {
    try {
      setDiff(await api<Change[]>('restoreSnapshot', { id: s.id, revision: view.revision }))
      setPreviewRevision(view.revision)
      setSnapshot(s)
      open('restore')
    } catch (e) {
      error(e)
    }
  }
  async function apply() {
    setBusy(true)
    try {
      switch (dialog) {
        case 'profile':
          await api('profile', { name })
          break
        case 'snapshot':
          await api('snapshot', { name })
          break
        case 'export':
          if (!(await saveDocument('profile', raw))) return
          break
        case 'import':
          await api('import', { input: raw, confirmed: true })
          break
        case 'restore':
          await api('restoreSnapshot', { id: snapshot?.id, confirmed: true, revision: previewRevision })
          break
      }
      await refresh()
      open(undefined)
      notify(t('操作完成', 'Done'))
      if (dialog === 'import') navigate('servers')
    } catch (e) {
      setErr(e)
    } finally {
      setBusy(false)
    }
  }
  return (
    <>
      <Heading
        title={t('设置', 'Settings')}
        sub={t(
          '管理外观、配置方案、快照和跨设备迁移。',
          'Manage appearance, profiles, snapshots and migration.',
        )}
      />
      <div className="settings-grid">
        <div className="column">
          <Section title={t('通用设置', 'General')}>
            <div className="setting-row">
              <span>
                <Globe />
                {t('界面语言', 'Language')}
              </span>
              <Tabs
                value={view.prefs.language}
                choices={[
                  ['zh', '简体中文'],
                  ['en', 'English'],
                  ...Object.entries(translations).map(([key, v]) => [key, v.label] as [string, string]),
                ]}
                onChange={(language: Prefs['language']) => prefs({ language })}
              />
            </div>
            <div className="setting-row">
              <span>
                <Sun />
                {t('外观', 'Appearance')}
              </span>
              <Tabs
                value={view.prefs.theme}
                choices={[
                  [
                    'light',
                    <>
                      <Sun />
                      {t('浅色', 'Light')}
                    </>,
                  ],
                  [
                    'dark',
                    <>
                      <Moon />
                      {t('深色', 'Dark')}
                    </>,
                  ],
                  [
                    'system',
                    <>
                      <Monitor />
                      {t('系统', 'System')}
                    </>,
                  ],
                ]}
                onChange={(theme: Prefs['theme']) => prefs({ theme })}
              />
            </div>
            <div className="setting-row">
              <CheckBox checked={view.prefs.tray} change={(tray) => prefs({ tray })}>
                {t('关闭窗口时留在系统托盘', 'Keep running in the system tray on close')}
              </CheckBox>
            </div>
          </Section>
          <Section
            title={t('配置方案', 'Profiles')}
            action={
              <Btn className="link" onClick={() => open('profile')}>
                <Plus />
                {t('新建', 'New')}
              </Btn>
            }
          >
            {view.profiles.map((p) => (
              <div className="setting-row" key={p.id}>
                <span>
                  <Rack />
                  {p.name}
                </span>
                {p.id === view.active ? (
                  <span className="positive mini">
                    <CheckCircle2 />
                    {t('当前方案', 'Active')}
                  </span>
                ) : (
                  <Btn onClick={() => changeProfile(p.id)}>{t('切换', 'Switch')}</Btn>
                )}
              </div>
            ))}
            <p className="footnote pad">
              {t(
                '切换方案将停止当前服务，客户端文件保持不变。',
                'Switching stops current servers. Client files remain unchanged.',
              )}
            </p>
          </Section>
          <Section
            title={t('配置快照', 'Snapshots')}
            action={
              <Btn className="link" onClick={() => open('snapshot')}>
                <Plus />
                {t('保存快照', 'Save snapshot')}
              </Btn>
            }
          >
            {view.snapshots.length ? (
              view.snapshots.map((s) => (
                <div key={s.id} className="setting-row">
                  <div>
                    <h3>{s.name}</h3>
                    <small>{stamp(s.when, true)}</small>
                  </div>
                  <Btn onClick={() => showRestore(s)}>
                    <History />
                    {t('对比与恢复', 'Compare & restore')}
                  </Btn>
                </div>
              ))
            ) : (
              <Empty
                title={t('暂无快照', 'No snapshots yet')}
                info={t(
                  '在调整服务之前，保存当前方案的加密副本。',
                  'Save an encrypted copy before changing your profile.',
                )}
                icon={<FileClock />}
              />
            )}
          </Section>
        </div>
        <div className="column">
          <Section
            title={
              <>
                <HardDrive /> MCP Migration
              </>
            }
          >
            <div className="pad pt-zero">
              <p>
                {t(
                  '把服务配置带到另一台电脑。导出会排除环境变量值、请求头值、备份和日志。',
                  'Move your servers between devices. Exports omit variable values, header values, backups and logs.',
                )}
              </p>
              <div className="actions mt-4">
                <Btn onClick={showExport}>
                  <Download />
                  {t('导出配置', 'Export')}
                </Btn>
                <Btn onClick={() => ref.current?.click()}>
                  <Upload />
                  {t('导入配置', 'Import')}
                </Btn>
                <input
                  type="file"
                  hidden
                  ref={ref}
                  accept=".json"
                  onChange={(e) => {
                    const f = e.target.files?.[0]
                    if (f) void showImport(f)
                    e.target.value = ''
                  }}
                />
              </div>
            </div>
          </Section>
          <Section
            title={
              <>
                <Keyboard />
                {t('键盘快捷键', 'Keyboard shortcuts')}
              </>
            }
          >
            {[
              [t('AI 助手', 'AI assistant'), 'Ctrl I'],
              [t('快速查找', 'Search'), 'Ctrl K'],
              [t('添加服务', 'Add server'), 'Ctrl N'],
              [t('下载与更新', 'Downloads and updates'), 'Ctrl J'],
              [t('切换页面', 'Navigate'), 'Ctrl 1–8'],
              [t('设置', 'Settings'), 'Ctrl ,'],
            ].map(([k, v]) => (
              <div className="setting-row" key={k}>
                <span>{k}</span>
                <kbd>{view.platform.startsWith('darwin') ? v.replace('Ctrl', '⌘') : v}</kbd>
              </div>
            ))}
          </Section>
          <Section
            title={
              <>
                <ShieldCheck />
                {t('数据与隐私', 'Data & privacy')}
              </>
            }
          >
            <div className="pad pt-zero">
              <p>
                {t(
                  '本机数据库加密存储，访问密钥由操作系统管理。应用无需账户，不在后台同步配置。',
                  'Data is encrypted locally using an OS-protected key. No Harbor account or background cloud sync.',
                )}
              </p>
              <small className="block mt-3">
                MCP Harbor Desktop · {view.version} · {view.platform} · MIT
              </small>
            </div>
          </Section>
        </div>
      </div>
      {dialog && (
        <Modal
          title={titles[dialog]}
          subtitle={active.name}
          close={() => open(undefined)}
          footer={
            <>
              <Btn onClick={() => open(undefined)} disabled={busy}>
                {t('取消', 'Cancel')}
              </Btn>
              <Btn
                className="primary"
                disabled={
                  busy ||
                  (dialog === 'restore' && !diff?.length) ||
                  (['profile', 'snapshot'].includes(dialog) && !name.trim())
                }
                onClick={apply}
              >
                {busy ? <Spinner /> : <ArrowRight />}
                {dialog === 'restore'
                  ? t('确认恢复', 'Restore')
                  : dialog === 'export'
                    ? t('保存文件', 'Save file')
                    : dialog === 'import'
                      ? t('创建并切换', 'Create & switch')
                      : t('确定', 'Confirm')}
              </Btn>
            </>
          }
        >
          {['profile', 'snapshot'].includes(dialog) && (
            <Field label={t('名称', 'Name')}>
              <input
                autoFocus
                value={name}
                onChange={(e) => setName(e.target.value)}
                placeholder={dialog === 'profile' ? 'Research' : t('更新前', 'Before update')}
              />
            </Field>
          )}
          {dialog === 'profile' && (
            <Info>
              {t(
                '新建后切换到空方案，当前运行的服务会停止。',
                'Your servers will stop and the new empty profile will become active.',
              )}
            </Info>
          )}
          {dialog === 'export' && (
            <>
              <Info warn>
                {t(
                  '普通文件会保留名称、地址、命令行参数和本地路径。请检查下面的内容再保存。',
                  'Names, addresses, arguments and local paths remain visible. Review the file before saving.',
                )}
              </Info>
              <pre>{raw}</pre>
            </>
          )}
          {dialog === 'import' && migrate && (
            <>
              <Info>
                {t(
                  '仅创建新方案，停止当前实例。不会安装或运行导入的服务。请逐个检查路径、重新安装托管包并填写凭据。',
                  'Creates a separate profile and stops current instances. No automatic installs or launches. Check paths, reinstall packages and rebind credentials.',
                )}
              </Info>
              <h3>
                {migrate.name} · {migrate.from}
              </h3>
              {migrate.saved?.length ? (
                <p>
                  {t('心愿单', 'Wishlist')} · {migrate.saved.length}{' '}
                  {t('项，仅含目录标识', 'items, registry IDs only')}
                </p>
              ) : null}
              {migrate.servers.map((s) => (
                <div key={s.id}>
                  <ServerName server={s} />
                  <code>{launch(s)}</code>
                  {migrate.checks?.[s.id]?.map((code) => (
                    <p className="mini" key={code}>
                      {problem(code, t)}
                    </p>
                  ))}
                  {s.vars?.length > 0 && (
                    <small>
                      {t('重新绑定', 'Rebind')} · {s.vars.map((v) => v.name).join(', ')}
                    </small>
                  )}
                </div>
              ))}
            </>
          )}
          {dialog === 'restore' && (
            <>
              <Info>
                {t(
                  '将停止服务并自动保存还原前快照。磁盘上已移除的软件包需重新安装。',
                  'Stops servers and saves a pre-restore snapshot. Deleted packages must be reinstalled.',
                )}
              </Info>
              {diff?.length ? (
                diff.map((v) => (
                  <div key={v.key}>
                    <b>{v.key}</b>
                    {v.before && <pre className="deletion">− {pretty(v.before)}</pre>}
                    {v.after && <pre className="addition">+ {pretty(v.after)}</pre>}
                    {v.secretsChanged && (
                      <small>{t('受保护的字段已变化', 'Protected fields changed')}</small>
                    )}
                  </div>
                ))
              ) : (
                <p>{t('与当前版本相同', 'No differences')}</p>
              )}
            </>
          )}
          <ErrorBox error={err} />
        </Modal>
      )}
    </>
  )
}
