import { useState, useEffect, useRef } from 'react'
import {
  ArrowUp,
  ArrowRight,
  Check,
  ChevronDown,
  Compass,
  HardDrive,
  Cloud,
  ShieldCheck,
  Server as Rack,
  Stethoscope,
  Sparkles,
  Trash2,
  Clock3,
  Settings2,
  RotateCcw,
} from 'lucide-react'
import { api, type ResponseBody, type Server, launch, pretty } from './api'
import { type Action } from './workspace'
import { Modal, Btn, IconBtn, Spinner, ErrorBox, Info, useApp } from './ui'
import { problem } from './i18n'

type Mode = 'offline' | 'ollama' | 'openai'
type Intent =
  | Exclude<Action, 'remove'>
  | 'status'
  | 'doctor'
  | 'search'
  | 'offline'
  | 'builtin'
  | 'wishlist'
  | 'downloads'
  | 'updates'
  | 'sync'
  | 'backups'
  | 'export'
  | 'import'
  | 'logs'
  | 'playground'
  | 'time'
  | 'stats'
  | 'format'
  | 'encode'
  | 'help'
type Guidance = {
  reason?: 'negative' | 'multiple' | 'unclear' | 'unsupported'
  choices?: string[]
  intent: Intent
  target: string
  query: string
  answer: string
  ids: string[]
  clients: string[]
  tool?: string
  input?: string
}
type Turn = { question: string; summary: string; mode: Mode }
const needsServer: Intent[] = [
  'start',
  'restart',
  'stop',
  'check',
  'rollback',
  'sync',
  'playground',
  'time',
  'stats',
  'format',
  'encode',
]

function readResult(body: string) {
  try {
    const msg = JSON.parse(body).content[0].text
    if (typeof msg === 'string') return msg
  } catch {
    /* Show the protocol response if there is no text block. */
  }
  return body
}

