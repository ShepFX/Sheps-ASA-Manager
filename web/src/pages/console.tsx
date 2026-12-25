import { useEffect, useLayoutEffect, useRef, useState } from 'preact/hooks'
import { get, post, type Line, type Server } from '../api'
import { commands } from '../catalog'
import { onLine } from '../state'
import { attempt } from '../ui'

const sources = { all: 'Everything', manager: 'Manager', game: 'Game', rcon: 'Commands', steam: 'Steam' }

function useLog(id: string) {
  const [lines, setLines] = useState<Line[]>([])
  useEffect(() => {
    let live = true
    const add = (more: Line[]) =>
      setLines((old) => {
        const all = new Map([...old, ...more].map((l) => [l.n, l]))
        return [...all.values()].sort((a, b) => a.n - b.n).slice(-2000)
      })
    // Busy servers log in bursts, so draw at most a few times a second.
    let queue: Line[] = []
    const timer = setInterval(() => {
      if (queue.length) add(queue.splice(0))
    }, 200)
    const off = onLine((sid, l) => sid === id && queue.push(l))
    get<Line[]>(`/servers/${id}/log`).then((l) => live && add(l), () => {})
    return () => {
      live = false
      clearInterval(timer)
      off()
    }
  }, [id])
  return lines
}

export function LogView({ server, short }: { server: Server; short?: boolean }) {
  const all = useLog(server.id)
  const [source, setSource] = useState('all')
  const [find, setFind] = useState('')
  const box = useRef<HTMLDivElement>(null)
  const stick = useRef(true)
  let lines = all.filter((l) => (source === 'all' || l.source === source) && (!find || l.text.toLowerCase().includes(find.toLowerCase())))
  if (short) lines = lines.filter((l) => l.source === 'manager').slice(-12)
  else lines = lines.slice(-800)
  useLayoutEffect(() => {
    if (stick.current && box.current) box.current.scrollTop = box.current.scrollHeight
  }, [lines.length, lines[lines.length - 1]?.n])
  return (
    <div class={short ? 'log short' : 'log'}>
      <div class="log-tools">
        {short ? (
          <h2>Recent activity</h2>
        ) : (
          <>
            <select aria-label="Show" value={source} onChange={(e) => setSource(e.currentTarget.value)}>
              {Object.entries(sources).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
            <input type="search" placeholder="Find in log" aria-label="Find in log" value={find} onInput={(e) => setFind(e.currentTarget.value)} />
          </>
        )}
      </div>
      <div
        class="lines"
        ref={box}
        tabIndex={0}
        role="log"
        aria-live="off"
        onScroll={(e) => {
          const b = e.currentTarget
          stick.current = b.scrollHeight - b.scrollTop - b.clientHeight < 40
        }}
      >
        {lines.map((l) => (
          <div key={l.n} class={l.source}>
            <time>{new Date(l.time).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit', second: '2-digit' })}</time>
            <span>{l.text}</span>
          </div>
        ))}
        {!lines.length && <p>{find ? 'No lines match.' : 'Nothing here yet.'}</p>}
      </div>
    </div>
  )
}

export function Console({ server: s }: { server: Server }) {
  const [cmd, setCmd] = useState('')
  const [busy, setBusy] = useState(false)
  const history = useRef<string[]>([])
  const pos = useRef(0)
  const ready = s.status === 'running'
  const input = useRef<HTMLInputElement>(null)
  useEffect(() => input.current?.focus(), [busy])
  return (
    <div class="console">
      <LogView server={s} />
      <form
        onSubmit={async (e) => {
          e.preventDefault()
          if (!cmd.trim()) return
          setBusy(true)
          if (await attempt(() => post(`/servers/${s.id}/console`, { command: cmd }))) {
            history.current.push(cmd)
            pos.current = history.current.length
            setCmd('')
          }
          setBusy(false)
        }}
      >
        <input
          ref={input}
          type="text"
          list="commands"
          autocomplete="off"
          spellcheck={false}
          disabled={!ready || busy}
          aria-label="Command"
          placeholder={ready ? 'Type a command, such as SaveWorld' : 'Commands work once the server is running'}
          value={cmd}
          onInput={(e) => setCmd(e.currentTarget.value)}
          onKeyDown={(e) => {
            // The arrows walk the history unless the suggestion list needs them.
            const step = e.key === 'ArrowUp' ? -1 : e.key === 'ArrowDown' ? 1 : 0
            if (!step || (cmd && cmd !== history.current[pos.current])) return
            e.preventDefault()
            pos.current = Math.min(history.current.length, Math.max(0, pos.current + step))
            setCmd(history.current[pos.current] ?? '')
          }}
        />
        <datalist id="commands">
          {commands.map((c) => (
            <option key={c} value={c} />
          ))}
        </datalist>
        <button class="primary" disabled={!ready || busy}>
          Send
        </button>
      </form>
    </div>
  )
}
