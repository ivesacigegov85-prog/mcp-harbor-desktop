import { useState } from 'react'
import {
  Plus,
  X,
  LockKeyhole,
  Check,
  ShieldCheck,
  ChevronLeft,
  Terminal,
  Globe,
  PackagePlus,
} from 'lucide-react'
import {
  api,
  type InstallPlan,
  type Package,
  type Variable,
  type Server,
  type Transport,
  uid,
  launch,
  words,
} from './api'
import { Modal, Btn, IconBtn, Info, Field, ErrorBox, Spinner, Tabs, CheckBox, useApp } from './ui'
import type { Editor } from './workspace'
import { problem } from './i18n'
type Mode = 'local' | 'remote' | 'package'
export function ServerEditor({ data, close }: { data: Editor; close: () => void }) {
  const { t, refresh, notify, navigate, install } = useApp()
  const [s, setS] = useState<Server>(data.server)
  const [meta, setMeta] = useState<Package>(
    data.server.package ?? { kind: 'npm', name: '', version: '' },
  )
  const [mode, setMode] = useState<Mode>(
    data.server.package ? 'package' : data.server.transport === 'stdio' ? 'local' : 'remote',
  )
  const [tags, setTags] = useState((s.tags ?? []).join(', ')),
    [args, setArgs] = useState((s.args ?? []).join('\n'))
  const [keyEdited, setKeyEdited] = useState(!!s.key)
  const [fallbackKey] = useState(
    () => 'server-' + crypto.getRandomValues(new Uint32Array(1))[0].toString(16),
  )
  const [pending, setPending] = useState(false),
    [err, setErr] = useState<unknown>(),
    [plan, setPlan] = useState<InstallPlan>()
  const [review, setReview] = useState(false)
  const existing = !!s.id
  const remote = mode === 'remote'
  const installing = mode === 'package' && (!existing || data.install || !s.package?.slot)
  const title = installing
    ? t('安装服务', 'Install server')
    : existing
      ? t('编辑服务', 'Edit server')
      : t('添加服务', 'Add server')
  const change = (v: Partial<Server>) => {
    setS({ ...s, ...v })
    setErr(undefined)
  }
  function updateVar(index: number, n: Partial<Variable>) {
    change({ vars: s.vars.map((v, i) => (i === index ? { ...v, ...n } : v)) })
  }
  const draft: Server = {
    ...s,
    command: mode === 'local' ? s.command.trim() : '',
    url: remote ? s.url.trim() : '',
    args: remote || s.builtin || !args ? [] : args.split('\n').filter(Boolean),
    tags: [
      ...new Set(
        tags
          .split(/[,，]/)
          .map((x) => x.trim())
          .filter(Boolean),
      ),
    ],
    package: mode === 'package' ? meta : undefined,
    vars: (s.vars ?? []).filter((x) => x.name || x.value),
  }
  async function submit() {
    if (pending) return
    setPending(true)
    setErr(undefined)
    try {
      if (!review && !plan) {
        if (!s.name.trim() || !/^[a-zA-Z0-9][a-zA-Z0-9_-]{0,63}$/.test(s.key)) throw Error('invalid')
        if (data.requiredArgs && draft.args.length < data.requiredArgs) throw Error('arguments')
        if (installing) {
          setPlan(await api<InstallPlan>('prepare', { server: draft }))
          return
        }
        if (!s.builtin) {
          setReview(true)
          return
        }
      }
      if (plan) {
        if (!plan.token || !plan.server.package) throw Error('invalid')
        close()
        void install(plan)
        return
      }
      await api('save', { server: draft, confirmed: true })
      await refresh()
      close()
      if (!existing) navigate('servers')
      notify(t('配置已保存。', 'Configuration saved.'))
    } catch (e) {
      setErr(e)
    } finally {
      setPending(false)
    }
  }
  const reset = () => {
    setReview(false)
    setPlan(undefined)
    setErr(undefined)
  }
  const back = () => {
    if (!pending) {
      if (review || plan) reset()
      else close()
    }
  }
  return (
    <Modal
      title={review || plan ? t('确认配置与影响范围', 'Review changes and scope') : title}
      close={() => {
        if (!pending) close()
      }}
      subtitle={s.origin || data.source}
      size="editor"
      footer={
        <>
          <Btn disabled={pending} onClick={back}>
            {review || plan ? (
              <>
                <ChevronLeft />
                {t('返回', 'Back')}
              </>
            ) : (
              t('取消', 'Cancel')
            )}
          </Btn>
          <Btn className="primary" onClick={submit} disabled={pending || (!!plan && !plan.token)}>
            {pending ? <Spinner /> : review || plan ? <ShieldCheck /> : null}
            {pending
              ? t('处理中…', 'Working…')
              : plan
                ? t('确认安装', 'Confirm install')
                : review || s.builtin
                  ? t('确认保存', 'Save')
                  : installing
                    ? t('检查安装条件', 'Check requirements')
                    : t('预览配置', 'Review')}
          </Btn>
        </>
      }
    >
      {plan || review ? (
        <>
          <Info warn>
            {plan
              ? t(
                  '将从下列来源下载第三方程序并以当前用户权限安装，可能写入软件包缓存。请确认你信任该发布者。',
                  'Third-party code will be downloaded and installed with your permissions. Package caches may be written. Verify the publisher.',
                )
              : remote
                ? t(
                    '仅保存到当前方案。连接时，请求头将发送到此地址。',
                    'Saves to this profile. Headers are sent to this endpoint when you connect.',
                  )
                : t(
                    '仅保存到当前方案。启动时此命令将以当前用户权限执行，可能下载第三方代码。',
                    'Saves to this profile. On start this command runs as your user and may download third-party code.',
                  )}
          </Info>
          <div>
            <b>{s.name}</b>
            <small> · {s.key}</small>
            <code>{launch(draft)}</code>
          </div>
          {plan && (
            <>
              <dl className="facts">
                <div>
                  <dt>{t('安装来源', 'Package source')}</dt>
                  <dd>{plan.meta.source}</dd>
                </div>
                <div>
                  <dt>{t('影响范围', 'Destination')}</dt>
                  <dd>{plan.folder}</dd>
                </div>
                <div>
                  <dt>{t('运行时要求', 'Required runtime')}</dt>
                  <dd>
                    {plan.meta.engine || t('未声明', 'Not specified')}
                    {plan.meta.npmEngine && ' · npm ' + plan.meta.npmEngine}
                  </dd>
                </div>
                <div>
                  <dt>{t('操作系统', 'Platform')}</dt>
                  <dd>
                    {plan.meta.platforms?.join(', ') || t('未声明限制', 'No declared restriction')}
                  </dd>
                </div>
                {!!plan.meta.architectures?.length && (
                  <div>
                    <dt>{t('处理器架构', 'CPU architecture')}</dt>
                    <dd>{plan.meta.architectures.join(', ')}</dd>
                  </div>
                )}
              </dl>
              <div className="checks">
                {plan.runtimes.map((r) => (
                  <span key={r.name} className={'tag ' + (r.available ? 'green' : 'red')}>
                    {r.available ? <Check /> : <X />}
                    {r.name} {r.version} {r.arch}
                  </span>
                ))}
              </div>
              {plan.issues.map((v, i) => (
                <Info warn key={i}>
                  {problem(v, t)}
                </Info>
              ))}
              <div>
                <h3>{t('即将执行的命令', 'Commands to run')}</h3>
                {plan.commands.map((c, i) => (
                  <code key={i}>{words([c.file, ...c.args])}</code>
                ))}
              </div>
            </>
          )}
          {!!draft.vars.length && (
            <Info>
              <b>{t('受保护的字段', 'Protected fields')}</b> · {draft.vars.map((x) => x.name).join(', ')}
            </Info>
          )}
          {existing && (
            <small>
              {t('修改启动配置会停止当前实例。', 'Changing launch settings stops the running instance.')}
            </small>
          )}
        </>
      ) : (
        <>
          {!existing && !s.origin && (
            <Tabs
              value={mode}
              onChange={(m: Mode) => {
                setMode(m)
                setArgs('')
                change({ transport: m === 'remote' ? 'http' : 'stdio', vars: [], command: '', url: '' })
              }}
              choices={[
                [
                  'local',
                  <>
                    <Terminal />
                    {t('本地服务', 'Local')}
                  </>,
                ],
                [
                  'remote',
                  <>
                    <Globe />
                    {t('远程服务', 'Remote')}
                  </>,
                ],
                [
                  'package',
                  <>
                    <PackagePlus />
                    {t('安装软件包', 'Package')}
                  </>,
                ],
              ]}
            />
          )}
          <div className="two">
            <Field label={t('服务名称', 'Server name')}>
              <input
                autoFocus
                placeholder={t('例如，文档搜索', 'e.g. Docs Search')}
                value={s.name}
                onChange={(e) =>
                  change({
                    name: e.target.value,
                    ...(!keyEdited
                      ? { key: uid(e.target.value) || (e.target.value.trim() ? fallbackKey : '') }
                      : {}),
                  })
                }
              />
            </Field>
            <Field
              label={t('服务 ID', 'Server ID')}
              tip={t('用于客户端配置，需唯一。', 'Unique key used in client files.')}
            >
              <input
                value={s.key}
                placeholder="docs-search"
                onChange={(e) => {
                  setKeyEdited(true)
                  change({ key: e.target.value })
                }}
              />
            </Field>
          </div>
          {!s.builtin && (
            <>
              {remote ? (
                <>
                  <div className="two remote-line">
                    <Field label={t('传输方式', 'Transport')}>
                      <select
                        value={s.transport}
                        onChange={(e) => change({ transport: e.target.value as Transport })}
                      >
                        <option value="http">Streamable HTTP</option>
                        <option value="sse">SSE · legacy</option>
                      </select>
                    </Field>
                    <Field label={t('服务地址', 'Endpoint')}>
                      <input
                        placeholder="https://example.com/mcp"
                        value={s.url}
                        onChange={(e) => change({ url: e.target.value })}
                      />
                    </Field>
                  </div>
                  <small>
                    {t(
                      '仅本机回环地址可使用 HTTP。请把令牌放在受保护的请求头里。',
                      'Use HTTPS or loopback HTTP. Put tokens in protected headers.',
                    )}
                  </small>
                </>
              ) : (
                <>
                  {mode === 'package' ? (
                    <>
                      <div className="package-line">
                        <Field label={t('包源', 'Registry')}>
                          <select
                            disabled={existing || !!s.origin}
                            value={meta.kind}
                            onChange={(e) =>
                              setMeta({ ...meta, kind: e.target.value as Package['kind'] })
                            }
                          >
                            <option value="npm">npm</option>
                            <option value="pypi">PyPI</option>
                            <option value="oci">Docker</option>
                          </select>
                        </Field>
                        <Field label={t('包名或镜像', 'Package or image')}>
                          <input
                            value={meta.name}
                            disabled={existing || !!s.origin}
                            placeholder="@scope/package"
                            onChange={(e) => setMeta({ ...meta, name: e.target.value })}
                          />
                        </Field>
                        <Field label={t('版本', 'Version')}>
                          <input
                            value={meta.version}
                            disabled={!installing}
                            placeholder="1.0.0"
                            onChange={(e) => setMeta({ ...meta, version: e.target.value })}
                          />
                        </Field>
                      </div>
                      {installing && meta.kind !== 'oci' && (
                        <Field
                          label={t('入口名（可选）', 'Executable name (optional)')}
                          tip={t(
                            'PyPI 默认与包同名。npm 会自动识别单一入口。',
                            'PyPI defaults to the package name. npm detects a single bin entry.',
                          )}
                        >
                          <input
                            value={meta.entry ?? ''}
                            onChange={(e) => setMeta({ ...meta, entry: e.target.value })}
                          />
                        </Field>
                      )}
                    </>
                  ) : (
                    <Field
                      label={t('可执行程序', 'Executable')}
                      tip={t(
                        '支持 node、npx、python、uv、uvx、docker 或绝对路径。',
                        'Use node, npx, python, uv, uvx, docker or an absolute path.',
                      )}
                    >
                      <input
                        className="mono"
                        value={s.command}
                        onChange={(e) => change({ command: e.target.value })}
                        placeholder="npx"
                      />
                    </Field>
                  )}
                  {data.requirements && <Info>{data.requirements}</Info>}
                  <Field
                    label={t('启动参数', 'Arguments')}
                    tip={t(
                      '每行一个参数，不加外层引号。请勿在这里输入密钥。',
                      'One argument per line without surrounding quotes. Never paste secrets here.',
                    )}
                  >
                    <textarea
                      rows={3}
                      className="mono"
                      value={args}
                      onChange={(e) => setArgs(e.target.value)}
                      placeholder={'-y\n@scope/package@1.0.0'}
                      spellCheck="false"
                    />
                  </Field>
                </>
              )}
              <div className="variables">
                <div className="flex items-center justify-between">
                  <h3>
                    {remote ? t('请求头', 'HTTP headers') : t('环境变量', 'Environment variables')}
                  </h3>
                  <Btn
                    className="link"
                    onClick={() =>
                      change({ vars: [...s.vars, { name: '', value: '', required: true }] })
                    }
                  >
                    <Plus />
                    {t('添加字段', 'Add field')}
                  </Btn>
                </div>
                {s.vars.map((v, i) => (
                  <div className="var-row" key={i}>
                    <input
                      placeholder={remote ? 'Authorization' : 'API_KEY'}
                      value={v.name}
                      onChange={(e) => updateVar(i, { name: e.target.value, set: false })}
                    />
                    <input
                      type="password"
                      autoComplete="new-password"
                      value={v.value || ''}
                      placeholder={
                        v.set
                          ? t('已保存 · 留空保留', 'Saved · blank to keep')
                          : remote
                            ? 'Bearer …'
                            : t('受保护的值', 'Protected value')
                      }
                      onChange={(e) => updateVar(i, { value: e.target.value })}
                    />
                    <CheckBox checked={!!v.required} change={(c) => updateVar(i, { required: c })}>
                      {t('必填', 'Required')}
                    </CheckBox>
                    <IconBtn
                      label={t('删除字段', 'Remove field')}
                      onClick={() => change({ vars: s.vars.filter((_, n) => n !== i) })}
                    >
                      <X />
                    </IconBtn>
                    {v.hint && <small>{v.hint}</small>}
                  </div>
                ))}
                <small className="flex items-center gap-1">
                  <LockKeyhole />
                  {t(
                    '字段值由系统凭据库保护，导出不含字段值。',
                    'Values are protected by the OS keystore and omitted from exports.',
                  )}
                </small>
              </div>
            </>
          )}
          <div className="two">
            <Field label={t('分组', 'Group')}>
              <input
                value={s.group}
                onChange={(e) => change({ group: e.target.value })}
                placeholder={t('例如，开发', 'e.g. Development')}
              />
            </Field>
            <Field label={t('标签', 'Tags')}>
              <input
                value={tags}
                placeholder={t('用逗号分隔', 'Comma-separated')}
                onChange={(e) => setTags(e.target.value)}
              />
            </Field>
          </div>
          <div className="actions">
            <CheckBox checked={s.favorite} change={(c) => change({ favorite: c })}>
              {t('收藏服务', 'Favorite')}
            </CheckBox>
            {!s.builtin && s.transport !== 'sse' && (
              <CheckBox checked={!!s.legacy} change={(c) => change({ legacy: c })}>
                {t('强制旧版握手', 'Force legacy handshake')}
              </CheckBox>
            )}
          </div>
        </>
      )}
      <ErrorBox error={err} />
    </Modal>
  )
}
