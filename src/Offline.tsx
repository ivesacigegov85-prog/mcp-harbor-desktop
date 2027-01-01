import { useEffect, useMemo, useState } from 'react'
import { Database, HardDrive, RefreshCw, Trash2, WifiOff, Check, Bookmark } from 'lucide-react'
import { api, stamp } from './api'
import { Btn, Empty, ErrorBox, SearchBox, Spinner, useApp } from './ui'

type Card = {
  name: string
  title: string
  version: string
  description: string
  registry: string
  source: string
  fetched: number
  formats: string[]
}

export function Offline({
  resolve,
  browse,
  busy,
  clear,
  bookmark,
}: {
  resolve: (registry: string, name: string) => void
  browse: () => void
  busy: boolean
  clear: () => void
  bookmark: (registry: string, name: string) => React.ReactNode
}) {
  const { t, view, confirm, error, navigate, notify } = useApp()
  const [data, setData] = useState<Card[]>()
  const [query, setQuery] = useState('')
  const [scope, setScope] = useState('')
  const [failure, setFailure] = useState<unknown>()
  const [revision, retry] = useState(0)
  const [clearing, setClearing] = useState(false)
  const saved = view.profiles.find((p) => p.id === view.active)?.saved
  useEffect(() => {
    let mounted = true
    setFailure(undefined)
    void api<Card[]>('catalog', { id: view.active })
      .then((rows) => {
        if (mounted) setData(rows)
      })
      .catch((e) => {
        if (mounted) setFailure(e)
      })
    return () => {
      mounted = false
    }
  }, [view.active, revision])
  const rows = useMemo(() => {
    const terms = query.normalize('NFKC').toLowerCase().trim().split(/\s+/)
    return (data ?? []).filter((x) => {
      if (scope === 'saved' && !saved?.some((b) => b.source === x.registry && b.name === x.name))
        return false
      if (scope === 'new' && view.servers.some((s) => s.origin === x.name)) return false
      const text = [x.name, x.title, x.description, x.version, x.source, ...x.formats]
        .join(' ')
        .normalize('NFKC')
        .toLowerCase()
      return terms.every((term) => text.includes(term))
    })
  }, [data, query, scope, saved, view.servers])
  const [limit, setLimit] = useState(24)
  async function purge() {
    if (
      !(await confirm({
        title: t('清除当前方案的离线目录？', 'Clear this profile’s offline catalog?'),
        body: t(
          '仅删除此方案缓存的目录记录。已安装服务、心愿单和固定搜索均会保留。',
          'Deletes cached pages for this profile. Installed servers, wishlist and pinned searches will stay intact.',
        ),
        label: t('清除缓存', 'Clear cache'),
        danger: true,
      }))
    )
      return
    setClearing(true)
    try {
      await api('clearCatalog', { id: view.active, confirmed: true })
      clear()
      setData([])
      setQuery('')
      setScope('')
      notify(t('已清除本方案的目录缓存', 'Catalog cache cleared for this profile'))
    } catch (e) {
      error(e)
    } finally {
      setClearing(false)
    }
  }
  if (failure)
    return (
      <>
        <ErrorBox error={failure} />
        <Btn onClick={() => retry((v) => v + 1)}>{t('重试', 'Retry')}</Btn>
      </>
    )
  if (!data)
    return (
      <div className="loading">
        <Spinner />
        {t('读取本机目录…', 'Reading local catalog…')}
      </div>
    )
  if (!data.length)
    return (
      <section className="card">
        <Empty
          icon={<HardDrive />}
          title={t('还没有离线记录', 'No cached listings yet')}
          info={t(
            '浏览官方目录后，可在这里离线检索本方案最近访问的 25 页。',
            'Browse the Registry to search this profile’s last 25 pages offline.',
          )}
        >
          <Btn onClick={browse}>{t('浏览目录', 'Explore registry')}</Btn>
        </Empty>
      </section>
    )
  return (
    <section className="offline-shelf">
      <div className="card offline-tools">
        <div className="toolbar">
          <div className="flex items-center gap-2">
            <span className="tile blue">
              <WifiOff />
            </span>
            <div>
              <h2>{t('离线目录', 'Offline catalog')}</h2>
              <small>
                {t(
                  '最近 25 页 · 仅在本机搜索 · 联网核对后可配置',
                  'Last 25 pages · Local search · Refresh online before setup',
                )}
              </small>
            </div>
          </div>
          <Btn disabled={busy || clearing} onClick={purge}>
            <Trash2 />
            {t('清除缓存', 'Clear cache')}
          </Btn>
        </div>
        <div className="toolbar">
          <SearchBox
            value={query}
            onChange={(v) => {
              setQuery(v)
              setLimit(24)
            }}
            placeholder={t(
              '搜索名称、描述、版本或格式',
              'Search names, descriptions, versions or formats',
            )}
          />
          <select
            aria-label={t('按收藏状态筛选', 'Filter offline catalog')}
            value={scope}
            onChange={(e) => {
              setScope(e.target.value)
              setLimit(24)
            }}
          >
            <option value="">{t('全部记录', 'All entries')}</option>
            <option value="saved">{t('心愿单', 'Wishlist')}</option>
            <option value="new">{t('未添加', 'Not installed')}</option>
          </select>
          <small role="status">
            {rows.length} / {data.length}
          </small>
        </div>
      </div>
      {rows.slice(0, limit).map((x) => {
        const installed = view.servers.find((s) => s.origin === x.name)
        return (
          <article className="card local-listing" key={x.registry + '|' + x.name}>
            <div className="flex items-center gap-2">
              <Database />
              <h3>{x.title || x.name.split('/').at(-1)}</h3>
              {x.version && <span className="tag">{x.version}</span>}
              {installed && (
                <small className="positive">
                  <Check />
                  {t('已添加', 'In library')}
                </small>
              )}
              <span className="grow" />
              {bookmark(x.registry, x.name)}
            </div>
            <small>{x.name}</small>
            <p>{x.description}</p>
            <div className="flex gap-1 flex-wrap">
              {x.formats.map((f) => (
                <span className="tag" key={f}>
                  {f}
                </span>
              ))}
            </div>
            <div className="toolbar">
              <small>
                {x.source} · {stamp(x.fetched, true)}
              </small>
              {installed ? (
                <Btn onClick={() => navigate('servers', installed.id)}>
                  {t('查看服务', 'View server')}
                </Btn>
              ) : (
                <Btn disabled={busy || clearing} onClick={() => resolve(x.registry, x.name)}>
                  <RefreshCw />
                  {t('联网核对', 'Verify online')}
                </Btn>
              )}
            </div>
          </article>
        )
      })}
      {!rows.length && (
        <Empty
          icon={scope === 'saved' ? <Bookmark /> : <Database />}
          title={t('没有匹配的离线记录', 'No offline matches')}
        >
          <Btn
            onClick={() => {
              setQuery('')
              setScope('')
            }}
          >
            {t('清除筛选', 'Clear filters')}
          </Btn>
        </Empty>
      )}
      {rows.length > limit && (
        <div className="center">
          <Btn onClick={() => setLimit((n) => n + 24)}>{t('显示更多', 'Show more')}</Btn>
        </div>
      )}
    </section>
  )
}
