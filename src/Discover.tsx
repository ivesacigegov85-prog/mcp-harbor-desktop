import { useEffect, useRef, useState } from 'react'
import { Offline } from './Offline'
import { Comparison, StoreCollections, StoreFilters, StorePins, formats, defaults } from './Store'
import { Sparkles, GitCompareArrows } from 'lucide-react'
import { templates } from './extensions'
import {
  ShieldCheck,
  Search,
  FolderOpen,
  AppWindow,
  Bookmark,
  BookmarkCheck,
  ArrowUpRight,
  Star,
  Clock3,
  Cloud,
  Boxes,
  BookOpen,
  Code2,
  Database,
  Globe,
  ExternalLink,
  ArrowRight,
  Plus,
  Check,
  Package,
  FileText,
  ChevronRight,
  RefreshCw,
} from 'lucide-react'
import {
  api,
  type Artifact,
  type Catalog,
  type Field as VarField,
  type Listing,
  type Remote,
  type Requirements,
  type Server,
  uid,
  empty,
  stamp,
  openLink,
} from './api'
import {
  Btn,
  IconBtn,
  useApp,
  Info,
  Empty,
  SearchBox,
  Spinner,
  Heading,
  Section,
  Tabs,
  Modal,
  ErrorBox,
} from './ui'

const catalogGroups = [
  ['all', '全部', 'All', ''],
  ['dev', '开发', 'Development', 'developer|code|github|gitlab|software|debug|repository|api\\b'],
  ['data', '数据', 'Data', 'query|database|analysis|analytics|sql|warehouse'],
  ['web', '浏览器', 'Web', 'browser|crawl|scrap|web|playwright'],
  ['docs', '文档', 'Docs', 'document|docs|knowledge|search|files?|pdf'],
  ['cloud', '云服务', 'Cloud', 'cloud|infrastructure|aws|deploy|kubernetes'],
] as const
function category(x: Listing) {
  return catalogGroups.slice(1).filter((g) => new RegExp(g[3], 'i').test(x.name + ' ' + x.description))
}
function friendly(x: Listing) {
  return x.title || x.name.split('/').at(-1) || x.name
}
function options(item: Listing) {
  const packages = (item.packages || []).filter(
    (p) => ['npm', 'pypi', 'oci'].includes(p.registryType) && p.transport?.type === 'stdio',
  )
  const remotes = (item.remotes || []).filter((p) => ['streamable-http', 'sse'].includes(p.type))
  return [...packages, ...remotes]
}
function versionInfo(p: Artifact) {
  let v = p.version,
    name = p.identifier
  if (p.registryType === 'oci' && name.lastIndexOf(':') > name.lastIndexOf('/')) {
    const n = name.lastIndexOf(':')
    v = name.slice(n + 1)
    name = name.slice(0, n)
  }
  return { kind: p.registryType as NonNullable<Server['package']>['kind'], version: v || '', name }
}
function details(s: Listing, p: Artifact | Remote) {
  const local = 'registryType' in p
  const fields: VarField[] = local ? p.environmentVariables || [] : p.headers || []
  const args = local ? p.packageArguments || [] : []
  const draft: Server = {
    ...empty,
    name: friendly(s),
    key: uid(s.name.split('/').at(-1) ?? s.name),
    origin: s.name,
    transport: local ? 'stdio' : p.type === 'sse' ? 'sse' : 'http',
    url: local ? '' : p.url,
    package: local ? { ...versionInfo(p), origin: s.name } : undefined,
    vars: fields.map((f) => ({ name: f.name, required: !!f.isRequired })),
    args: args.flatMap((a) =>
      a.value && !a.isSecret && !a.value.includes('{')
        ? [...(a.type === 'named' && a.name ? [a.name] : []), a.value]
        : [],
    ),
  }
  return {
    server: draft,
    install: local,
    requirements: args
      .map((a) => (a.isRequired ? '* ' : '') + (a.name || a.valueHint || '') + ' ' + a.description)
      .join(' · '),
    requiredArgs: args.filter((a) => a.isRequired).length,
  }
}
// Editorial links only. Cards resolve their exact publisher ID with the
// registry on demand. Versions and install instructions are never hardcoded.
const picks = [
  [
    'io.github.modelcontextprotocol/server-filesystem',
    'Filesystem',
    '访问指定文件夹',
    'Work with selected folders',
    FolderOpen,
    'ocean',
  ],
  [
    'io.github.microsoft/playwright-mcp',
    'Playwright MCP',
    '操作浏览器',
    'Automate the browser',
    AppWindow,
    'reef',
  ],
  [
    'io.github.upstash/context7',
    'Context7',
    '查阅最新开发文档',
    'Find current developer docs',
    BookOpen,
    'iris',
  ],
] as const

