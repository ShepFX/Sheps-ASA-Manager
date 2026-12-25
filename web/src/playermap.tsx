import { useEffect, useRef, useState } from 'preact/hooks'
import { get, type MapView } from './api'
import { mapOf } from './catalog'
import { Icon } from './ui'

/** Follows every player map. Null until the first answer. */
export function useMaps() {
  const [state, setState] = useState<{ maps: MapView[] | null; lost: boolean }>({ maps: null, lost: false })
  useEffect(() => {
    let timer = 0
    let gone = false
    const load = async () => {
      if (!document.hidden)
        try {
          const maps = await get<MapView[]>('/map')
          if (!gone) setState({ maps, lost: false })
        } catch {
          if (!gone) setState((s) => ({ ...s, lost: true }))
        }
      if (!gone) timer = window.setTimeout(load, 3000)
    }
    load()
    return () => {
      gone = true
      clearTimeout(timer)
    }
  }, [])
  return state
}

type Player = MapView['players'][number]
const limit = (v: number, lo: number, hi: number) => Math.min(hi, Math.max(lo, v))

export function PlayerMap({ view }: { view: MapView }) {
  const box = useRef<HTMLDivElement>(null)
  const [layer, setLayer] = useState(0)
  const [at, setAt] = useState({ k: 1, x: 0, y: 0 }) // zoom, and the top left corner in box widths
  const [picked, setPicked] = useState('')
  const touches = useRef(new Map<number, { x: number; y: number }>())

  const zoom = (by: number, cx = 0.5, cy = 0.5) =>
    setAt((v) => {
      const k = limit(v.k * by, 1, 12)
      return { k, x: limit(cx - ((cx - v.x) * k) / v.k, 1 - k, 0), y: limit(cy - ((cy - v.y) * k) / v.k, 1 - k, 0) }
    })
  const place = (e: { clientX: number; clientY: number }) => {
    const r = box.current!.getBoundingClientRect()
    return { x: (e.clientX - r.left) / r.width, y: (e.clientY - r.top) / r.height }
  }
  useEffect(() => {
    const el = box.current!
    const wheel = (e: WheelEvent) => {
      e.preventDefault()
      const p = place(e)
      zoom(Math.exp(-limit(e.deltaY, -200, 200) / 300), p.x, p.y)
    }
    el.addEventListener('wheel', wheel, { passive: false })
    return () => el.removeEventListener('wheel', wheel)
  }, [])
  const move = (e: PointerEvent) => {
    const t = touches.current
    const was = t.get(e.pointerId)
    if (!was) return
    const now = place(e)
    const other = [...t].find(([id]) => id !== e.pointerId)?.[1]
    t.set(e.pointerId, now)
    if (other) {
      const gap = (p: { x: number; y: number }) => Math.max(0.01, Math.hypot(p.x - other.x, p.y - other.y))
      zoom(gap(now) / gap(was), (now.x + other.x) / 2, (now.y + other.y) / 2)
    } else setAt((v) => ({ ...v, x: limit(v.x + now.x - was.x, 1 - v.k, 0), y: limit(v.y + now.y - was.y, 1 - v.k, 0) }))
  }
  const lift = (e: PointerEvent) => void touches.current.delete(e.pointerId)
  const find = (p: Player) => {
    const k = Math.max(at.k, 4)
    setLayer(p.layer)
    setPicked(p.name)
    setAt({ k, x: limit(0.5 - p.x * k, 1 - k, 0), y: limit(0.5 - p.y * k, 1 - k, 0) })
  }

  const shown = view.players.filter((p) => p.layer === layer)
  const picture = view.layers[layer]?.picture
  let note = ''
  if (!view.running) note = 'The server is not running.'
  else if (view.age < 0) note = 'Waiting for the game to send positions.'
  else if (view.age > 90) note = 'The game has stopped sending positions.'
  else if (!view.players.length) note = 'Nobody is online.'

  return (
    <div class="playermap">
      <div
        ref={box}
        class="map-box"
        role="img"
        aria-label={`Map of ${mapOf(view.map).name} with ${shown.length} players`}
        onPointerDown={(e) => {
          e.currentTarget.setPointerCapture(e.pointerId)
          touches.current.set(e.pointerId, place(e))
        }}
        onPointerMove={move}
        onPointerUp={lift}
        onPointerCancel={lift}
      >
        <div class="map-area" style={{ left: `${at.x * 100}%`, top: `${at.y * 100}%`, width: `${at.k * 100}%`, height: `${at.k * 100}%` }}>
          {picture && <img key={picture} src={`/maps/${picture}.webp`} alt="" draggable={false} onError={(e) => (e.currentTarget.hidden = true)} />}
          {shown.map((p) => (
            <span key={p.name} class={p.name === picked ? 'pin picked' : 'pin'} style={{ left: `${limit(p.x, 0, 1) * 100}%`, top: `${limit(p.y, 0, 1) * 100}%` }}>
              {p.name}
            </span>
          ))}
        </div>
      </div>
      <div class="map-side">
        <div class="row wrap">
          <button class="icon" aria-label="Zoom in" onClick={() => zoom(1.6)}>
            <Icon name="plus" />
          </button>
          <button class="icon" aria-label="Zoom out" onClick={() => zoom(1 / 1.6)}>
            <Icon name="minus" />
          </button>
          <button disabled={at.k === 1} onClick={() => setAt({ k: 1, x: 0, y: 0 })}>
            Whole map
          </button>
        </div>
        {view.layers.length > 1 && (
          <div class="choice" role="group" aria-label="Part of the map">
            {view.layers.map((l, n) => (
              <button key={l.name} aria-pressed={n === layer} onClick={() => setLayer(n)}>
                {l.name}
              </button>
            ))}
          </div>
        )}
        {note ? <p class="muted">{note}</p> : <p class="muted">Updated {view.age < 5 ? 'just now' : `${view.age} seconds ago`}</p>}
        <ul>
          {view.players.map((p) => (
            <li key={p.name}>
              <button aria-pressed={p.name === picked} onClick={() => find(p)}>
                <b>{p.name}</b>
                <small>
                  {p.lat.toFixed(1)}, {p.lon.toFixed(1)}
                </small>
              </button>
            </li>
          ))}
        </ul>
      </div>
    </div>
  )
}