export function Assistant({ draft, close }: { draft: string; close: () => void }) {
  const { view, t, confirm, navigate, run, update, doctor, downloads, refresh, focus } = useApp()
  const [mode, setMode] = useState<Mode>('offline')
  const [models, setModels] = useState({ ollama: '', openai: '' })
  const [query, setQuery] = useState(draft)
  const [plan, setPlan] = useState<Guidance>()
  const [pending, setPending] = useState(false)
  const [error, setError] = useState<unknown>()
  const [target, setTarget] = useState(focus)
  const [turns, setTurns] = useState<Turn[]>([])
  const [result, setResult] = useState('')
  const [settings, setSettings] = useState(false)
  const [note, setNote] = useState('')
  const input = useRef<HTMLInputElement>(null),
    secret = useRef<HTMLInputElement>(null)
  const bottom = useRef<HTMLDivElement>(null)
  const seq = useRef(0)
  useEffect(() => {
    input.current?.focus()
    return () => {
      seq.current++
    }
  }, [])
  useEffect(() => {
    bottom.current?.scrollIntoView({ block: 'nearest' })
  }, [turns, result, error, pending, settings])
  const profile = view.profiles.find((p) => p.id === view.active)!
  const labels = { offline: t('离线指令', 'Offline commands'), ollama: 'Ollama', openai: 'OpenAI' }
  const model = mode === 'offline' ? '' : models[mode].trim()
  const server = view.servers.find((s) => s.id === target)
  const summary: Record<Intent, string> = {
    status: t('当前方案中的服务', 'Servers in this profile'),
    doctor: t(
      '我可以检查依赖、连接、协议和客户端配置。',
      'I can check dependencies, connections, protocol and client settings.',
    ),
    search: t(
      '建议在官方目录中查找下列关键词，比较来源和安装条件。',
      'Try this search in the official Registry and compare installation options.',
    ),
    offline: t(
      '在当前方案的离线目录中查找最近浏览过的工具。',
      'Search recently browsed tools in this profile’s offline catalog.',
    ),
    builtin: t(
      '这些服务已随 Harbor 提供，无需安装，可直接在本机使用。',
      'These servers ship with Harbor and work locally without installing anything.',
    ),
    wishlist: t('打开当前方案保存的工具。', 'Open the tools saved in this profile.'),
    downloads: t(
      '查看安装任务、更新和待恢复的服务。',
      'Review installs, updates and pending restorations.',
    ),
    updates: t(
      '仅查询托管包的版本。安装前仍需逐项确认。',
      'Check managed package versions. Review each update before installing.',
    ),
    start: t('启动服务', 'Start server'),
    stop: t('停止由 Harbor 管理的连接', 'Stop the Harbor session'),
    restart: t('重启服务', 'Restart server'),
    check: t('测试连接与协议握手', 'Test connection and handshake'),
    rollback: t('恢复上次验证通过的配置', 'Restore a previously verified configuration'),
    sync: t(
      '核对服务及目标客户端，然后预览配置差异。',
      'Review the server and clients, then preview configuration changes.',
    ),
    backups: t('查看客户端备份并选择要撤销的更改。', 'Choose a client backup to review and undo.'),
    export: t(
      '预览迁移文件。受保护的值、日志和备份均不导出。',
      'Preview the migration file. Protected values, logs and backups are excluded.',
    ),
    import: t(
      '选择迁移文件，在新方案中预览并核对依赖。',
      'Select a migration file to review before importing into a new profile.',
    ),
    logs: t('打开本机活动日志。', 'Open the local activity log.'),
    playground: t(
      '选择服务来查看实时工具和参数。',
      'Choose a server to inspect its live tools and parameters.',
    ),
    time: t('用内置工具查询时间', 'Look up time with a built-in tool'),
    stats: t('用内置工具统计文本', 'Count text with a built-in tool'),
    format: t('用内置工具格式化 JSON', 'Format JSON with a built-in tool'),
    encode: t('用内置工具编码文本', 'Encode text with a built-in tool'),
    help: t(
      '试着说“启动 Harbor Toolbox”、“打开日志”或“统计字数：你好”。一次说一件事。',
      'Try “Start Harbor Toolbox”, “Show logs” or “Count words: hello”. Ask for one task at a time.',
    ),
  }
  const reasons = {
    negative: t(
      '你说不要执行操作，我会保持当前状态。',
      'You asked me to avoid an action. Nothing has changed.',
    ),
    multiple: t(
      '这句话包含多个步骤或条件。请先说第一步，例如“启动 Harbor Toolbox”。',
      'This request includes multiple steps or a condition. Ask for the first step on its own.',
    ),
    unclear: t(
      '没有从你的原话中确认这项操作。请直接说明动作和服务名称。',
      'I couldn’t confirm this action from your message. Specify an action and a server name.',
    ),
    unsupported: t(
      '助手不会删除服务或执行系统命令。如需卸载，请到“我的服务”逐项核对。',
      'The assistant cannot delete servers or run shell commands. Review removals in My Servers.',
    ),
  }
  const examples = [
    [Compass, t('帮我找能读取 PDF 的工具', 'Find a tool to read PDFs')],
    [Stethoscope, t('为什么我的服务启动不了？', 'Why won’t my server start?')],
    [Clock3, t('现在上海几点？', 'What time is it in Shanghai?')],
    [Rack, t('哪些服务正在运行？', 'Which servers are running?')],
  ] as const
  const status = (s: Server) => {
    const st = view.stats[s.id]
    if (s.review) return problem('review', t)
    if (st.missing?.length) return t('缺少必填项', 'Missing values') + ' · ' + st.missing.join(', ')
    if (st.error) return problem(st.error, t)
    return {
      running: t('运行中', 'Running') + ' · ' + st.count + t(' 个工具', ' tools'),
      stopped: t('已停止', 'Stopped'),
      error: t('异常', 'Error'),
      busy: t('处理中', 'Working'),
    }[st.state]
  }
  function reset() {
    seq.current++
    setPending(false)
    setPlan(undefined)
    setTurns([])
    setQuery('')
    setError(undefined)
    setNote('')
    setResult('')
    setTarget('')
    input.current?.focus()
  }
  async function key(save: boolean) {
    if (pending) return
    const v = save ? secret.current?.value.trim() : ''
    if (save && !v) {
      setError(Error('assistantKey'))
      return
    }
    if (
      !save &&
      !(await confirm({
        title: t('移除此方案的 API 密钥？', 'Remove this profile’s API key?'),
        body: profile.name,
        danger: true,
      }))
    )
      return
    if (secret.current) secret.current.value = ''
    setPending(true)
    setNote('')
    setError(undefined)
    try {
      await api('assistantKey', { id: view.active, input: v, confirmed: true })
      await refresh()
      setNote(
        save
          ? t('密钥已加密保存。', 'Key saved in the encrypted vault.')
          : t('已移除密钥。', 'Key removed.'),
      )
    } catch (e) {
      setError(e)
    } finally {
      setPending(false)
    }
  }
  async function ask(value: string) {
    const text = value.trim()
    if (pending || !text) return
    if (mode !== 'offline') {
      if (!model || (mode === 'openai' && !view.assistantKeySet)) {
        setSettings(true)
        setError(Error(!model ? 'assistantModel' : 'assistantKey'))
        return
      }
      if (
        !(await confirm({
          title: t('向模型发送这一句？', 'Send this message to the model?'),
          label: t('发送一次', 'Send once'),
          body: (
            <>
              <b>
                {model} · {mode === 'openai' ? 'api.openai.com' : '127.0.0.1:11434'}
              </b>
              <Info warn>
                {mode === 'openai'
                  ? t(
                      '将发送以下文字，可能产生 API 费用。请先移除敏感信息。',
                      'This sends the text below and may incur API charges. Remove any sensitive information.',
                    )
                  : t(
                      '将发送给本机 Ollama。请核对本地模型与服务的联网设置。',
                      'This goes to the local Ollama server. Check its model and network settings.',
                    )}
              </Info>
              <code>{text}</code>
              <p>
                {t(
                  '不会附加历史记录、工具输出或本地配置。',
                  'No history, tool results or local settings are attached.',
                )}
              </p>
            </>
          ),
        }))
      )
        return
    }
    const ticket = ++seq.current
    setError(undefined)
    setPending(true)
    setNote('')
    setSettings(false)
    setPlan(undefined)
    setResult('')
    try {
      const p = await api<Guidance>('assistant', {
        id: view.active,
        target,
        source: mode,
        model,
        input: text,
        confirmed: mode !== 'offline',
      })
      if (seq.current !== ticket) return
      setTarget(p.ids.length === 1 || p.tool ? p.ids[0] || '' : '')
      setTurns((rows) => [
        ...rows.slice(-5),
        {
          question: text,
          summary: p.reason
            ? reasons[p.reason]
            : p.intent === 'help' && p.answer
              ? p.answer
              : summary[p.intent],
          mode,
        },
      ])
      setPlan(p)
      setQuery('')
    } catch (e) {
      if (seq.current === ticket) setError(e)
    } finally {
      if (seq.current === ticket) {
        setPending(false)
        requestAnimationFrame(() => input.current?.focus())
      }
    }
  }
  async function apply(p: Guidance) {
    if (pending) return
    setError(undefined)
    const intent = p.intent
    if (needsServer.includes(intent) && !server) return
    if (p.tool && p.input && server?.builtin && p.ids.includes(server.id)) {
      if (
        !(await confirm({
          title: t('确认调用内置工具？', 'Run the built-in tool?'),
          label: t('确认调用', 'Run tool'),
          body: (
            <>
              <p>
                {server.name} · {p.tool}
              </p>
              <code>{p.input}</code>
              <Info>
                {t(
                  '若服务已停止，会启动该内置服务并保留连接。结果只显示在此处。',
                  'If stopped, the built-in server starts and stays connected. Results stay here.',
                )}
              </Info>
            </>
          ),
        }))
      )
        return
      setPending(true)
      try {
        if (view.stats[server.id].state !== 'running')
          await api('start', { id: server.id, confirmed: true })
        const answer = await api<ResponseBody>('call', {
          call: { id: server.id, kind: 'tool', name: p.tool, input: p.input, confirmed: true },
        })
        const text = readResult(answer.body)
        if (p.tool === 'text_stats' && !answer.failed) {
          const data = JSON.parse(text)
          setResult(
            t('字符数', 'Characters') +
              ' ' +
              data.characters +
              ' · ' +
              t('字节数', 'Bytes') +
              ' ' +
              data.bytes +
              ' · ' +
              t('行数', 'Lines') +
              ' ' +
              data.lines +
              ' · ' +
              t('空格分词', 'Words') +
              ' ' +
              data.words,
          )
        } else setResult((answer.failed ? t('调用失败 · ', 'Tool failed · ') : '') + text)
        setPlan(undefined)
      } catch (e) {
        setError(e)
      } finally {
        setPending(false)
        await refresh()
      }
      return
    }
    if (
      intent === 'start' ||
      intent === 'stop' ||
      intent === 'restart' ||
      intent === 'check' ||
      intent === 'rollback'
    ) {
      if (!server) return
      setPending(true)
      try {
        if (await run(intent, server)) {
          setResult('✓ ' + summary[intent] + ' · ' + server.name)
          setPlan(undefined)
        } else {
          close()
        }
      } finally {
        setPending(false)
      }
      return
    }
    close()
    switch (intent) {
      case 'doctor':
        void doctor(p.ids)
        break
      case 'updates':
        void update()
        break
      case 'downloads':
        downloads()
        break
      case 'offline':
      case 'builtin':
        navigate('discover', '', { tab: intent === 'offline' ? 'offline' : 'local' })
        break
      case 'wishlist':
        navigate('discover', '', { tab: 'saved' })
        break
      case 'search':
        navigate('discover', '', { query: p.query })
        break
      case 'backups':
        navigate('clients', '', { task: 'backups' })
        break
      case 'sync':
        navigate('clients', target, { clients: p.clients })
        break
      case 'export':
      case 'import':
        navigate('settings', '', { task: intent })
        break
      case 'playground':
        navigate('playground', target)
        break
      case 'logs':
        navigate('logs', target)
        break
      case 'status':
        navigate('servers', target)
        break
    }
  }
  const options = plan?.ids.length ? view.servers.filter((s) => plan.ids.includes(s.id)) : view.servers
  const action = plan?.intent
  const cta =
    action === 'search'
      ? t('在官方目录搜索', 'Search Registry')
      : action === 'doctor'
        ? t('运行诊断', 'Run checks')
        : action === 'updates'
          ? t('检查更新', 'Check updates')
          : action === 'export'
            ? t('预览导出', 'Preview export')
            : plan?.tool
              ? t('核对调用', 'Review call')
              : action && ['start', 'stop', 'restart', 'check', 'rollback'].includes(action)
                ? summary[action]
                : t('打开', 'Open')
  return (
    <Modal
      title={t('Harbor AI 助手', 'Harbor AI assistant')}
      close={close}
      size="assistant"
      footer={
        <div className="ask-composer">
          <form
            onSubmit={(e) => {
              e.preventDefault()
              void ask(query)
            }}
          >
            <input
              ref={input}
              maxLength={1600}
              value={query}
              autoComplete="off"
              spellCheck={false}
              disabled={pending}
              onChange={(e) => setQuery(e.target.value)}
              aria-label={t('输入问题', 'Message')}
              placeholder={t('你想用工具做什么？', 'What would you like to do?')}
              onKeyDown={(e) => {
                if (e.key === 'Enter' && e.nativeEvent.isComposing) e.preventDefault()
              }}
            />
            <IconBtn
              type="submit"
              label={t('发送', 'Send')}
              className="primary"
              disabled={pending || !query.trim()}
            >
              {pending ? <Spinner /> : <ArrowUp />}
            </IconBtn>
          </form>
          <div className="ask-tools">
            <span>
              {mode === 'openai' ? <Cloud /> : <HardDrive />}
              <select
                aria-label={t('助手模式', 'Assistant mode')}
                value={mode}
                disabled={pending}
                onChange={(e) => {
                  const m = e.target.value as Mode
                  setMode(m)
                  setSettings(m !== 'offline')
                  setNote('')
                  setError(undefined)
                  setPlan(undefined)
                  setResult('')
                }}
              >
                {Object.entries(labels).map(([k, v]) => (
                  <option value={k} key={k}>
                    {v}
                  </option>
                ))}
              </select>
            </span>
            {mode !== 'offline' && (
              <IconBtn
                label={t('模型设置', 'Model settings')}
                onClick={() => setSettings(!settings)}
                aria-expanded={settings}
              >
                <Settings2 />
              </IconBtn>
            )}
            <small>
              {mode === 'offline'
                ? t('本机解析 · 关闭即清空', 'On device · Cleared on close')
                : mode === 'ollama'
                  ? t('仅连接本机端口', 'Loopback only')
                  : t('逐次确认 · 可能收费', 'Approval per message · May cost money')}
            </small>
            <IconBtn label={t('清空对话', 'Clear conversation')} disabled={pending} onClick={reset}>
              <RotateCcw />
            </IconBtn>
          </div>
        </div>
      }
    >
      {settings && mode !== 'offline' && (
        <div className="ask-config">
          <strong>{mode === 'ollama' ? 'Ollama · 127.0.0.1:11434' : 'OpenAI · api.openai.com'}</strong>
          <label>
            {t('模型名称', 'Model name')}
            <input
              value={models[mode]}
              maxLength={130}
              autoComplete="off"
              onChange={(e) => setModels({ ...models, [mode]: e.target.value })}
              placeholder={
                mode === 'ollama'
                  ? t('本机已有的模型名称', 'Installed model name')
                  : t('支持结构化输出的模型 ID', 'A model ID with structured outputs')
              }
            />
          </label>
          {mode === 'openai' ? (
            <>
              <label>
                {t('当前方案的 API 密钥', 'API key for this profile')}
                <input
                  type="password"
                  ref={secret}
                  autoComplete="new-password"
                  maxLength={300}
                  placeholder={
                    view.assistantKeySet
                      ? t('已保存 · 输入新值替换', 'Saved · Enter a new value to replace')
                      : t('只在此处输入密钥', 'Enter a key only here')
                  }
                />
              </label>
              <div className="flex gap-2 items-center">
                <Btn disabled={pending} onClick={() => key(true)}>
                  <ShieldCheck />
                  {t('加密保存', 'Save encrypted key')}
                </Btn>
                {view.assistantKeySet && (
                  <Btn className="danger" disabled={pending} onClick={() => key(false)}>
                    <Trash2 />
                    {t('移除', 'Remove')}
                  </Btn>
                )}
              </div>
              <small>
                {t(
                  '仅向 OpenAI 发送所确认的这一句。使用自己的 API 账户，费用以服务商为准。',
                  'Only the approved message goes to OpenAI. Your API account may be charged.',
                )}
              </small>
            </>
          ) : (
            <small>
              {t(
                '需要已运行的 Ollama 和本地模型。不会下载模型。若需完全离线，请在 Ollama 中关闭云端功能。',
                'Requires a running Ollama server and a local model. No model downloads. Disable cloud access in Ollama for offline use.',
              )}
            </small>
          )}
          {note && (
            <div role="status">
              <Check />
              {note}
            </div>
          )}
          <Btn onClick={() => setSettings(false)}>
            {t('收起设置', 'Hide settings')}
            <ChevronDown />
          </Btn>
        </div>
      )}
      {!turns.length && !settings && !pending && (
        <div className="ask-start">
          <div className="ask-emblem">
            <Sparkles />
          </div>
          <h3>{t('从一句话开始', 'How can I help?')}</h3>
          <p>
            {mode === 'offline'
              ? t(
                  '用中英文指令查状态、找工具或处理文本。也可切换至模型模式。',
                  'Use English or Chinese commands, or select a model below.',
                )
              : t(
                  '只发送当前问题。请勿输入密钥或私人资料。',
                  'Only your current message is sent. Keep secrets and private data out.',
                )}
          </p>
          <div className="ask-starters">
            {examples.map(([Icon, text]) => (
              <button
                key={text}
                onClick={() => {
                  setQuery(text)
                  input.current?.focus()
                }}
              >
                <Icon />
                {text}
              </button>
            ))}
          </div>
        </div>
      )}
      {turns.map(({ question, summary, mode: source }, i) => (
        <div className="ask-turn" key={i}>
          <p className="ask-question">{question}</p>
          <small>
            <Sparkles />
            {labels[source]} · {profile.name}
          </small>
          <p>{summary}</p>
        </div>
      ))}
      {plan && action !== 'help' && (
        <div className="ask-plan">
          {!!plan.tool && (
            <div>
              <b>{plan.tool}</b>
              <pre>{pretty(JSON.parse(plan.input!))}</pre>
            </div>
          )}
          {action === 'search' &&
            (plan.choices && plan.choices.length > 1 ? (
              <div className="ask-choices">
                {plan.choices.map((q) => (
                  <Btn
                    key={q}
                    aria-pressed={q === plan.query}
                    onClick={() => setPlan({ ...plan, query: q })}
                  >
                    {q}
                  </Btn>
                ))}
              </div>
            ) : (
              <Info>{plan.query || t('浏览全部', 'Browse all')} · MCP Registry</Info>
            ))}
          {action === 'sync' && plan.clients.length > 0 && <Info>{plan.clients.join(' · ')}</Info>}
          {(action === 'status' || action === 'doctor') && (
            <div className="ask-states">
              <small>
                {t('运行中', 'Running')}{' '}
                {options.filter((s) => view.stats[s.id].state === 'running').length} / {options.length} ·{' '}
                {t('异常', 'Errors')} {options.filter((s) => view.stats[s.id].state === 'error').length}
              </small>
              {options.slice(0, 10).map((s) => (
                <div key={s.id}>
                  <b>{s.name}</b>
                  <span>{status(s)}</span>
                </div>
              ))}
              {!options.length && <small>{t('此方案暂无服务', 'No servers in this profile')}</small>}
              {options.length > 10 && <small>+{options.length - 10}</small>}
            </div>
          )}
          {needsServer.includes(plan.intent) && (
            <>
              {!target && options.length > 0 && (
                <small>
                  {plan.ids.length > 1
                    ? t(
                        '匹配到多个服务，请手动选择一个。',
                        'Multiple servers matched. Choose one to continue.',
                      )
                    : t(
                        '没有找到明确的目标，请选择服务。',
                        'No exact target found. Choose a server to continue.',
                      )}
                </small>
              )}
              {options.length ? (
                <select
                  value={target}
                  onChange={(e) => setTarget(e.target.value)}
                  aria-label={t('目标服务', 'Target server')}
                >
                  <option disabled value="">
                    {t('选择目标服务', 'Choose a target server')}
                  </option>
                  {options.map((s) => (
                    <option key={s.id} value={s.id}>
                      {s.name} · {s.key}
                    </option>
                  ))}
                </select>
              ) : (
                <small>{t('请先在发现中添加服务。', 'Add a server in Discover first.')}</small>
              )}
              {server && !plan.tool && <small>{launch(server)}</small>}
              {action === 'rollback' && server && !view.stats[server.id].previous && (
                <small>{t('此服务没有可回滚的版本。', 'No previous verified configuration.')}</small>
              )}
            </>
          )}
          <Btn
            className="primary"
            disabled={
              pending ||
              (needsServer.includes(plan.intent) && (!server || !options.includes(server))) ||
              (action === 'rollback' && !!server && !view.stats[server.id].previous)
            }
            onClick={() => apply(plan)}
          >
            {cta}
            <ArrowRight />
          </Btn>
        </div>
      )}
      {result && (
        <pre role="status" className="ask-result">
          {result}
        </pre>
      )}
      {pending && (
        <div role="status" className="ask-wait">
          <Spinner />
          {t('正在处理…', 'Working…')}
        </div>
      )}
      <ErrorBox error={error} />
      <div ref={bottom} />
    </Modal>
  )
}