function SaveListing({ source, name }: { source: string; name: string }) {
  const { view, t, refresh, error, notify } = useApp()
  const saved = view.profiles
    .find((p) => p.id === view.active)
    ?.saved?.some((b) => b.source === source && b.name === name)
  const [writing, setWriting] = useState(false)
  async function toggle() {
    setWriting(true)
    try {
      await api(saved ? 'unbookmark' : 'bookmark', { id: view.active, source, name })
      await refresh()
      notify(
        saved
          ? t('已从心愿单移除', 'Removed from wishlist')
          : t('已加入当前方案的心愿单', 'Added to this profile’s wishlist'),
      )
    } catch (e) {
      error(e)
    } finally {
      setWriting(false)
    }
  }
  return (
    <IconBtn
      className={saved ? 'bookmark-btn on' : 'bookmark-btn'}
      aria-pressed={!!saved}
      disabled={writing}
      label={saved ? t('移出心愿单', 'Remove from wishlist') : t('加入心愿单', 'Add to wishlist')}
      onClick={toggle}
    >
      {saved ? <BookmarkCheck /> : <Bookmark />}
    </IconBtn>
  )
}

// Each installer has a fixed upstream. Never reinterpret a package from a
// different ecosystem or registry as one served by the default endpoint.
function knownOrigin(p: Artifact) {
  if (!p.registryBaseUrl) return true
  const base = p.registryBaseUrl.replace(/\/$/, '')
  if (p.registryType === 'npm') return base === 'https://registry.npmjs.org'
  if (p.registryType === 'pypi') return ['https://pypi.org', 'https://pypi.org/simple'].includes(base)
  const ghcr = p.identifier.startsWith('ghcr.io/')
  return ghcr
    ? base === 'https://ghcr.io'
    : ['https://docker.io', 'https://registry-1.docker.io'].includes(base)
}

