import type { ComponentChildren } from 'preact'
import { useEffect, useRef, useState } from 'preact/hooks'

type Kids = { children?: ComponentChildren }

// Toasts

type Toast = { id: number; text: string; bad: boolean }
let toasts: Toast[] = []
let drawToasts = () => {}
let toastID = 0

export function toast(text: string, bad = false) {
  const t = { id: ++toastID, text, bad }
  toasts = [...toasts.slice(-2), t]
  drawToasts()
  setTimeout(() => close(t.id), bad ? 9000 : 3500)
}
function close(id: number) {
  toasts = toasts.filter((t) => t.id !== id)
  drawToasts()
}
/** Runs something and reports a failure. Returns whether it worked. */
export async function attempt(fn: () => Promise<unknown>, done?: string): Promise<boolean> {
  try {
    await fn()
    if (done) toast(done)
    return true
  } catch (e) {
    toast((e as Error).message, true)
    return false
  }
}
export function Toasts() {
  const [, redraw] = useState(0)
  drawToasts = () => redraw((n) => n + 1)
  return (
    <div class="toasts" role="status">
      {toasts.map((t) => (
        <button key={t.id} class={t.bad ? 'toast bad' : 'toast'} onClick={() => close(t.id)}>
          {t.text}
        </button>
      ))}
    </div>
  )
}

// Dialogs

export function Dialog({ title, onClose, wide, children }: Kids & { title: string; onClose: () => void; wide?: boolean }) {
  const ref = useRef<HTMLDialogElement>(null)
  useEffect(() => ref.current?.showModal(), [])
  return (
    <dialog
      ref={ref}
      class={wide ? 'wide' : ''}
      aria-label={title}
      onClose={onClose}
      onMouseDown={(e) => e.target === ref.current && ref.current?.close()}
    >
      <div class="dialog-body">
        <header>
          <h2>{title}</h2>
          <button class="icon" aria-label="Close" onClick={() => ref.current?.close()}>
            <Icon name="close" />
          </button>
        </header>
        {children}
      </div>
    </dialog>
  )
}

type Ask = { title: string; body: ComponentChildren; action: string; danger?: boolean }
let showAsk: (a: Ask & { done: (ok: boolean) => void }) => void = () => {}
export const ask = (a: Ask) => new Promise<boolean>((done) => showAsk({ ...a, done }))

export function Asker() {
  const [q, setQ] = useState<(Ask & { done: (ok: boolean) => void }) | null>(null)
  showAsk = setQ
  if (!q) return null
  const end = (ok: boolean) => {
    q.done(ok)
    setQ(null)
  }
  return (
    <Dialog title={q.title} onClose={() => end(false)}>
      <div class="ask">{q.body}</div>
      <footer>
        <button onClick={() => end(false)}>Cancel</button>
        <button class={q.danger ? 'danger' : 'primary'} onClick={() => end(true)}>
          {q.action}
        </button>
      </footer>
    </Dialog>
  )
}

// Unsaved edits: one form at a time can hold them, and leaving it asks first.

let dirty = false
export function useDirty(on: boolean) {
  useEffect(() => {
    dirty = on
    return () => void (dirty = false)
  }, [on])
}
addEventListener('beforeunload', (e) => dirty && e.preventDefault())

export async function go(path: string) {
  if (dirty) {
    const ok = await ask({ title: 'Leave without saving?', body: 'Your changes on this page will be lost.', action: 'Discard changes', danger: true })
    if (!ok) return
    dirty = false
  }
  location.hash = path
}
export function Link({ to, class: cls, current, children }: Kids & { to: string; class?: string; current?: boolean }) {
  return (
    <a
      href={'#' + to}
      class={cls}
      aria-current={current ? 'page' : undefined}
      onClick={(e) => {
        if (e.ctrlKey || e.metaKey) return
        e.preventDefault()
        go(to)
      }}
    >
      {children}
    </a>
  )
}
export function SaveBar({ show, note, onSave, onReset }: { show: boolean; note?: string; onSave: () => Promise<unknown>; onReset: () => void }) {
  const [busy, setBusy] = useState(false)
  useDirty(show)
  if (!show) return null
  return (
    <div class="savebar">
      <span>{note ?? 'You have unsaved changes'}</span>
      <button onClick={onReset}>Discard</button>
      <button
        class="primary"
        disabled={busy}
        onClick={async () => {
          setBusy(true)
          await onSave()
          setBusy(false)
        }}
      >
        Save
      </button>
    </div>
  )
}

// Form controls

