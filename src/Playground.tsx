import { useEffect, useMemo, useRef, useState } from 'react'
import {
  FlaskConical,
  Check,
  Play,
  Braces,
  ChevronRight,
  Copy,
  History,
  ChevronDown,
  Code,
  FileText,
  Wrench,
  MessageSquare,
  RefreshCw,
} from 'lucide-react'
import {
  api,
  type Inspection,
  type Schema,
  type ResponseBody,
  type Event,
  pretty,
  stamp,
  brief,
  type Cap,
} from './api'
import {
  Btn,
  IconBtn,
  useApp,
  Section,
  Heading,
  Empty,
  StatusBadge,
  Tabs,
  Info,
  Spinner,
  ErrorBox,
  SearchBox,
} from './ui'
import { problem, eventName } from './i18n'
type Kind = 'tools' | 'resources' | 'prompts'
function requiredFields(schema?: Schema) {
  return Array.isArray(schema?.required) ? schema.required.filter((k) => typeof k === 'string') : []
}
function Shape({ schema, depth = 0 }: { schema?: Schema; depth?: number }) {
  if (!schema?.properties || !Object.keys(schema.properties).length) return <small>∅</small>
  return (
    <div className="shape">
      {Object.entries(schema.properties).map(([name, item]) => (
        <div key={name}>
          <div>
            <b>
              {name}
              {requiredFields(schema).includes(name) && <i>*</i>}
            </b>
            <em>{String(item?.type || 'any')}</em>
            <span>{String(item?.description || '')}</span>
          </div>
          {depth < 3 && !!item?.properties && <Shape schema={item} depth={depth + 1} />}
        </div>
      ))}
    </div>
  )
}
function example(schema: Schema | undefined, depth = 0): unknown {
  if (!schema || depth > 5) return {}
  if (schema.default != null) return schema.default
  if (schema.enum?.length) return schema.enum[0]
  if (schema.type === 'object' || schema.properties)
    return Object.fromEntries(
      requiredFields(schema).map((k) => [k, example(schema.properties?.[k], depth + 1)]),
    )
  if (schema.type === 'number' || schema.type === 'integer') return 0
  if (schema.type === 'boolean') return false
  if (schema.type === 'array') return []
  return ''
}
export function Playground() {
  const { view, t, focus, hint, setFocus, run, confirm, notify, error, navigate } = useApp()
  const s =
    view.servers.find((v) => v.id === focus) ??
    view.servers.find((v) => view.stats[v.id].state === 'running') ??
    view.servers[0]
  const id = s?.id,
    st = view.stats[id]
  const [info, setInfo] = useState<Inspection>(),
    [kind, setKind] = useState<Kind>('tools'),
    [picked, setPicked] = useState(0)
  const [input, setInput] = useState('{}'),
    [err, setErr] = useState<unknown>(),
    [result, setResult] = useState<ResponseBody>()
  const [loading, setLoading] = useState(false),
    [calling, setCalling] = useState(false),
    [query, setQuery] = useState(''),
    [history, setHistory] = useState(false),
    [raw, setRaw] = useState(false)
  const [entries, setEntries] = useState<Event[]>([])
  const generation = useRef(0)
  const initialTool = useRef(hint?.tool)
  const current: Cap | undefined = info?.[kind]?.[picked]
  const inputError = useMemo(() => {
    if (!current || kind === 'resources') return ''
    try {
      const obj = JSON.parse(input)
      if (!obj || typeof obj !== 'object' || Array.isArray(obj)) return problem('json', t)
      const schema = current.schema
      for (const k of requiredFields(schema))
        if (!Object.hasOwn(obj, k)) return t('缺少必填参数', 'Required field missing') + ' · ' + k
      for (const [k, v] of Object.entries(obj)) {
        const type = schema?.properties?.[k]?.type
        if (!type || typeof type !== 'string') continue
        const actual = Array.isArray(v) ? 'array' : v === null ? 'null' : typeof v
        if (type !== actual && !(type === 'integer' && Number.isInteger(v)))
          return k + ' · ' + t('类型应为 ', 'Expected ') + type
      }
      return ''
    } catch {
      return problem('json', t)
    }
  }, [input, current, kind, t])
  async function loadHistory() {
    const gen = generation.current
    try {
      const timeline = await api<Event[]>('events')
      if (gen !== generation.current) return
      setEntries(timeline.filter((e) => e.id === id && ['resource', 'tool', 'prompt'].includes(e.code)))
    } catch (e) {
      error(e)
    }
  }
  useEffect(() => {
    setPicked(0)
    setQuery('')
    setEntries([])
    setInfo(undefined)
    setKind('tools')
    setResult(undefined)
    setErr(undefined)
    let alive = true
    generation.current++
    if (st?.started)
      void api<Inspection>('inspect', { id })
        .then((v) => {
          if (alive) {
            setInfo(v)
            const requested = initialTool.current
            initialTool.current = undefined
            if (requested?.id === id) {
              setKind('tools')
              setPicked(v.tools.findIndex((x) => x.name === requested.name))
            } else setKind(v.tools.length ? 'tools' : v.resources.length ? 'resources' : 'prompts')
          }
        })
        .catch((e) => {
          if (alive) setErr(e)
        })
    void loadHistory()
    return () => {
      alive = false
    }
  }, [id, st?.started])
  useEffect(() => {
    setInput(pretty(example(current?.schema)))
    setResult(undefined)
    setRaw(false)
    setErr(undefined)
  }, [current, kind])
  async function test() {
    setLoading(true)
    setErr(undefined)
    try {
      if (!st.started) {
        await run('start', s)
      } else if (await run('check', s)) {
        setInfo(await api<Inspection>('inspect', { id }))
        setPicked(0)
      }
    } catch (e) {
      setErr(e)
    } finally {
      setLoading(false)
    }
  }
  async function execute() {
    if (!current || inputError || calling) return
    const gen = generation.current
    const name = current.uri || current.name
    if (
      !(await confirm({
        title: t('确认向服务发送请求？', 'Send request to this server?'),
        label: t('确认调用', 'Send request'),
        body: (
          <>
            <b>
              {s.name} · {current.name}
            </b>
            <Info warn>
              {t(
                '请求可能读写外部数据。请核对目标、权限和参数。仅记录操作名称、耗时和状态。',
                'This may read or change external data. Check the destination and arguments. Only metadata is logged.',
              )}
            </Info>
            <code>{kind === 'resources' ? name : input}</code>
          </>
        ),
      }))
    )
      return
    if (gen !== generation.current) {
      setErr(Error('drift'))
      return
    }
    setCalling(true)
    setResult(undefined)
    setErr(undefined)
    try {
      const res = await api<ResponseBody>('call', {
        call: { id, kind: kind.slice(0, -1), name, input, confirmed: true },
      })
      if (gen === generation.current) setResult(res)
    } catch (e) {
      if (gen === generation.current) setErr(e)
    } finally {
      setCalling(false)
      void loadHistory()
    }
  }
  const items: [Kind, string][] = [
    ['tools', t('工具', 'Tools')],
    ['resources', t('资源', 'Resources')],
    ['prompts', t('提示词', 'Prompts')],
  ]
  return (
    <>
      <Heading
        title={t('调试工作台', 'Playground')}
        sub={t(
          '检查真实能力，验证参数并发送请求。',
          'Inspect capabilities, validate input and send requests.',
        )}
      >
        <Btn
          onClick={() => {
            void loadHistory()
            setHistory(!history)
          }}
        >
          <History />
          {t('调用历史', 'History')}
        </Btn>
      </Heading>
      {!s ? (
        <Empty title={t('先添加一个 MCP 服务', 'Add an MCP server first')}>
          <Btn onClick={() => navigate('discover')}>{t('发现服务', 'Discover')}</Btn>
        </Empty>
      ) : (
        <>
          <div className="card workbar">
            <select
              aria-label={t('调试目标', 'Server')}
              value={id}
              disabled={calling}
              onChange={(e) => setFocus(e.target.value)}
            >
              {view.servers.map((x) => (
                <option value={x.id} key={x.id}>
                  {x.name}
                </option>
              ))}
            </select>
            <StatusBadge state={st.state} />
            {info && (
              <small>
                MCP {info.protocol} · {brief(info.ms)}
              </small>
            )}
            <div className="flex-1" />
            <Btn disabled={loading || calling} onClick={test}>
              {loading ? <Spinner /> : st.started ? <RefreshCw /> : <Play />}
              {st.started ? t('重新检测', 'Test connection') : t('启动并连接', 'Start & connect')}
            </Btn>
          </div>
          {history && (
            <Section
              title={t('本地调用历史', 'Call history')}
              action={<small>{t('不保存参数与返回内容', 'Arguments and results are not saved')}</small>}
            >
              {entries.length ? (
                entries.map((e, i) => (
                  <div className="history-line" key={i}>
                    <span>{stamp(e.time, true)}</span>
                    <b>{eventName(e.code, t)}</b>
                    <span>{e.detail}</span>
                    <span>{brief(e.ms)}</span>
                    <span className={e.level === 'ok' ? 'positive' : 'red'}>{e.level}</span>
                  </div>
                ))
              ) : (
                <p className="pad">{t('暂无调用记录', 'No recorded requests')}</p>
              )}
            </Section>
          )}
          {st.error && <Info warn>{problem(st.error, t)}</Info>}
          {!info ? (
            <section className="card">
              <ErrorBox error={err} />
              <Empty
                icon={<FlaskConical />}
                title={t('连接后查看服务能力', 'Connect to explore capabilities')}
                info={t(
                  '工作台会读取工具、资源和提示词，不会自动调用工具。',
                  'Harbor reads capability lists and waits for approval before sending a request.',
                )}
              >
                <Btn className="primary" disabled={loading} onClick={test}>
                  {loading ? <Spinner /> : <Play />}
                  {t('连接服务', 'Connect')}
                </Btn>
              </Empty>
            </section>
          ) : (
            <>
              <Tabs
                value={kind}
                choices={items.map(([k, v]) => [
                  k,
                  <>
                    {v} <em>{info[k].length}</em>
                  </>,
                ])}
                onChange={(k: Kind) => {
                  if (!calling) {
                    setKind(k)
                    setPicked(0)
                    setQuery('')
                  }
                }}
              />
              <div className="lab">
                <section className="card cap-list">
                  <SearchBox
                    value={query}
                    onChange={setQuery}
                    placeholder={t('筛选名称', 'Filter names')}
                  />
                  {info[kind].map(
                    (v, i) =>
                      v.name.toLowerCase().includes(query.toLowerCase()) && (
                        <button
                          key={v.name + i}
                          onClick={() => setPicked(i)}
                          className={picked === i ? 'selected' : ''}
                          disabled={calling}
                        >
                          {kind === 'tools' ? (
                            <Wrench />
                          ) : kind === 'resources' ? (
                            <FileText />
                          ) : (
                            <MessageSquare />
                          )}
                          <span>{v.name}</span>
                          <ChevronRight />
                        </button>
                      ),
                  )}
                  {!info[kind].length && <p>{t('未提供此类能力', 'No entries')}</p>}
                  {!!info[kind].length &&
                    !!query &&
                    !info[kind].some((v) => v.name.toLowerCase().includes(query.toLowerCase())) && (
                      <p role="status">{t('没有匹配的名称', 'No matching names')}</p>
                    )}
                </section>
                <section className="card cap-detail">
                  {current ? (
                    <>
                      <div>
                        <h2>{current.name}</h2>
                        <p>{current.description}</p>
                        {current.uri && <code>{current.uri}</code>}
                      </div>
                      {kind !== 'resources' && (
                        <>
                          <div>
                            <div className="flex justify-between items-center">
                              <h3>{t('参数结构', 'Input schema')}</h3>
                              <Btn className="link" onClick={() => setRaw(!raw)}>
                                <Code />
                                {raw ? t('字段', 'Fields') : 'JSON'}
                                <ChevronDown />
                              </Btn>
                            </div>
                            {raw ? (
                              <pre>{pretty(current.schema)}</pre>
                            ) : (
                              <Shape schema={current.schema} />
                            )}
                          </div>
                          <div>
                            <div className="flex justify-between items-center">
                              <h3>{t('请求参数', 'Arguments')} · JSON</h3>
                              <Btn
                                className="link"
                                disabled={!!inputError}
                                onClick={() => setInput(pretty(JSON.parse(input)))}
                              >
                                <Braces />
                                {t('格式化', 'Format')}
                              </Btn>
                            </div>
                            <textarea
                              className="json-editor"
                              aria-label="JSON"
                              value={input}
                              onChange={(e) => setInput(e.target.value)}
                              spellCheck="false"
                              rows={6}
                              readOnly={calling}
                            />
                            {inputError ? (
                              <small className="error-text">{inputError}</small>
                            ) : (
                              <small className="positive flex gap-1 items-center">
                                <Check />
                                {t(
                                  '格式检查通过，发送前将验证完整 Schema。',
                                  'Basic check passed. Full validation runs before sending.',
                                )}
                              </small>
                            )}
                          </div>
                        </>
                      )}
                      <div className="actions">
                        <Btn className="primary" disabled={calling || !!inputError} onClick={execute}>
                          {calling ? <Spinner /> : <Play />}
                          {kind === 'tools'
                            ? t('调用工具', 'Call tool')
                            : kind === 'resources'
                              ? t('读取资源', 'Read resource')
                              : t('获取提示词', 'Get prompt')}
                        </Btn>
                      </div>
                      <ErrorBox error={err} />
                      {result && (
                        <div className="response">
                          <div className="flex justify-between items-center">
                            <h3>
                              {t('响应结果', 'Response')} ·{' '}
                              <span className={result.failed ? 'red' : 'positive'}>
                                {result.failed ? t('失败', 'Failed') : 'OK'}
                              </span>{' '}
                              · {brief(result.ms)}
                            </h3>
                            <IconBtn
                              label={t('复制结果', 'Copy response')}
                              onClick={() =>
                                navigator.clipboard
                                  .writeText(result.body)
                                  .then(() => notify(t('已复制', 'Copied')))
                                  .catch(error)
                              }
                            >
                              <Copy />
                            </IconBtn>
                          </div>
                          <pre>{result.body}</pre>
                        </div>
                      )}
                    </>
                  ) : (
                    <Empty
                      title={
                        picked < 0
                          ? t(
                              '该工具已不可用，请重新选择',
                              'This tool is no longer available. Choose another tool.',
                            )
                          : t('未找到此类能力', 'No capabilities of this type')
                      }
                    />
                  )}
                </section>
              </div>
            </>
          )}
        </>
      )}
    </>
  )
}
