import {
  createContext,
  useContext,
  useEffect,
  useRef,
  type ReactNode,
  type ButtonHTMLAttributes,
} from 'react'
import {
  X,
  TriangleAlert,
  Server as ServerIcon,
  Clock3,
  Braces,
  Cloud,
  Terminal,
  Box,
  Activity,
  LoaderCircle,
  Search,
  Check,
  Package as Pkg,
} from 'lucide-react'
import type { Callout, AppState } from './workspace'
import { type State, type Server, transport } from './api'
import logo from '../assets/harbor.svg'
import { problem } from './i18n'
export const Context = createContext<AppState>(null!)
export const useApp = () => useContext(Context)
export { logo }
export function Btn({ className = '', children, ...props }: ButtonHTMLAttributes<HTMLButtonElement>) {
  return (
    <button type="button" className={'btn ' + className} {...props}>
      {children}
    </button>
  )
}
export function IconBtn({
  label,
  children,
  className = '',
  ...props
}: ButtonHTMLAttributes<HTMLButtonElement> & { label: string }) {
  return (
    <Btn title={label} aria-label={label} className={'icon ' + className} {...props}>
      {children}
    </Btn>
  )
}
export function Modal({
  title,
  children,
  footer,
  close,
  size = '',
  subtitle,
}: {
  title: string
  children: ReactNode
  footer?: ReactNode
  close: () => void
  size?: string
  subtitle?: string
}) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => {
    const d = ref.current!
    d.showModal()
    return () => d.close()
  }, [])
  const { t } = useApp()
  return (
    <dialog
      aria-label={title}
      ref={ref}
      className={'modal ' + size}
      onCancel={(e) => {
        e.preventDefault()
        close()
      }}
      onMouseDown={(e) => {
        if (e.target === ref.current && getSelection()?.toString() === '') {
          const r = ref.current!.getBoundingClientRect()
          if (e.clientX < r.left || e.clientX > r.right || e.clientY < r.top || e.clientY > r.bottom)
            close()
        }
      }}
    >
      <header>
        <div className="min-w-0">
          <h2>{title}</h2>
          {subtitle && <p>{subtitle}</p>}
        </div>
        <IconBtn label={t('关闭', 'Close')} onClick={close}>
          <X />
        </IconBtn>
      </header>
      <div className="modal-body">{children}</div>
      {footer && <footer>{footer}</footer>}
    </dialog>
  )
}
export function Confirm({ data, done }: { data: Callout; done: (ok: boolean) => void }) {
  const { t } = useApp()
  return (
    <Modal
      title={data.title}
      close={() => done(false)}
      size="small"
      footer={
        <>
          <Btn onClick={() => done(false)}>{t('取消', 'Cancel')}</Btn>
          <Btn className={data.danger ? 'danger' : 'primary'} onClick={() => done(true)}>
            {data.label ?? t('确认', 'Confirm')}
          </Btn>
        </>
      }
    >
      {data.body}
    </Modal>
  )
}
export function Heading({
  title,
  sub,
  children,
}: {
  title: string
  sub?: ReactNode
  children?: ReactNode
}) {
  return (
    <div className="heading">
      <div>
        <h1>{title}</h1>
        {sub && <p>{sub}</p>}
      </div>
      <div className="actions">{children}</div>
    </div>
  )
}
export function Section({
  title,
  action,
  children,
  className = '',
}: {
  title: ReactNode
  action?: ReactNode
  children: ReactNode
  className?: string
}) {
  return (
    <section className={'card ' + className}>
      <div className="section-head">
        <h2>{title}</h2>
        {action}
      </div>
      {children}
    </section>
  )
}
export function Empty({
  title,
  info,
  children,
  icon,
}: {
  title: string
  info?: string
  children?: ReactNode
  icon?: ReactNode
}) {
  return (
    <div className="empty">
      <div className="empty-icon">{icon ?? <ServerIcon />}</div>
      <h3>{title}</h3>
      {info && <p>{info}</p>}
      {children}
    </div>
  )
}
export function Info({
  children,
  warn = false,
  good = false,
}: {
  children: ReactNode
  warn?: boolean
  good?: boolean
}) {
  return (
    <div className={'notice ' + (warn ? 'warn' : good ? 'good' : '')}>
      {warn ? <TriangleAlert /> : good ? <Check /> : <Activity />}
      <div className="min-w-0">{children}</div>
    </div>
  )
}
export function ErrorBox({ error }: { error: unknown }) {
  const { t } = useApp()
  return error ? <Info warn>{problem(error, t)}</Info> : null
}
export function Spinner() {
  return <LoaderCircle className="spinner" />
}
export function SearchBox({
  value,
  onChange,
  placeholder,
}: {
  value: string
  onChange: (v: string) => void
  placeholder: string
}) {
  const { t } = useApp()
  return (
    <div className="searchbox">
      <Search />
      <input
        aria-label={placeholder}
        placeholder={placeholder}
        value={value}
        onChange={(e) => onChange(e.target.value)}
      />
      {value && (
        <button type="button" aria-label={t('清除搜索', 'Clear search')} onClick={() => onChange('')}>
          <X size={14} />
        </button>
      )}
    </div>
  )
}
export function Field({
  label,
  tip,
  children,
}: {
  label: ReactNode
  tip?: ReactNode
  children: ReactNode
}) {
  return (
    <label className="field">
      <span>{label}</span>
      {children}
      {tip && <small>{tip}</small>}
    </label>
  )
}
export function Tabs<K extends string>({
  value,
  choices,
  onChange,
}: {
  value: K
  choices: [K, ReactNode][]
  onChange: (k: K) => void
}) {
  return (
    <div className="tabs">
      {choices.map(([k, label]) => (
        <button
          type="button"
          key={k}
          aria-pressed={value === k}
          onClick={() => onChange(k)}
          className={value === k ? 'selected' : ''}
        >
          {label}
        </button>
      ))}
    </div>
  )
}
export function StatusBadge({ state }: { state: State }) {
  const { t } = useApp()
  const names = {
    running: t('运行中', 'Running'),
    stopped: t('已停止', 'Stopped'),
    error: t('异常', 'Error'),
    busy: t('处理中', 'Working'),
  }
  return (
    <span className={'badge ' + state}>
      <i />
      {names[state]}
    </span>
  )
}
export function Avatar({ server: s }: { server: Server }) {
  if (s.builtin === 'toolbox') return <img src={logo} alt="" className="avatar" />
  const type = s.builtin || s.package?.kind || s.transport
  return (
    <span className={'avatar a-' + type}>
      {s.builtin === 'clock' ? (
        <Clock3 />
      ) : s.builtin === 'text' ? (
        <Braces />
      ) : s.package?.kind === 'oci' ? (
        <Box />
      ) : s.package ? (
        <Pkg />
      ) : s.transport === 'stdio' ? (
        <Terminal />
      ) : (
        <Cloud />
      )}
    </span>
  )
}
export function ServerName({ server: s, sub }: { server: Server; sub?: ReactNode }) {
  return (
    <div className="server-name">
      <Avatar server={s} />
      <div className="min-w-0">
        <strong title={s.name}>{s.name}</strong>
        <small>{sub ?? transport(s.transport)}</small>
      </div>
    </div>
  )
}
export function CheckBox({
  checked,
  change,
  children,
  disabled,
}: {
  checked: boolean
  change: (c: boolean) => void
  children: ReactNode
  disabled?: boolean
}) {
  return (
    <label className="check">
      <input
        type="checkbox"
        disabled={disabled}
        checked={checked}
        onChange={(e) => change(e.target.checked)}
      />
      {children}
    </label>
  )
}