export function Field({ label, help, children, wide }: Kids & { label: string; help?: ComponentChildren; wide?: boolean }) {
  return (
    <label class={wide ? 'field wide' : 'field'}>
      <span class="label">{label}</span>
      {children}
      {help && <span class="help">{help}</span>}
    </label>
  )
}
export function Text({ value, onChange, ...rest }: { value: string; onChange: (v: string) => void; [k: string]: unknown }) {
  return <input type="text" spellcheck={false} autocomplete="off" {...rest} value={value} onInput={(e) => onChange(e.currentTarget.value)} />
}
export function Num({ value, onChange, ...rest }: { value: number; onChange: (v: number) => void; [k: string]: unknown }) {
  return <input type="number" {...rest} value={value} onInput={(e) => onChange(e.currentTarget.valueAsNumber || 0)} />
}
export function Secret({ value, onChange, ...rest }: { value: string; onChange: (v: string) => void; [k: string]: unknown }) {
  const [shown, setShown] = useState(false)
  return (
    <span class="secret">
      <input
        spellcheck={false}
        autocomplete="new-password"
        {...rest}
        type={(shown ? 'text' : 'password') as 'password'}
        value={value}
        onInput={(e) => onChange(e.currentTarget.value)}
      />
      <button type="button" onClick={() => setShown(!shown)}>
        {shown ? 'Hide' : 'Show'}
      </button>
    </span>
  )
}
export function Switch({ on, onChange, label, help, disabled }: { on: boolean; onChange: (v: boolean) => void; label: string; help?: ComponentChildren; disabled?: boolean }) {
  return (
    <label class="switch">
      <input type="checkbox" role="switch" checked={on} disabled={disabled} onChange={(e) => onChange(e.currentTarget.checked)} />
      <span>
        {label}
        {help && <span class="help">{help}</span>}
      </span>
    </label>
  )
}
export function Section({ title, note, side, children }: Kids & { title: string; note?: ComponentChildren; side?: ComponentChildren }) {
  return (
    <section>
      <div class="section-head">
        <div>
          <h2>{title}</h2>
          {note && <p>{note}</p>}
        </div>
        {side}
      </div>
      {children}
    </section>
  )
}
export function Empty({ title, children }: Kids & { title: string }) {
  return (
    <div class="empty">
      <h3>{title}</h3>
      {children}
    </div>
  )
}

const paths: Record<string, string> = {
  close: 'M5 5l10 10M15 5L5 15',
  plus: 'M10 4v12M4 10h12',
  minus: 'M4 10h12',
  up: 'M5 12l5-5 5 5',
  down: 'M5 8l5 5 5-5',
  trash: 'M4 6h12M8 6V4h4v2M6 6l1 10h6l1-10',
  gear: 'M3 6h8M15 6h2M3 14h2M9 14h8M13 4v4M7 12v4',
  menu: 'M3 6h14M3 10h14M3 14h14',
  link: 'M8 12l4-4M9 6l1.5-1.5a3.5 3.5 0 015 5L14 11M11 14l-1.5 1.5a3.5 3.5 0 01-5-5L6 9',
  home: 'M4 4h5v5H4zM11 4h5v5h-5zM4 11h5v5H4zM11 11h5v5h-5z',
}
export const Icon = ({ name }: { name: string }) => (
  <svg class="ico" viewBox="0 0 20 20" aria-hidden="true">
    <path d={paths[name]} />
  </svg>
)

// Numbers and dates

export const bytes = (n: number) => {
  if (!n) return '0 MB'
  const g = n / 2 ** 30
  return g >= 1 ? `${g.toFixed(g < 10 ? 1 : 0)} GB` : `${Math.max(1, Math.round(n / 2 ** 20))} MB`
}
export function ago(iso: string) {
  const s = (Date.now() - Date.parse(iso)) / 1000
  if (s < 60) return 'just now'
  for (const [unit, len] of [['day', 86400], ['hour', 3600], ['minute', 60]] as const)
    if (s >= len) {
      const n = Math.floor(s / len)
      return n > 60 && unit === 'day' ? new Date(iso).toLocaleDateString() : `${n} ${unit}${n > 1 ? 's' : ''} ago`
    }
  return ''
}
export function uptime(iso?: string) {
  if (!iso) return ''
  const m = Math.max(0, Math.floor((Date.now() - Date.parse(iso)) / 60000))
  const d = Math.floor(m / 1440)
  const h = Math.floor((m % 1440) / 60)
  return d ? `${d}d ${h}h` : h ? `${h}h ${m % 60}m` : `${m}m`
}
export const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b)
