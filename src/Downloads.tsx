import { useRef, useState } from 'react'
import {
  ArrowUpCircle,
  CheckCircle2,
  CircleX,
  Download,
  RefreshCw,
  RotateCcw,
  PackageOpen,
  ArrowRight,
  ShieldCheck,
  History,
} from 'lucide-react'
import { api, stamp, type InstallPlan, type Server } from './api'
import { useApp, Btn, IconBtn, Modal, Empty, ServerName, Spinner } from './ui'
import { problem } from './i18n'
import type { Translate } from './i18n'

type Task = {
  id: string
  profile: string
  name: string
  serverId: string
  version: string
  started: number
  state: 'working' | 'done' | 'failed' | 'cancelled'
  reason?: string
}

export function useDownloads(
  t: Translate,
  profile: string,
  refresh: () => Promise<void>,
  notify: (msg: string, bad?: boolean) => void,
) {
  const [open, setOpen] = useState(false)
  const [jobs, setJobs] = useState<Task[]>([])
  const approvals = useRef(new Map<string, string>())
  const show = () => setOpen(true)
  async function install(plan: InstallPlan) {
    if (!plan.token || !plan.server.package) return
    const started = Date.now()
    const task: Task = {
      id: plan.server.package.slot || plan.server.id,
      name: plan.server.name,
      version: plan.server.package.version,
      serverId: plan.server.id,
      state: 'working',
      profile,
      started,
    }
    if (approvals.current.has(task.id)) return
    approvals.current.set(task.id, plan.token)
    setJobs((current) => [task, ...current.filter((x, i) => i < 24 || x.state === 'working')])
    setOpen(true)
    let state: Task['state'] = 'done'
    let reason: string | undefined
    try {
      await api('install', { token: plan.token, confirmed: true })
    } catch (e) {
      reason = e instanceof Error ? e.message : 'internal'
      state = reason === 'cancelled' ? 'cancelled' : 'failed'
    } finally {
      approvals.current.delete(task.id)
    }
    await refresh()
    setJobs((current) => current.map((x) => (x.id !== task.id ? x : { ...x, state, reason })))
    notify(
      task.name + ' · ' + (state === 'done' ? t('安装完成', 'Installed') : problem(reason, t)),
      state === 'failed',
    )
  }
  async function cancel(id: string) {
    const token = approvals.current.get(id)
    if (!token) return
    try {
      await api('cancelInstall', { token })
    } catch (e) {
      notify(problem(e, t), true)
    }
  }
  return {
    show,
    install,
    open,
    close: () => setOpen(false),
    cancel,
    jobs: jobs.filter((j) => j.profile === profile),
  }
}
type Center = ReturnType<typeof useDownloads>

export function TransfersButton({ center }: { center: Center }) {
  const { t, view, updating } = useApp()
  const working = center.jobs.filter((j) => j.state === 'working').length
  const updates = Object.values(view.stats).filter((s) => s.update).length
  return (
    <IconBtn
      label={
        t('下载与更新', 'Downloads and updates') +
        (view.platform.startsWith('darwin') ? ' · ⌘ J' : ' · Ctrl J')
      }
      onClick={center.show}
      className="downloads-switch"
    >
      {working || updating ? <Spinner /> : <Download />}
      {(working || updates) > 0 && <em>{working || updates}</em>}
    </IconBtn>
  )
}

