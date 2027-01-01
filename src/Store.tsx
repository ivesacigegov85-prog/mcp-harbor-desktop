import { useState } from 'react'
import {
  BookOpen,
  FileText,
  FolderSearch,
  ChartColumn,
  Search,
  X,
  RefreshCw,
  ArrowUpRight,
  AppWindow,
  SlidersHorizontal,
  GitCompareArrows,
  BookmarkCheck,
  BookmarkPlus,
} from 'lucide-react'
import { type Listing, api } from './api'
import { Btn, IconBtn, Modal, useApp } from './ui'

export const formats = (x: Listing) => [
  ...new Set([
    ...(x.packages ?? []).filter((p) => p.transport?.type === 'stdio').map((p) => p.registryType),
    ...(x.remotes ?? []).map((p) => p.type),
  ]),
]
export const formatsLabel: Record<string, string> = {
  npm: 'Node.js',
  pypi: 'Python',
  oci: 'Docker',
  'streamable-http': 'HTTP',
  sse: 'SSE',
}
const title = (x: Listing) => x.title || x.name.split('/').at(-1) || x.name
const tasks = [
  ['pdf', '读写 PDF', 'Work with PDFs', FileText, 'coral'],
  ['filesystem', '整理文件', 'Organize files', FolderSearch, 'sea'],
  ['playwright', '浏览网页', 'Browse the web', AppWindow, 'iris'],
  ['postgres', '查询数据', 'Query data', ChartColumn, 'green'],
  ['context7', '查技术文档', 'Read API docs', BookOpen, 'amber'],
] as const
export function StoreCollections({ search }: { search: (q: string) => void }) {
  const { t } = useApp()
  return (
    <section className="collections">
      <div className="store-cap">
        <h2>{t('按任务查找', 'Explore by task')}</h2>
        <small>{t('选择用途后联网搜索', 'Searches the Registry when selected')}</small>
      </div>
      <div className="task-tiles">
        {tasks.map(([q, zh, en, Icon, style]) => (
          <button key={q} className={'task ' + style} onClick={() => search(q)}>
            <Icon />
            <b>{t(zh, en)}</b>
            <span>
              {q}
              <ArrowUpRight />
            </span>
          </button>
        ))}
      </div>
    </section>
  )
}
export function StorePins({
  term,
  search,
  busy,
}: {
  term?: string
  search: (q: string) => void
  busy: boolean
}) {
  const { t, view, refresh, error, notify } = useApp()
  const [saving, setSaving] = useState(false)
  const pins = view.savedSearches ?? []
  const saved = pins.some((x) => x.toLowerCase() === term?.toLowerCase())
  async function toggle(q: string, save: boolean) {
    setSaving(true)
    try {
      await api(save ? 'saveSearch' : 'forgetSearch', { id: view.active, input: q })
      await refresh()
      notify(
        save
          ? t('搜索已保存在当前方案', 'Search saved in this profile')
          : t('已移除保存的搜索', 'Saved search removed'),
      )
    } catch (e) {
      error(e)
    } finally {
      setSaving(false)
    }
  }
  if (term !== undefined)
    return term ? (
      <Btn
        className="save-query"
        aria-pressed={saved}
        disabled={saving || busy}
        onClick={() => toggle(term, !saved)}
      >
        {saved ? <BookmarkCheck /> : <BookmarkPlus />}
        {saved ? t('已保存搜索', 'Search saved') : t('保存搜索', 'Save search')}
      </Btn>
    ) : null
  return pins.length ? (
    <div className="store-pins">
      <b>{t('保存的搜索', 'Saved searches')}</b>
      {pins.map((q) => (
        <div key={q}>
          <button disabled={busy} title={q} onClick={() => search(q)}>
            <Search />
            <span>{q}</span>
          </button>
          <IconBtn
            label={t('移除搜索', 'Forget search') + ' · ' + q}
            disabled={saving}
            onClick={() => toggle(q, false)}
          >
            <X />
          </IconBtn>
        </div>
      ))}
    </div>
  ) : null
}
export type Filters = { kind: string; order: string; library: string }
export const defaults: Filters = { kind: '', order: 'default', library: '' }
export function StoreFilters({
  value,
  set,
  count,
  total,
  reset,
}: {
  value: Filters
  set: (v: Filters) => void
  count: number
  total: number
  reset: () => void
}) {
  const { t } = useApp()
  return (
    <div className="store-filters">
      <SlidersHorizontal />
      <select
        aria-label={t('运行环境', 'Runtime')}
        value={value.kind}
        onChange={(e) => set({ ...value, kind: e.target.value })}
      >
        <option value="">{t('全部环境', 'All runtimes')}</option>
        {Object.entries(formatsLabel).map(([k, v]) => (
          <option value={k} key={k}>
            {v}
          </option>
        ))}
      </select>
      <select
        aria-label={t('入库状态', 'Library status')}
        value={value.library}
        onChange={(e) => set({ ...value, library: e.target.value })}
      >
        <option value="">{t('全部状态', 'All statuses')}</option>
        <option value="new">{t('未添加', 'Not added')}</option>
        <option value="installed">{t('已添加', 'In library')}</option>
        <option value="saved">{t('心愿单内', 'Wishlisted')}</option>
      </select>
      <select
        aria-label={t('排序方式', 'Sort by')}
        value={value.order}
        onChange={(e) => set({ ...value, order: e.target.value })}
      >
        <option value="default">{t('目录顺序', 'Source order')}</option>
        <option value="name">{t('按名称', 'Name A–Z')}</option>
        <option value="remote">{t('远程优先', 'Remote first')}</option>
        <option value="local">{t('本地优先', 'Local first')}</option>
      </select>
      <small role="status">
        {count} / {total}
      </small>
      <button className="link" onClick={reset}>
        <RefreshCw />
        {t('重置', 'Reset')}
      </button>
    </div>
  )
}
export function Comparison({
  items,
  remove,
  clear,
  detail,
  source,
}: {
  items: Listing[]
  remove: (x: Listing) => void
  clear: () => void
  detail: (x: Listing) => void
  source: string
}) {
  const [show, setShow] = useState(false)
  const { t, view } = useApp()
  if (!items.length) return null
  const unknown = t('未提供', 'Not reported')
  const fields = (x: Listing) =>
    [
      ...(x.packages ?? []).flatMap((v) => [
        ...(v.environmentVariables ?? []),
        ...(v.packageArguments ?? []),
        ...(v.runtimeArguments ?? []),
      ]),
      ...(x.remotes ?? []).flatMap((v) => v.headers ?? []),
    ].filter((f) => f.isRequired)
  const address = (raw: string) => {
    try {
      return new URL(raw).hostname
    } catch {
      return unknown
    }
  }
  return (
    <>
      <div className="compare-tray" role="region" aria-label={t('待对比', 'Compare selection')}>
        <GitCompareArrows />
        <b>{items.length} / 3</b>
        <div>
          {items.map((x) => (
            <button
              key={x.name}
              title={x.name}
              aria-label={t('移出对比', 'Remove from comparison') + ' ' + x.name}
              onClick={() => remove(x)}
            >
              <span>{title(x)}</span>
              <X />
            </button>
          ))}
        </div>
        <Btn className="primary" disabled={items.length < 2} onClick={() => setShow(true)}>
          {t('对比工具', 'Compare tools')}
        </Btn>
        <IconBtn label={t('清空对比', 'Clear selection')} onClick={clear}>
          <X />
        </IconBtn>
      </div>
      {show && (
        <Modal
          title={t('工具对比', 'Compare tools')}
          subtitle={source}
          size="compare-dialog"
          close={() => setShow(false)}
        >
          <div
            className="compare-grid"
            style={{ gridTemplateColumns: 'repeat(' + items.length + ', minmax(0, 1fr))' }}
          >
            {items.map((x) => {
              const f = fields(x)
              const criteria = [
                [t('目录版本', 'Registry version'), x.version || unknown],
                [
                  t('运行环境与连接', 'Runtimes and endpoints'),
                  formats(x)
                    .map((s) => formatsLabel[s] ?? s)
                    .join(' · ') || unknown,
                ],
                [
                  t('软件包', 'Packages'),
                  [...new Set(x.packages?.map((p) => p.identifier))].join(', ') || '—',
                ],
                [
                  t('远程主机', 'Remote hosts'),
                  [...new Set(x.remotes?.map((p) => address(p.url)))].join(', ') || '—',
                ],
                [
                  t('各方式必填项', 'Required across options'),
                  f.length
                    ? [
                        ...new Set(
                          f.map((k) => k.name || k.valueHint || t('位置参数', 'Positional input')),
                        ),
                      ].join(', ')
                    : t('未列出', 'None listed'),
                ],
                [
                  t('工具库', 'Library'),
                  view.servers.some((s) => s.origin === x.name)
                    ? t('已添加', 'Added')
                    : t('未添加', 'Not added'),
                ],
              ]
              return (
                <article key={x.name}>
                  <div>
                    <h3>{title(x)}</h3>
                    <small>{x.name}</small>
                  </div>
                  {criteria.map(([k, v]) => (
                    <div key={k}>
                      <small>{k}</small>
                      <p>{v}</p>
                    </div>
                  ))}
                  <Btn
                    onClick={() => {
                      setShow(false)
                      detail(x)
                    }}
                  >
                    {t('查看详情', 'View details')}
                    <ArrowUpRight />
                  </Btn>
                </article>
              )
            })}
          </div>
          <small>
            {t(
              '仅比较已加载的目录声明。各安装方式的必填项可能不同，请在详情中核对。',
              'Compares loaded listings only. Requirements vary by install option. Verify them in details.',
            )}
          </small>
        </Modal>
      )}
    </>
  )
}
