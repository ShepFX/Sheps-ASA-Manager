import { useEffect, useState } from 'preact/hooks'
import type { Host, Line, Me, Server } from './api'

type State = { servers: Server[] | null; host: Host | null; version: string; me: Me | null; online: boolean }

let state: State = { servers: null, host: null, version: '', me: null, online: true }
const watchers = new Set<() => void>()
const lineWatchers = new Set<(id: string, line: Line) => void>()

function set(next: Partial<State>) {
  state = { ...state, ...next }
  watchers.forEach((w) => w())
}

export function useApp(): State {
  const [, redraw] = useState(0)
  useEffect(() => {
    const w = () => redraw((n) => n + 1)
    watchers.add(w)
    w()
    return () => void watchers.delete(w)
  }, [])
  return state
}

/** Whether the signed-in user may do something. Only the owner may do 'owner'. The manager checks this too. */
export function useMay() {
  const { me } = useApp()
  return (right: string) => !!me && (me.owner || !!me.can?.includes(right))
}

export function onLine(fn: (id: string, line: Line) => void) {
  lineWatchers.add(fn)
  return () => void lineWatchers.delete(fn)
}

/** Opens the live feed. The browser reconnects by itself and gets a fresh snapshot. */
export function connect() {
  const es = new EventSource('/api/events')
  es.onmessage = (m) => {
    const e = JSON.parse(m.data)
    const servers = state.servers ?? []
    if (e.type === 'init') set({ ...e.data, online: true })
    else if (e.type === 'host') set({ host: e.data })
    else if (e.type === 'log') lineWatchers.forEach((w) => w(e.server, e.data))
    else if (e.type === 'removed') set({ servers: servers.filter((s) => s.id !== e.server) })
    else if (e.type === 'server')
      set({
        servers: servers.some((s) => s.id === e.server)
          ? servers.map((s) => (s.id === e.server ? e.data : s))
          : [...servers, e.data],
      })
  }
  es.onerror = () => {
    set({ online: false })
    // A closed stream means it was refused, most likely because the session ended.
    if (es.readyState === EventSource.CLOSED) window.dispatchEvent(new Event('signed-out'))
  }
  return () => es.close()
}

export function usePath() {
  const [path, setPath] = useState(location.hash.slice(1) || '/')
  useEffect(() => {
    const f = () => setPath(location.hash.slice(1) || '/')
    addEventListener('hashchange', f)
    return () => removeEventListener('hashchange', f)
  }, [])
  return path
}
