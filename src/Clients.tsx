import { useEffect, useState } from 'react'
import {
  ArrowRight,
  History,
  RefreshCw,
  FileDiff,
  Check,
  AlertTriangle,
  Undo2,
  ShieldCheck,
  Layers,
  Terminal,
} from 'lucide-react'
import { api, type Backup, type Client, type Plan, stamp } from './api'
import {
  useApp,
  Heading,
  Btn,
  CheckBox,
  ServerName,
  Section,
  Modal,
  Info,
  Spinner,
  Empty,
  ErrorBox,
} from './ui'
import { problem } from './i18n'

const marks: Record<string, string> = {
  codex: 'Co',
  claude: 'C›',
  cursor: 'Cu',
  desktop: 'Cl',
  gemini: '✦',
  vscode: 'VS',
  'vscode-local': 'VS',
}
export function Clients() {
  const { t, view, focus, hint, confirm, notify, refresh, navigate, error } = useApp()
  const [clients, setClients] = useState<Client[]>([]),
    [backups, setBackups] = useState<Backup[]>()
  const [selected, setSelected] = useState<string[]>(() =>
      hint?.serverIds
        ? view.servers.filter((s) => hint.serverIds!.includes(s.id)).map((s) => s.id)
        : focus
          ? [focus]
          : view.servers.map((s) => s.id),
    ),
    [chosen, setChosen] = useState<string[]>(hint?.clients ?? [])
  const [plan, setPlan] = useState<Plan>(),
    [pending, setPending] = useState(false),
    [err, setErr] = useState<unknown>()
  const load = () => api<Client[]>('clients').then(setClients).catch(error)
  const history = () => api<Backup[]>('backups').then(setBackups).catch(error)
  useEffect(() => {
    void load()
    if (hint?.task === 'backups') void history()
  }, [])
  const toggle = (a: string[], id: string) => (a.includes(id) ? a.filter((x) => x !== id) : [...a, id])
  async function sync() {
    setPending(true)
    setErr(undefined)
    try {
      const v = await api<Plan>('sync', { ids: selected, clients: chosen, token: plan?.token || '' })
      if (plan) {
        setPlan(undefined)
        notify(t('配置已应用。请在客户端重新加载 MCP。', 'Applied. Reload MCP in your clients.'))
        await load()
        await refresh()
      } else setPlan(v)
    } catch (e) {
      setErr(e)
    } finally {
      setPending(false)
    }
  }
  async function detach(b: Backup) {
    setPending(true)
    setErr(undefined)
    try {
      const review = await api<{ token: string; keys: string[] }>('detach', { id: b.id })
      if (
        !(await confirm({
          title: t('只撤销新增的服务？', 'Remove just the added entries?'),
          label: t('备份并撤销', 'Back up & remove'),
          danger: true,
          body: (
            <>
              <p>
                {t(
                  '将备份最新的配置，然后移除以下条目。客户端的其他修改会保留。',
                  'Back up the current file and remove these entries. Other changes will be preserved.',
                )}
              </p>
              <code>{b.path}</code>
              <pre>{review.keys.map((k) => '− ' + k).join('\n')}</pre>
            </>
          ),
        }))
      )
        return
      await api('detach', { id: b.id, token: review.token })
      await history()
      await load()
      await refresh()
      notify(t('新增条目已撤销，其余更改已保留。', 'Added entries removed. Other changes preserved.'))
    } catch (e) {
      setErr(e)
    } finally {
      setPending(false)
    }
  }
  async function undo(b: Backup) {
    if (
      !(await confirm({
        title: t('恢复客户端配置？', 'Restore client configuration?'),
        danger: true,
        label: t('确认恢复', 'Restore'),
        body: (
          <>
            <p>
              {b.existed
                ? t(
                    '将恢复写入前的原始文件，文件有外部修改时会中止。',
                    'Restore the exact original file. External changes will block this operation.',
                  )
                : t('将移除当时新建的配置文件。', 'Remove the newly created configuration file.')}
            </p>
            <code>{b.path}</code>
          </>
        ),
      }))
    )
      return
    try {
      await api('restore', { id: b.id, confirmed: true })
      setErr(undefined)
      await history()
      await load()
      await refresh()
      notify(t('已恢复', 'Restored'))
    } catch (e) {
      setErr(e)
    }
  }
  return (
    <>
      <Heading
        title={t('客户端', 'Clients')}
        sub={t(
          '将一套配置安全地应用到多个客户端。',
          'Apply one profile to several clients, with a preview and backup.',
        )}
      >
        <Btn onClick={load}>
          <RefreshCw />
          {t('重新检测', 'Scan again')}
        </Btn>
        <Btn
          onClick={() => {
            setErr(undefined)
            void history()
          }}
        >
          <History />
          {t('备份与恢复', 'Backups')}
        </Btn>
      </Heading>
      <div className="profile-grid">
        <Section
          title={
            <>
              <Layers /> {t('选择服务', 'Select servers')}
            </>
          }
          action={
            <Btn
              className="link"
              onClick={() =>
                setSelected(view.servers.length === selected.length ? [] : view.servers.map((s) => s.id))
              }
            >
              {view.servers.length === selected.length ? t('清空', 'Clear') : t('全选', 'All')}
            </Btn>
          }
        >
          {view.servers.length ? (
            <div className="pick-list">
              {view.servers.map((s) => (
                <CheckBox
                  key={s.id}
                  checked={selected.includes(s.id)}
                  change={() => setSelected(toggle(selected, s.id))}
                >
                  <ServerName server={s} sub={s.key} />
                </CheckBox>
              ))}
            </div>
          ) : (
            <Empty title={t('尚无服务', 'No servers')}>
              <Btn onClick={() => navigate('discover')}>{t('发现服务', 'Discover')}</Btn>
            </Empty>
          )}
          <div className="profile-note">
            <ShieldCheck />
            <div>
              <h3>Universal MCP Profile</h3>
              <p>
                {t(
                  '只新增缺少的条目，不替换同名配置。已加密的变量不会写入目标文件。',
                  'Adds missing entries and preserves existing ones. Protected values stay out of client files.',
                )}
              </p>
            </div>
          </div>
        </Section>
        <Section
          title={t('目标客户端', 'Target clients')}
          action={
            <span className="mini muted">
              {clients.filter((v) => v.detected).length} {t('个匹配路径', 'paths detected')}
            </span>
          }
        >
          {clients.map((c) => (
            <label key={c.id} className={'client ' + (chosen.includes(c.id) ? 'checked' : '')}>
              <input
                type="checkbox"
                checked={chosen.includes(c.id)}
                onChange={() => setChosen(toggle(chosen, c.id))}
              />
              <span className={'client-logo ' + c.id}>{marks[c.id] ?? <Terminal />}</span>
              <div className="min-w-0 flex-1">
                <h3>
                  {c.name} <span className="format">{c.format.toUpperCase()}</span>
                </h3>
                <small title={c.path}>{c.path}</small>
                {c.id === 'desktop' && (
                  <small className="muted client-support">
                    {t(
                      '免登录已验证配置保留，MCP 握手待验证。',
                      'Settings retained when signed out. MCP handshake pending verification.',
                    )}
                  </small>
                )}
                {c.id === 'vscode-local' && (
                  <small className="muted client-support">
                    {t(
                      '旧版兼容，建议新配置使用上方 Copilot。',
                      'Legacy editor format. Use Copilot for new configurations.',
                    )}
                  </small>
                )}
                {c.problem && <div className="error-text">{problem(c.problem, t)}</div>}
              </div>
              <div className="client-right">
                <span className={'mini ' + (c.detected ? 'positive' : 'muted')}>
                  {c.exists
                    ? t('已找到配置', 'Configured')
                    : c.detected
                      ? t('检测到路径', 'Detected')
                      : t('未检测到', 'Not detected')}
                </span>
                <small>
                  {c.exists ? c.keys.length + ' ' + t('项', 'entries') : c.transports.join(' · ')}
                </small>
              </div>
            </label>
          ))}
        </Section>
      </div>
      <div className="card apply-bar">
        <div>
          <b>{selected.length}</b> {t('个服务', 'servers')} <ArrowRight /> <b>{chosen.length}</b>{' '}
          {t('个目标', 'targets')}
        </div>
        <Btn className="primary" disabled={!chosen.length || !selected.length || pending} onClick={sync}>
          {pending ? <Spinner /> : <FileDiff />}
          {t('预览更改', 'Preview changes')}
        </Btn>
      </div>
      {!plan && !backups && <ErrorBox error={err} />}
      {plan && (
        <Modal
          title={t('预览配置差异', 'Review changes')}
          close={() => {
            setPlan(undefined)
            setErr(undefined)
          }}
          footer={
            <>
              <Btn
                onClick={() => {
                  setPlan(undefined)
                  setErr(undefined)
                }}
              >
                {t('取消', 'Cancel')}
              </Btn>
              <Btn className="primary" disabled={!plan.ready || pending || !!err} onClick={sync}>
                {pending ? <Spinner /> : <Check />}
                {t('备份并应用', 'Back up & apply')}
              </Btn>
            </>
          }
        >
          <Info>
            {t(
              '仅显示新增的条目。原始内容不会出现在预览中。客户端可能会在重新加载时启动这些程序。',
              'Only additions are shown. Existing content stays private. Clients may launch these programs after reload.',
            )}
          </Info>
          {plan.changes.map((c) => (
            <div className="diff" key={c.id}>
              <h3>
                {c.name} {c.created && <span className="tag">{t('新文件', 'New file')}</span>}
              </h3>
              <small>{c.path}</small>
              {c.problem ? (
                <div className="error-text">
                  <AlertTriangle />
                  {problem(c.problem, t)}
                </div>
              ) : c.added ? (
                <pre className="addition">
                  {c.added
                    .split('\n')
                    .map((line) => '+ ' + line)
                    .join('\n')}
                </pre>
              ) : (
                <p>{t('配置相同，无需写入', 'Already configured. No changes.')}</p>
              )}
            </div>
          ))}
          <ErrorBox error={err} />
        </Modal>
      )}
      {backups && (
        <Modal
          title={t('客户端备份', 'Client backups')}
          close={() => {
            setBackups(undefined)
            setErr(undefined)
          }}
        >
          <ErrorBox error={err} />
          {!backups.length ? (
            <Empty title={t('暂无可恢复的备份', 'No backups to restore')} icon={<History />} />
          ) : (
            backups.map((b) => (
              <div className="backup-row" key={b.id}>
                <div className="min-w-0">
                  <h3>
                    {clients.find((c) => c.id === b.client)?.name} · {stamp(b.when, true)}
                  </h3>
                  <small>{b.path}</small>
                  {b.changed && (
                    <p className="mini muted">
                      {t(
                        '文件已有其他修改，整份恢复已锁定。',
                        'File changed since backup. Full restore is blocked.',
                      )}
                    </p>
                  )}
                  <details>
                    <summary>
                      {b.removal
                        ? t('查看可恢复条目', 'Entries to restore')
                        : t('查看将撤销的改动', 'See changes to undo')}
                    </summary>
                    <pre>{b.added}</pre>
                  </details>
                </div>
                {b.changed && !b.removal ? (
                  <Btn disabled={pending} onClick={() => detach(b)}>
                    <FileDiff />
                    {t('预览撤销', 'Review removal')}
                  </Btn>
                ) : (
                  <Btn disabled={pending || b.changed} onClick={() => undo(b)}>
                    <Undo2 />
                    {t('恢复', 'Restore')}
                  </Btn>
                )}
              </div>
            ))
          )}
        </Modal>
      )}
    </>
  )
}
