import { useEffect, useRef, useState, type ReactNode } from 'react'
import {
  ArrowUpRight,
  Bookmark,
  Boxes,
  CornerDownLeft,
  Download,
  HardDrive,
  Plus,
  Search,
  Sparkles,
  Stethoscope,
  Wrench,
  type LucideIcon,
} from 'lucide-react'
import { api, type Page } from './api'
import { Modal, ServerName, useApp } from './ui'

type Option = { key: string; title: ReactNode; detail?: ReactNode; open: () => void }
type Section = readonly [Page, LucideIcon, string, string]

export function QuickFind({ sections, close }: { sections: readonly Section[]; close: () => void }) {
  const { view, t, navigate, edit, ask, downloads } = useApp()
  const [query, setQuery] = useState('')
  const [index, setIndex] = useState(0)
  const [tools, setTools] = useState<{ id: string; name: string }[]>([])
  const [unavailable, setUnavailable] = useState(false)
  useEffect(() => {
    let live = true
    if (Object.values(view.stats).some((st) => st.state === 'running'))
      void api<{ id: string; name: string }[]>('toolIndex', { id: view.active })
        .then((data) => {
          if (live) setTools(data)
        })
        .catch(() => {
          if (live) setUnavailable(true)
        })
    return () => {
      live = false
    }
  }, [view.active])
  const input = useRef<HTMLInputElement>(null)
  const list = useRef<HTMLDivElement>(null)
  const normalize = (s: string) => s.normalize('NFKC').toLowerCase().trim()
  const terms = normalize(query).split(/\s+/).filter(Boolean)
  const matches = (...fields: string[]) => {
    const text = normalize(fields.join(' '))
    return terms.every((word) => text.includes(word))
  }
  const status = {
    running: ['运行中', 'Running'],
    stopped: ['已停止', 'Stopped'],
    busy: ['处理中', 'Working'],
    error: ['异常', 'Error'],
  } as const
  const options: Option[] = []
  const found = view.servers.filter((x) =>
    matches(
      x.name,
      x.group,
      x.key,
      ...x.tags,
      ...status[view.stats[x.id].state],
      x.favorite ? '收藏 favorite' : '',
      x.transport,
      x.builtin ? '内置 built-in' : '',
    ),
  )
  found.sort(
    (a, b) =>
      Number(normalize(b.name) === normalize(query)) - Number(normalize(a.name) === normalize(query)) ||
      Number(b.favorite) - Number(a.favorite),
  )
  for (const x of found.slice(0, 7)) {
    const state = view.stats[x.id].state
    const [zh, en] = status[state]
    options.push({
      key: 'server-' + x.id,
      title: <ServerName server={x} />,
      detail: (
        <small className={state === 'running' ? 'positive' : state === 'error' ? 'red' : ''}>
          {t(zh, en)}
        </small>
      ),
      open: () => navigate('servers', x.id),
    })
  }
  if (terms.length) {
    const running = new Map(
      view.servers.filter((s) => view.stats[s.id].state === 'running').map((s) => [s.id, s]),
    )
    const hits = tools.filter(
      (x) =>
        running.has(x.id) &&
        matches(x.name, x.name.replace(/[_-]+/g, ' '), running.get(x.id)!.name, '工具 tool'),
    )
    hits.sort(
      (a, b) =>
        Number(normalize(b.name) === normalize(query)) - Number(normalize(a.name) === normalize(query)),
    )
    for (const [i, tool] of hits.slice(0, 7).entries()) {
      const server = running.get(tool.id)!
      options.push({
        key: 'tool-' + tool.id + '-' + i,
        title: (
          <>
            <Wrench />
            <div className="min-w-0">
              <b>{tool.name}</b>
              <small className="block truncate">{server.name}</small>
            </div>
          </>
        ),
        detail: <small>{t('查看参数', 'Inspect')}</small>,
        open: () => navigate('playground', tool.id, { tool }),
      })
    }
  }
  for (const [key, Icon, zh, en] of sections) {
    if (
      matches(
        zh,
        en,
        key === 'diagnostics' ? 'MCP Doctor 健康检查' : key === 'discover' ? 'Registry store 商店' : '',
      )
    )
      options.push({
        key,
        title: (
          <>
            <Icon />
            {t(zh, en)}
          </>
        ),
        detail: <small>{t('页面', 'Page')}</small>,
        open: () => navigate(key),
      })
  }
  const action = (
    key: string,
    Icon: LucideIcon,
    zh: string,
    en: string,
    alias: string,
    open: () => void,
  ) => {
    if (matches(zh, en, alias))
      options.push({
        key,
        title: (
          <>
            <Icon />
            {t(zh, en)}
          </>
        ),
        open,
      })
  }
  action('add', Plus, '添加服务', 'Add server', '新建 new', () => edit())
  action('offline', HardDrive, '离线目录', 'Offline catalog', '缓存 cached history', () =>
    navigate('discover', '', { tab: 'offline' }),
  )
  action('saved', Bookmark, '心愿单', 'Wishlist', '书签 saved bookmarks', () =>
    navigate('discover', '', { tab: 'saved' }),
  )
  action('builtin', Boxes, '内置服务', 'Built-in servers', '自带 offline local toolbox', () =>
    navigate('discover', '', { tab: 'local' }),
  )
  action(
    'downloads',
    Download,
    '下载与更新',
    'Downloads and updates',
    '安装进度 transfer 版本',
    downloads,
  )
  action('backups', Stethoscope, '客户端备份', 'Client backups', '恢复 还原 restore undo', () =>
    navigate('clients', '', { task: 'backups' }),
  )
  const noMatch = !options.length && !matches('AI 助手 Ask Harbor assistant')
  if (terms.length === 0 || matches('AI 助手 Ask Harbor assistant') || noMatch) {
    options.push({
      key: 'assistant',
      title: (
        <>
          <Sparkles />
          {noMatch ? t('带着这句话打开助手', 'Open in assistant') : t('AI 助手', 'Ask Harbor')}
        </>
      ),
      open: () => ask(noMatch ? query.trim() : ''),
    })
  }
  const current = Math.min(options.length - 1, index)
  useEffect(() => {
    input.current?.focus()
  }, [])
  useEffect(() => {
    list.current?.children[current]?.scrollIntoView({ block: 'nearest' })
  }, [current, query])
  function select(option: Option) {
    close()
    option.open()
  }
  return (
    <Modal
      title={t('快速查找', 'Quick search')}
      close={close}
      size="finder"
      footer={
        <div className="finder-hints">
          <kbd>↑ ↓</kbd>
          {t('选择', 'Select')}
          <kbd>Enter</kbd>
          {t('打开', 'Open')}
          <kbd>Esc</kbd>
          {t('关闭', 'Close')}
        </div>
      }
    >
      <div className="finder-input">
        <Search />
        <input
          ref={input}
          role="combobox"
          aria-expanded="true"
          aria-controls="quick-options"
          aria-autocomplete="list"
          aria-label={t('快速查找', 'Quick search')}
          aria-activedescendant={'quick-' + current}
          autoComplete="off"
          maxLength={180}
          value={query}
          placeholder={t(
            '搜索服务、工具、分组、标签、状态或页面…',
            'Search servers, tools, groups, tags, status or pages…',
          )}
          onChange={(e) => {
            setQuery(e.target.value)
            setIndex(0)
          }}
          onKeyDown={(e) => {
            if (e.nativeEvent.isComposing) return
            if (e.key === 'Enter') {
              e.preventDefault()
              select(options[current])
            }
            if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
              e.preventDefault()
              setIndex((current + (e.key === 'ArrowDown' ? 1 : -1) + options.length) % options.length)
            }
          }}
        />
      </div>
      <div className="finder-summary" role="status">
        {noMatch
          ? t(
              '本机没有匹配项。可在助手中编辑后再发送。',
              'No local match. Review your text in the assistant before sending.',
            )
          : t('本机结果', 'Local results') + ' · ' + options.length}
      </div>
      {unavailable && <small>{t('工具索引暂时不可用', 'Tool index currently unavailable')}</small>}
      <div
        className="palette"
        role="listbox"
        id="quick-options"
        aria-label={t('查找结果', 'Results')}
        ref={list}
      >
        {options.map((o, i) => (
          <button
            key={o.key}
            id={'quick-' + i}
            type="button"
            role="option"
            aria-selected={i === current}
            tabIndex={-1}
            onClick={() => select(o)}
          >
            {o.title}
            <span>
              {o.detail}
              {i === current ? <CornerDownLeft /> : <ArrowUpRight />}
            </span>
          </button>
        ))}
      </div>
    </Modal>
  )
}