export function Downloads({ center }: { center: Center }) {
  const { t, view, navigate, edit, update, updating, run } = useApp()
  const managed = view.servers.filter((s) => s.package)
  const installed = managed.filter((s) => s.package?.slot && !s.review)
  const available = managed.filter((s) => view.stats[s.id].update)
  const pending = managed.filter((s) => !s.package?.slot || s.review)
  const tasks = center.jobs
  function review(s: Server, update?: string) {
    center.close()
    edit({
      server: { ...s, package: { ...s.package!, version: update || s.package!.version } },
      install: true,
    })
  }
  const openServer = (id: string) => {
    center.close()
    navigate('servers', id)
  }
  return (
    <Modal
      title={t('下载与更新', 'Downloads and updates')}
      close={center.close}
      subtitle={t(
        '当前方案 · 手动检查版本，每次安装单独确认',
        'Active profile · Check on demand and approve each install',
      )}
      size="downloads"
    >
      <div className="transfer-head">
        <div className="flex-1">
          <h3>
            {t('可用更新', 'Updates available')} <strong>{available.length}</strong>
          </h3>
          <p>
            {installed.length} {t('个已安装的软件包', 'installed packages')} · {pending.length}{' '}
            {t('个待恢复', 'to restore')}
          </p>
        </div>
        <Btn className="primary" disabled={!installed.length || updating} onClick={update}>
          <RefreshCw className={updating ? 'spinner' : ''} />
          {t('检查更新', 'Check updates')}
        </Btn>
      </div>
      {!!tasks.length && (
        <section className="transfers" aria-live="polite">
          <h3>
            <History />
            {t('本次会话', 'This session')}
          </h3>
          {tasks.map((job) => (
            <div className="job-row" key={job.id}>
              <span className={'job-state ' + job.state}>
                {job.state === 'working' ? (
                  <Spinner />
                ) : job.state === 'done' ? (
                  <CheckCircle2 />
                ) : (
                  <CircleX />
                )}
              </span>
              <div className="flex-1 min-w-0">
                <b>
                  {job.name} · {job.version}
                </b>
                <small>
                  {stamp(job.started)} ·{' '}
                  {job.state === 'working'
                    ? t('正在安装，可以继续浏览', 'Installing. You can keep browsing.')
                    : job.state === 'done'
                      ? t('安装完成', 'Installed')
                      : problem(job.reason, t)}
                </small>
              </div>
              {job.state === 'working' ? (
                <Btn onClick={() => center.cancel(job.id)}>{t('取消安装', 'Cancel install')}</Btn>
              ) : job.state === 'done' && view.stats[job.serverId] ? (
                <Btn className="link" onClick={() => openServer(job.serverId)}>
                  {t('查看服务', 'View server')}
                  <ArrowRight />
                </Btn>
              ) : null}
            </div>
          ))}
        </section>
      )}
      {managed.length > 0 ? (
        <section className="transfers">
          <h3>
            <PackageOpen />
            {t('托管软件包', 'Managed packages')}
          </h3>
          {[...pending, ...available, ...installed.filter((s) => !view.stats[s.id].update)].map((s) => {
            const st = view.stats[s.id]
            const missing = !s.package!.slot || s.review
            const busy = st.state === 'busy'
            return (
              <div className="package-row" key={s.id}>
                <div className="package-top">
                  <ServerName
                    server={s}
                    sub={
                      <>
                        {s.package!.kind} · {s.package!.version}
                        {!missing && st.update ? <b className="positive"> → {st.update}</b> : null}
                      </>
                    }
                  />
                  <div className="flex-1" />
                  {st.previous && (
                    <IconBtn
                      label={
                        t('回滚', 'Roll back') + (st.previousVersion ? ' · ' + st.previousVersion : '')
                      }
                      disabled={busy}
                      onClick={() => run('rollback', s)}
                    >
                      <RotateCcw />
                    </IconBtn>
                  )}
                  <Btn
                    className={missing || st.update ? 'primary' : ''}
                    disabled={busy}
                    onClick={() => review(s, missing ? undefined : st.update)}
                  >
                    {missing ? <Download /> : st.update ? <ArrowUpCircle /> : <RefreshCw />}
                    {missing
                      ? t('恢复安装', 'Restore')
                      : st.update
                        ? t('查看更新', 'Review update')
                        : t('重装', 'Reinstall')}
                  </Btn>
                </div>
                <small className={st.updateIssue ? 'error-text' : ''}>
                  {missing
                    ? t('待复核来源和安装条件', 'Source and requirements need review')
                    : st.updateIssue
                      ? problem(st.updateIssue, t)
                      : st.updateChecked
                        ? (st.update
                            ? t('有新版本', 'Update available')
                            : t('未发现更新', 'No newer version found')) +
                          ' · ' +
                          stamp(st.updateChecked, true)
                        : t('尚未检查', 'Not checked')}
                </small>
              </div>
            )
          })}
        </section>
      ) : (
        !tasks.some((j) => j.state === 'working') && (
          <Empty
            icon={<PackageOpen />}
            title={t('尚无托管软件包', 'No managed packages yet')}
            info={t(
              '从目录安装的 npm、Python 和 Docker 软件包会显示在这里。',
              'npm, Python and Docker packages installed through Harbor will appear here.',
            )}
          >
            <Btn
              onClick={() => {
                center.close()
                navigate('discover')
              }}
            >
              {t('发现服务', 'Discover')}
              <ArrowRight />
            </Btn>
          </Empty>
        )
      )}
      <div className="transfer-note">
        <ShieldCheck />
        <span>
          {t(
            '内置工具随 Harbor 更新。你自己添加的命令和远程服务仍由原提供方维护。',
            'Built-in tools ship with Harbor. Custom commands and remote services are maintained by their providers.',
          )}
        </span>
      </div>
    </Modal>
  )
}