function Detail({
  item,
  close,
  source,
  registry,
}: {
  item: Listing
  close: () => void
  source: string
  registry: string
}) {
  const { t, edit, view, navigate } = useApp()
  const [index, setIndex] = useState(0)
  const [repo, setRepo] = useState({ license: item.license, stars: item.stars })
  const [meta, setMeta] = useState<Requirements>()
  const opts = options(item),
    p = opts[index]
  const pkg = p && 'registryType' in p ? p : null
  const data = p ? details(item, p) : undefined
  const active = view.servers.find((s) => s.origin === item.name)
  const blocked =
    pkg &&
    ((pkg.runtimeArguments || []).some((a) => a.isRequired) ||
      (pkg.packageArguments || []).some((a) => a.isSecret) ||
      !knownOrigin(pkg))
  const [checking, setChecking] = useState(false)
  const [issue, setIssue] = useState<unknown>()
  const [attempt, retry] = useState(0)
  useEffect(() => {
    if (!item.page?.cached && item.repository.url && repo.stars == null)
      void api<typeof repo>('repository', { input: item.repository.url })
        .then(setRepo)
        .catch(() => {})
  }, [item])
  useEffect(() => {
    let valid = true
    setMeta(undefined)
    setIssue(undefined)
    const verify = !!data?.server.package && !blocked && !item.page?.cached
    setChecking(verify)
    if (verify && data)
      void api<Requirements>('metadata', { server: data.server })
        .then((v) => {
          if (valid) setMeta(v)
        })
        .catch((e) => {
          if (valid) setIssue(e)
        })
        .finally(() => {
          if (valid) setChecking(false)
        })
    return () => {
      valid = false
    }
  }, [index, item, attempt])
  const unknown = t('未提供', 'Not reported')
  return (
    <Modal
      title={friendly(item)}
      subtitle={item.name}
      close={close}
      footer={
        <>
          <SaveListing source={registry} name={item.name} />
          {item.repository.url && (
            <Btn onClick={() => openLink(item.repository.url)}>
              <ExternalLink />
              {t('项目仓库', 'Repository')}
            </Btn>
          )}
          {active ? (
            <Btn className="primary" onClick={() => navigate('servers', active.id)}>
              {t('查看服务', 'View server')}
            </Btn>
          ) : (
            <Btn
              className="primary"
              disabled={!data || !!blocked || !!item.page?.cached}
              onClick={() => {
                if (data) {
                  close()
                  edit(data)
                }
              }}
            >
              {pkg ? t('配置安装', 'Set up install') : t('配置连接', 'Set up connection')}
              <ArrowRight />
            </Btn>
          )}
        </>
      }
    >
      <p>{item.description}</p>
      {p && (
        <div className="store-impact">
          <ShieldCheck />
          <div>
            <b>
              {pkg
                ? t('本机运行', 'Runs on this computer')
                : t('远程连接', 'Connects to an external host')}
            </b>
            <p>
              {pkg
                ? t(
                    '程序将获得当前用户权限。确认安装前可以核对完整命令和目录。',
                    'Runs with your account’s access. Review the command and directory before installing.',
                  )
                : t(
                    '连接时会向所选地址发送已配置的请求头。',
                    'Configured headers are sent to the selected endpoint when connecting.',
                  )}
            </p>
          </div>
        </div>
      )}
      {item.page?.cached && (
        <Info warn>
          {t(
            '当前是离线副本。请联网重新查询，核对发布者和版本后再配置。',
            'This is a cached copy. Search online again to verify the publisher and version before setup.',
          )}
        </Info>
      )}
      {checking && (
        <p className="flex gap-2 items-center mini" role="status">
          <Spinner />
          {t('正在核对包源元数据…', 'Checking package metadata…')}
        </p>
      )}
      {!!issue && (
        <div className="metadata-warning">
          <ErrorBox error={issue} />
          <Btn onClick={() => retry((n) => n + 1)}>
            <RefreshCw />
            {t('重新核对软件包', 'Retry package check')}
          </Btn>
        </div>
      )}
      <dl className="facts">
        <div>
          <dt>{t('来源', 'Source')}</dt>
          <dd>{source}</dd>
        </div>
        <div>
          <dt>
            {item.page?.cached
              ? t('缓存版本', 'Cached version')
              : t('目录最新版本', 'Latest in registry')}
          </dt>
          <dd>{item.version}</dd>
        </div>
        <div>
          <dt>{t('许可证', 'License')}</dt>
          <dd>{repo.license || meta?.license || unknown}</dd>
        </div>
        <div>
          <dt>GitHub stars</dt>
          <dd>{repo.stars?.toLocaleString() ?? unknown}</dd>
        </div>
        <div>
          <dt>{t('支持平台', 'Platforms')}</dt>
          <dd>
            {[meta?.platforms?.join(', '), meta?.architectures?.join(', ')]
              .filter(Boolean)
              .join(' · ') || unknown}
          </dd>
        </div>
        <div>
          <dt>{t('运行要求', 'Requires')}</dt>
          <dd>
            {pkg
              ? (pkg.registryType === 'pypi'
                  ? 'Python'
                  : pkg.registryType === 'npm'
                    ? ['Node.js', meta?.engine, '+ npm', meta?.npmEngine].filter(Boolean).join(' ')
                    : 'Docker') +
                ' ' +
                (pkg.registryType === 'npm' ? '' : meta?.engine || '')
              : p
                ? t('网络连接', 'Network access')
                : unknown}
          </dd>
        </div>
      </dl>
      {opts.length ? (
        <>
          <h3>{t('选择安装或连接方式', 'Choose a package or endpoint')}</h3>
          <div className="option-list">
            {opts.map((a, i) => (
              <button key={i} className={i === index ? 'chosen' : ''} onClick={() => setIndex(i)}>
                <span className="tag">{'registryType' in a ? a.registryType : a.type}</span>
                <span>{'registryType' in a ? a.identifier + ' ' + (a.version ?? '') : a.url}</span>
                {index === i && <Check />}
              </button>
            ))}
          </div>
          {data?.server.vars.map((v) => (
            <div className="flex items-center gap-2" key={v.name}>
              <span className="tag">{v.name}</span>
              {v.required ? t('必填', 'Required') : t('选填', 'Optional')}
            </div>
          ))}
          {data?.requirements && <p>{data.requirements}</p>}
        </>
      ) : null}
      {(!opts.length || blocked) && (
        <Info warn>
          {t(
            '该包使用自定义源、运行参数或暂不支持的格式。请核对上游安装文档后手动添加。',
            'This format, source or runtime argument requires manual setup. Check the publisher’s instructions.',
          )}
        </Info>
      )}
      {active && view.stats[active.id].state === 'running' ? (
        <Btn onClick={() => navigate('playground', active.id)}>
          {t('查看实际工具列表', 'Open live tools')}
        </Btn>
      ) : (
        <Info>
          {t(
            '工具列表由服务在连接时提供。目录记录不代表安全认证。',
            'Tools are listed by the connected server. A directory entry does not certify safety.',
          )}
        </Info>
      )}
    </Modal>
  )
}
export function Discover() {
  const { t, view, refresh, notify, error, edit, navigate, ask, hint, browse } = useApp()
  const remembered = hint ? undefined : browse.current
  const [filters, setFilters] = useState(remembered?.filters ?? defaults)
  const [compare, setCompare] = useState<Listing[]>(remembered?.compare ?? [])
  const [query, setQuery] = useState(remembered?.term ?? '')
  const [tab, setTab] = useState<'browse' | 'popular' | 'local' | 'saved' | 'offline'>(
    hint?.tab ?? 'browse',
  )
  const [loading, setLoading] = useState(false)
  const [result, setResult] = useState<Catalog | undefined>(remembered?.result)
  const [selected, setSelected] = useState<Listing>()
  const [err, setErr] = useState<unknown>()
  const [filter, setFilter] = useState(remembered?.filter ?? 'all')
  const [term, setTerm] = useState(remembered?.term ?? '')
  const [sources, setSources] = useState<string[]>(['official'])
  const [source, setSource] = useState(remembered?.source ?? 'official')
  const [detailSource, setDetailSource] = useState({ registry: 'official', source: 'MCP Registry' })
  const request = useRef(0)
  const visited = useRef(new Set<string>())
  const initialScroll = useRef(remembered?.scroll ?? 0)
  const saved = view.profiles.find((p) => p.id === view.active)?.saved ?? []
  const resetFilters = () => {
    setFilters(defaults)
    setFilter('all')
  }
  function toggleCompare(x: Listing) {
    setCompare((rows) =>
      rows.some((y) => x.name === y.name)
        ? rows.filter((y) => x.name !== y.name)
        : rows.length < 3
          ? [...rows, x]
          : rows,
    )
  }
  function present(x: Listing, registry: string, page: Catalog) {
    const info = x.page ?? { source: page.source, cached: page.cached, fetched: page.fetched }
    setDetailSource({
      registry,
      source:
        info.source +
        ' · ' +
        (info.cached ? t('缓存', 'Cached') + ' · ' : '') +
        stamp(info.fetched, true),
    })
    setSelected({ ...x, page: info })
  }
  async function resolveItem(registry: string, name: string) {
    if (loading) return
    const id = ++request.current
    setLoading(true)
    setErr(undefined)
    try {
      const data = await api<Catalog>('search', { source: registry, input: name })
      if (request.current !== id) return
      const item = data.items.find((row) => row.name === name)
      if (!item) throw Error('upstream')
      present(item, registry, data)
    } catch (e) {
      if (request.current === id) setErr(e)
    } finally {
      if (request.current === id) setLoading(false)
    }
  }
  useEffect(() => {
    void api<string[]>('sources').then(setSources).catch(error)
    if (hint?.query) void search(hint.query)
    const main = document.querySelector('main')
    const frame = requestAnimationFrame(() => {
      if (initialScroll.current) main?.scrollTo(0, initialScroll.current)
    })
    const track = () => {
      if (main && browse.current && main.querySelector('.discovery'))
        browse.current.scroll = main.scrollTop
    }
    main?.addEventListener('scroll', track)
    return () => {
      request.current++
      cancelAnimationFrame(frame)
      main?.removeEventListener('scroll', track)
    }
  }, [])
  useEffect(() => {
    if (tab === 'browse' && !loading && !err) {
      browse.current = {
        source,
        result,
        term: result ? term : '',
        compare,
        filter,
        filters,
        scroll: document.querySelector('main')?.scrollTop ?? 0,
      }
    }
  }, [tab, loading, result, term, compare, filter, filters, source, err, browse])
  function switchTab(next: typeof tab) {
    if (next === tab && next !== 'popular') return
    request.current++
    setLoading(false)
    setSelected(undefined)
    setErr(undefined)
    setTab(next)
    const stored = next === 'browse' ? browse.current : undefined
    setFilters(stored?.filters ?? defaults)
    setFilter(stored?.filter ?? 'all')
    setCompare(stored?.compare ?? [])
    setResult(stored?.result)
    setSource(stored?.source ?? 'official')
    setTerm(stored?.term ?? '')
    setQuery(stored?.term ?? '')
    if (next === 'popular') void search('', false, true)
  }
  async function search(q: string, next = false, popular = false) {
    const id = ++request.current
    const registry = popular ? 'official' : source
    if (!next) {
      visited.current.clear()
      resetFilters()
      setSelected(undefined)
    }
    setTerm(q)
    setQuery(q)
    setLoading(true)
    setErr(undefined)
    setTab(popular ? 'popular' : 'browse')
    if (!next) setResult(undefined)
    const cursor = next ? (result?.cursor ?? '') : ''
    try {
      const page = await api<Catalog>('search', {
        input: q,
        source: registry,
        cursor,
        popular,
      })
      if (request.current !== id) return
      if (cursor) visited.current.add(cursor)
      if (visited.current.has(page.cursor)) page.cursor = ''
      const info = { source: page.source, fetched: page.fetched, cached: page.cached }
      const items = page.items.map((x) => ({ ...x, page: info }))
      const previous = next && result ? result.items : []
      const merged = new Map(previous.map((x) => [x.name, x]))
      for (const item of items) merged.set(item.name, item)
      setResult({
        ...page,
        items: [...merged.values()],
        cached: items.some((x) => x.page.cached) || previous.some((x) => x.page?.cached === true),
      })
      setCompare((rows) => rows.map((row) => merged.get(row.name) ?? row))
    } catch (e) {
      if (request.current === id) setErr(e)
    } finally {
      if (request.current === id) setLoading(false)
    }
  }
  const builtins = [
    [
      'toolbox',
      'Harbor Toolbox',
      t(
        '格式化 JSON、文本统计、URL 编码和世界时间。',
        'Format JSON, analyze text, encode URLs and read the time.',
      ),
      Boxes,
    ],
    [
      'clock',
      'World Clock',
      t('查询 IANA 时区中的实时时间。', 'Get the time in an IANA time zone.'),
      Clock3,
    ],
    [
      'text',
      'Text Studio',
      t('本地文本计数、校验 JSON 和编码。', 'Local text metrics, JSON validation and encoding.'),
      FileText,
    ],
  ] as const
  async function add(name: string) {
    try {
      await api('builtin', { name })
      await refresh()
      notify(t('已添加到我的服务', 'Added to My Servers'))
    } catch (e) {
      error(e)
    }
  }
  const filtered = (result?.items ?? []).filter((item) => {
    if (filter !== 'all' && !category(item).some((row) => row[0] === filter)) return false
    if (filters.kind && !formats(item).includes(filters.kind)) return false
    const installed = view.servers.some((s) => s.origin === item.name)
    if ((filters.library === 'installed' && !installed) || (filters.library === 'new' && installed))
      return false
    if (filters.library === 'saved' && !saved.some((s) => s.source === source && s.name === item.name))
      return false
    return true
  })
  if (filters.order === 'name') filtered.sort((a, b) => friendly(a).localeCompare(friendly(b)))
  if (filters.order === 'local' || filters.order === 'remote') {
    const priority = (x: Listing) =>
      Number(options(x).some((p) => 'registryType' in p === (filters.order === 'local')))
    filtered.sort((a, b) => priority(b) - priority(a))
  }
  function openDetail(x: Listing) {
    if (!result) return
    present(x, source, result)
  }
  return (
    <>
      <Heading
        title={t('发现服务', 'Discover')}
        sub={t(
          '按需查询公开目录，或使用离线内置服务。',
          'Search the public directory on demand or use built-in servers offline.',
        )}
      >
        <Btn className="assistant-open" onClick={() => ask(query ? t('帮我找', 'Find ') + query : '')}>
          <Sparkles />
          {t('问助手', 'Ask Harbor')}
        </Btn>
        <Btn onClick={() => edit()}>
          <Plus />
          {t('手动添加', 'Add manually')}
        </Btn>
      </Heading>
      <div className="toolbar">
        <Tabs
          value={tab}
          choices={[
            ['browse', t('官方目录', 'Registry')],
            ['popular', t('热门服务', 'Popular')],
            ['local', t('离线服务', 'Built-in')],
            ['offline', t('离线目录', 'Offline catalog')],
            [
              'saved',
              <span className="wish-tab">
                {t('心愿单', 'Wishlist')}
                {saved.length > 0 && <em>{saved.length}</em>}
              </span>,
            ],
          ]}
          onChange={switchTab}
        />
        {sources.length > 1 && tab === 'browse' && (
          <select
            value={source}
            onChange={(e) => {
              setCompare([])
              resetFilters()
              request.current++
              setErr(undefined)
              setLoading(false)
              setSource(e.target.value)
              setResult(undefined)
            }}
          >
            {sources.map((x) => (
              <option key={x}>{x}</option>
            ))}
          </select>
        )}
      </div>
      {tab === 'browse' && (
        <section className={'card discovery' + (!result ? ' explore-hero' : '')}>
          {!result && (
            <>
              <div className="explore-chart" aria-hidden="true">
                <svg viewBox="0 0 400 192" fill="none">
                  <g stroke="currentColor" strokeWidth="1">
                    {[40, 65, 90, 115, 140, 165].map((r) => (
                      <circle key={r} cx="293" cy="110" r={r} />
                    ))}
                    <path
                      d="M100 110h302M293 -30v240M172 -10l232 233M151 252L399 4"
                      strokeDasharray="4 6"
                    />
                  </g>
                  <path
                    d="M174 163 C222 102 256 183 341 112"
                    stroke="#8dddfc"
                    strokeWidth="2"
                    strokeDasharray="4 6"
                  />
                  <circle cx="176" cy="161" r="5" fill="#aaf6fa" />
                  <path d="M268 118 303 36 299 114Z" fill="#fbffff" />
                  <path d="M309 55 342 110 304 114Z" fill="#94e7ff" />
                  <path d="m257 125 93-12-25 23-48 1Z" fill="#fff" />
                  <path d="M233 147q33-18 71-5t68-4q-35 23-70 10t-69-1Z" fill="#61d4f3" />
                </svg>
              </div>
              <div className="explore-label">{source === 'official' ? 'MCP Registry' : source}</div>
              <h2>{t('为 AI 找到合适的工具', 'Find the right tools for your AI')}</h2>
            </>
          )}
          <form
            onSubmit={(e) => {
              e.preventDefault()
              void search(query)
            }}
            className="search-form"
          >
            <SearchBox
              value={query}
              onChange={setQuery}
              placeholder={t(
                '搜索 MCP Registry，例如 filesystem',
                'Search MCP Registry, e.g. filesystem',
              )}
            />
            <Btn type="submit" className="primary" disabled={loading}>
              {loading ? <Spinner /> : <Search />}
              {t('搜索', 'Search')}
            </Btn>
          </form>
          <div className="suggestions">
            {result && (
              <button
                onClick={() => {
                  request.current++
                  setLoading(false)
                  setErr(undefined)
                  setResult(undefined)
                  setQuery('')
                  setCompare([])
                  resetFilters()
                }}
              >
                {t('返回精选', 'Back to picks')}
              </button>
            )}
            <span>{t('快速搜索', 'Try')}</span>
            {['filesystem', 'playwright', 'context7', 'github', 'postgres'].map((x) => (
              <button key={x} onClick={() => search(x)}>
                {x}
              </button>
            ))}
            <button onClick={() => search('')}>{t('全部', 'Browse all')} →</button>
          </div>
        </section>
      )}
      {tab === 'browse' && source === 'official' && !result && !loading && (
        <>
          <StorePins busy={loading} search={(q) => search(q)} />
          <StoreCollections search={(q) => search(q)} />
          <div className="store-cap">
            <h2>{t('精选快捷入口', 'Quick picks')}</h2>
            <small>{t('打开时从官方目录核对', 'Verified against the Registry on open')}</small>
          </div>
        </>
      )}
      {tab === 'popular' && (
        <Info>
          {t(
            '在 8 个预选的官方目录标识中，按实际获取的 GitHub 仓库星标排序。仅显示返回有效数据的仓库，星标不代表下载量。',
            'Ranks a sample of 8 registry IDs by current GitHub repository stars. Only verified counts appear. Stars do not measure downloads.',
          )}
        </Info>
      )}
      <ErrorBox error={err} />
      {!!err && (tab === 'browse' || tab === 'popular') && (
        <div className="flex gap-2 mb-4">
          <Btn onClick={() => search(term, !!result?.cursor, tab === 'popular')}>
            <RefreshCw />
            {t('重试', 'Retry')}
          </Btn>
          <Btn onClick={() => switchTab('offline')}>{t('查看离线目录', 'Open offline catalog')}</Btn>
        </div>
      )}
      {loading && !result && (
        <div className="loading">
          <Spinner />
          {t('读取目录…', 'Loading registry…')}
        </div>
      )}
      {tab === 'offline' && (
        <Offline
          resolve={resolveItem}
          browse={() => switchTab('browse')}
          busy={loading}
          clear={() => {
            browse.current = undefined
            setCompare([])
            setResult(undefined)
          }}
          bookmark={(registry, name) => <SaveListing source={registry} name={name} />}
        />
      )}
      {tab === 'saved' && (
        <Section
          title={t('我的心愿单', 'My wishlist')}
          action={
            <small>
              {t('只保存目录标识，点击查看时联网', 'Saves IDs locally. Open an item to fetch details.')}
            </small>
          }
        >
          {saved.length ? (
            saved.map(({ source: registry, name }) => {
              const active = view.servers.find((s) => s.origin === name)
              return (
                <div className="native-row wishlist-row" key={registry + '|' + name}>
                  <span className="tile blue">
                    <Bookmark />
                  </span>
                  <div className="flex-1 min-w-0">
                    <h3>{picks.find((r) => r[0] === name)?.[1] || name.split('/').at(-1)}</h3>
                    <small>
                      {registry} · {name}
                    </small>
                  </div>
                  <SaveListing source={registry} name={name} />
                  <Btn
                    disabled={loading}
                    onClick={() =>
                      active ? navigate('servers', active.id) : resolveItem(registry, name)
                    }
                  >
                    {active ? t('查看服务', 'View server') : t('查看详情', 'View details')}
                    <ChevronRight />
                  </Btn>
                </div>
              )
            })
          ) : (
            <Empty
              title={t('还没收藏想安装的服务', 'Your wishlist is empty')}
              info={t(
                '在目录中点击书签图标，换电脑后也能随方案带走。',
                'Bookmark a listing to take it with your profile to another computer.',
              )}
            >
              <Btn onClick={() => setTab('browse')}>{t('浏览目录', 'Explore registry')}</Btn>
            </Empty>
          )}
        </Section>
      )}
      {tab === 'browse' && !result && !loading && source === 'official' && (
        <div className="picks">
          {picks.map(([name, title, zh, en, Icon, shade]) => (
            <button
              key={name}
              className="card pick"
              onClick={() => resolveItem('official', name)}
              title={name}
            >
              <span className={'tile ' + shade}>
                <Icon />
              </span>
              <span>
                <b>{title}</b>
                <small>{t(zh, en)}</small>
              </span>
              <ArrowUpRight />
            </button>
          ))}
        </div>
      )}
      {result && tab !== 'local' && tab !== 'saved' ? (
        <>
          <div className="toolbar result-meta">
            {tab === 'browse' && source === 'official' && (
              <StorePins term={term.trim()} busy={loading} search={(q) => search(q)} />
            )}

            <button className="link" onClick={() => openLink(result.link)}>
              {result.source}
              <ExternalLink />
            </button>
            <small>
              {result.cached
                ? t(
                    '含离线副本 · 详情显示各自时间',
                    'Includes cached results · See details for timestamps',
                  )
                : t('本页获取时间', 'Page fetched') + ' · ' + stamp(result.fetched, true)}
            </small>
            <Btn disabled={loading} onClick={() => search(term, false, tab === 'popular')}>
              <RefreshCw />
              {t('刷新结果', 'Refresh results')}
            </Btn>
          </div>
          <div className="filter-row">
            {catalogGroups.map(([k, zh, en]) => (
              <button className={filter === k ? 'selected' : ''} key={k} onClick={() => setFilter(k)}>
                {t(zh, en)}
              </button>
            ))}
          </div>
          <StoreFilters
            value={filters}
            set={setFilters}
            count={filtered.length}
            total={result.items.length}
            reset={resetFilters}
          />
          <Comparison
            items={compare}
            source={result.source}
            clear={() => setCompare([])}
            remove={toggleCompare}
            detail={openDetail}
          />
          <div className="catalog">
            {filtered.map((x) => {
              const cats = category(x)
              const Icon =
                (
                  { dev: Code2, data: Database, docs: BookOpen, web: Globe, cloud: Cloud } as Record<
                    string,
                    typeof Cloud
                  >
                )[cats[0]?.[0]] || Package
              return (
                <article className="registry-item" key={x.name}>
                  <button className="card listing" onClick={() => openDetail(x)}>
                    <div className="flex gap-3 items-center">
                      <span className="tile blue">
                        <Icon />
                      </span>
                      <div className="min-w-0">
                        <h3>{friendly(x)}</h3>
                        <small>{x.name}</small>
                      </div>
                    </div>
                    <p>{x.description}</p>
                    {x.page?.cached && (
                      <small>
                        {t('离线副本', 'Offline copy')} · {stamp(x.page.fetched, true)}
                      </small>
                    )}
                    <div className="checks">
                      {[
                        ...new Set([
                          ...(x.packages || []).map((p) => p.registryType),
                          ...(x.remotes || []).map((r) => r.type),
                        ]),
                      ]
                        .slice(0, 2)
                        .map((v) => (
                          <span className="tag" key={v}>
                            {v}
                          </span>
                        ))}
                      {view.servers.some((s) => s.origin === x.name) ? (
                        <small className="positive">{t('已添加', 'In library')}</small>
                      ) : x.stars != null ? (
                        <small className="flex gap-1 items-center">
                          <Star />
                          {x.stars.toLocaleString()}
                        </small>
                      ) : (
                        <small>{x.version}</small>
                      )}
                      <ChevronRight />
                    </div>
                  </button>
                  <SaveListing source={source} name={x.name} />
                  <button
                    className="compare-add"
                    aria-pressed={compare.some((i) => i.name === x.name)}
                    aria-label={t('对比', 'Compare') + ' ' + x.name}
                    disabled={compare.length >= 3 && !compare.some((i) => i.name === x.name)}
                    onClick={() => toggleCompare(x)}
                  >
                    {compare.some((i) => i.name === x.name) ? <Check /> : <GitCompareArrows />}
                    {compare.some((i) => i.name === x.name)
                      ? t('已选对比', 'Selected')
                      : t('加入对比', 'Compare')}
                  </button>
                </article>
              )
            })}
          </div>
          {!filtered.length && (
            <Empty
              title={t('没有匹配的目录记录', 'No matching entries')}
              info={t(
                '分类根据本页描述推断。换一个关键词或加载下一页。',
                'Filters use keywords in the loaded entries. Try another search or page.',
              )}
            />
          )}
          {!!result.cursor && (
            <div className="center">
              <Btn disabled={loading} onClick={() => search(term, true)}>
                {loading ? <Spinner /> : <RefreshCw />}
                {t('加载更多', 'Load more')}
              </Btn>
            </div>
          )}
        </>
      ) : (
        !loading &&
        (tab === 'local' || tab === 'browse') && (
          <Section
            title={t('内置服务', 'Built-in servers')}
            action={
              <span className="mini muted">
                {t('离线可用 · 无需安装依赖', 'Offline · No dependencies')}
              </span>
            }
          >
            {builtins.map(([id, name, description, Icon]) => {
              const s = view.servers.find((v) => v.builtin === id)
              return (
                <div className="native-row" key={id}>
                  <span className="tile blue">
                    <Icon />
                  </span>
                  <div className="flex-1">
                    <h3>{name}</h3>
                    <p>{description}</p>
                  </div>
                  <Btn onClick={() => (s ? navigate('servers', s.id) : add(id))}>
                    {s ? (
                      <>
                        <Check />
                        {t('已添加', 'Added')}
                      </>
                    ) : (
                      <>
                        <Plus />
                        {t('添加', 'Add')}
                      </>
                    )}
                  </Btn>
                </div>
              )
            })}
          </Section>
        )
      )}
      {tab === 'browse' && !result && !loading && (
        <p className="footnote">
          {t(
            '搜索时只发送关键词和翻页标识。打开详情后会向 GitHub 或相应包源获取元数据。',
            'Search sends your keywords and page cursor. Details may request metadata from GitHub or a package registry.',
          )}
        </p>
      )}
      {tab === 'browse' && !result && !loading && !err && templates.length > 0 && (
        <Section
          title={t('远程服务模板', 'Remote templates')}
          action={<small>{t('启动时才会连接', 'Connects only when started')}</small>}
        >
          {templates.map(({ server, description, documentation }) => {
            const existing = view.servers.find((s) => s.url === server.url)
            return (
              <div className="native-row" key={server.key}>
                <span className="tile blue">
                  <BookOpen />
                </span>
                <div className="flex-1">
                  <h3>{server.name}</h3>
                  <p>{t(...description)}</p>
                </div>
                <Btn className="link" onClick={() => openLink(documentation)}>
                  <ExternalLink />
                  {t('来源', 'Source')}
                </Btn>
                <Btn onClick={() => (existing ? navigate('servers', existing.id) : edit({ server }))}>
                  {existing ? t('查看服务', 'View server') : t('配置连接', 'Set up connection')}
                </Btn>
              </div>
            )
          })}
        </Section>
      )}
      {selected && <Detail item={selected} {...detailSource} close={() => setSelected(undefined)} />}
    </>
  )
}
