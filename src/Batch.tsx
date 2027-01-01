import { useRef, useState } from 'react'
import { CircleAlert, CheckCircle2, Clock3, MinusCircle, RefreshCw } from 'lucide-react'
import type { Server } from './api'
import type { Action } from './workspace'
import { Btn, Modal, Spinner, useApp } from './ui'
import { problem } from './i18n'

type Stage = 'queued' | 'working' | 'done' | 'failed' | 'skipped'
type Row = { id: string; name: string; stage: Stage; issue?: unknown }
type Batch = { rows: Row[]; action: Action; label: string; finished: boolean; stopping: boolean }

export function useBatch() {
  const [state, set] = useState<Batch>()
  const cancel = useRef(false)
  const busy = useRef(false)
  function stop() {
    cancel.current = true
    set((s) => (s ? { ...s, stopping: true } : s))
  }
  async function start(
    action: Action,
    label: string,
    servers: Server[],
    apply: (s: Server) => Promise<void>,
    refresh: () => Promise<void>,
  ) {
    if (busy.current) return false
    busy.current = true
    cancel.current = false
    const rows: Row[] = servers.map(({ id, name }) => ({ id, name, stage: 'queued' }))
    set({ action, label, rows: [...rows], finished: false, stopping: false })
    function progress(i: number, stage: Stage, issue?: unknown) {
      rows[i] = { ...rows[i], stage, issue }
      const snapshot = [...rows]
      set((s) => (s ? { ...s, rows: snapshot } : s))
    }
    try {
      for (const [i, s] of servers.entries()) {
        if (cancel.current) {
          for (let j = i; j < servers.length; j++) rows[j] = { ...rows[j], stage: 'skipped' }
          break
        }
        progress(i, 'working')
        try {
          await apply(s)
          progress(i, 'done')
        } catch (e) {
          progress(i, 'failed', e)
        }
      }
      await refresh()
      return rows.every((x) => x.stage === 'done')
    } finally {
      set((s) => (s ? { ...s, rows: [...rows], finished: true } : s))
      busy.current = false
    }
  }
  return {
    start,
    state,
    stop,
    close: () => {
      if (!busy.current) set(undefined)
      else stop()
    },
  }
}

export function BatchResults({ batch }: { batch: ReturnType<typeof useBatch> }) {
  const { view, t, run } = useApp()
  const state = batch.state
  if (!state) return null
  const { rows, finished, stopping } = state
  const failed = rows.filter((x) => x.stage === 'failed')
  const done = rows.filter((x) => x.stage === 'done').length
  const skipped = rows.filter((x) => x.stage === 'skipped').length
  const pending = rows.some((x) => x.stage === 'queued')
  const retry = view.servers.filter((s) => failed.some((x) => x.id === s.id))
  const labels = {
    queued: t('排队中', 'Queued'),
    working: t('处理中', 'Working'),
    done: t('已完成', 'Done'),
    failed: t('失败', 'Failed'),
    skipped: t('已跳过', 'Skipped'),
  }
  return (
    <Modal
      title={t('批量操作', 'Batch actions') + ' · ' + state.label}
      close={batch.close}
      size="batch-modal"
      footer={
        finished ? (
          <>
            {retry.length > 0 && (
              <Btn
                onClick={() => {
                  batch.close()
                  void run(state.action, retry)
                }}
              >
                <RefreshCw />
                {t('仅重试失败项', 'Retry failed only')}
              </Btn>
            )}
            <Btn className="primary" onClick={batch.close}>
              {t('完成', 'Done')}
            </Btn>
          </>
        ) : (
          <Btn onClick={batch.stop} disabled={!pending || stopping}>
            {stopping
              ? t('正在完成当前项', 'Finishing current item')
              : t('跳过剩余项', 'Skip remaining')}
          </Btn>
        )
      }
    >
      <div role="status" className="batch-totals">
        <b>
          {done} / {rows.length} {t('已完成', 'completed')}
        </b>
        {!!failed.length && (
          <span className="red">
            {failed.length} {t('失败', 'failed')}
          </span>
        )}
        {!!skipped && (
          <span>
            {skipped} {t('已跳过', 'skipped')}
          </span>
        )}
      </div>
      <div
        className="batch-meter"
        role="progressbar"
        aria-label={state.label}
        aria-valuemin={0}
        aria-valuemax={rows.length}
        aria-valuenow={done + failed.length + skipped}
        aria-valuetext={[
          done + ' ' + labels.done,
          failed.length + ' ' + labels.failed,
          skipped + ' ' + labels.skipped,
        ].join(' · ')}
      >
        <span style={{ width: (100 * done) / rows.length + '%' }} />
        <span style={{ width: (100 * failed.length) / rows.length + '%' }} />
        <span style={{ width: (100 * skipped) / rows.length + '%' }} />
      </div>
      {!finished && (
        <p className="mini">
          {t(
            '关闭窗口会跳过排队项。当前操作会执行完毕，已完成的操作会保留。',
            'Closing skips queued items. The current operation will finish and completed changes will be kept.',
          )}
        </p>
      )}
      {rows.map((x) => (
        <div key={x.id} className={'batch-row ' + x.stage}>
          {x.stage === 'done' ? (
            <CheckCircle2 />
          ) : x.stage === 'working' ? (
            <Spinner />
          ) : x.stage === 'failed' ? (
            <CircleAlert />
          ) : x.stage === 'skipped' ? (
            <MinusCircle />
          ) : (
            <Clock3 />
          )}
          <div className="min-w-0 flex-1">
            <h3>{x.name}</h3>
            {x.stage === 'failed' && <p className="mini">{problem(x.issue, t)}</p>}
          </div>
          <small>{labels[x.stage]}</small>
        </div>
      ))}
    </Modal>
  )
}
