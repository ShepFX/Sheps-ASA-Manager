import { useEffect, useRef, useState } from 'preact/hooks'
import type { Server } from '../api'
import { useApp, useMay } from '../state'
import { isUp } from '../status'
import { attempt, bytes, Link, toast } from '../ui'
import { LogView } from './console'

/** A line chart of the last half hour with the value under the pointer. */
function Chart({ label, points, format, max }: { label: string; points: { t: number; v: number }[]; format: (v: number) => string; max?: number }) {
  const [at, setAt] = useState<number | null>(null)
  const box = useRef<SVGSVGElement>(null)
  const [w, setW] = useState(300)
  useEffect(() => {
    const o = new ResizeObserver(([e]) => setW(Math.max(80, e.contentRect.width)))
    o.observe(box.current!)
    return () => o.disconnect()
  }, [])
  const h = 72
  const top = max ?? Math.max(1e-9, ...points.map((p) => p.v)) * 1.15
  const t0 = points[0]?.t ?? 0
  const span = Math.max(1, (points[points.length - 1]?.t ?? 1) - t0)
  const xy = points.map((p) => [((p.t - t0) / span) * w, h - 2 - (Math.min(p.v, top) / top) * (h - 6)])
  const i = at ?? points.length - 1
  const p = points[i]
  return (
    <figure class="chart">
      <figcaption>
        <span>{label}</span>
        <b>{p ? format(p.v) : '-'}</b>
        <small>{at !== null && p ? new Date(p.t * 1000).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' }) : ''}</small>
      </figcaption>
      <svg
        ref={box}
        height={h}
        width="100%"
        role="img"
        aria-label={`${label}, now ${p ? format(points[points.length - 1].v) : 'unknown'}`}
        onPointerMove={(e) => {
          if (!points.length) return
          const x = e.clientX - box.current!.getBoundingClientRect().left
          let best = 0
          xy.forEach(([px], n) => Math.abs(px - x) < Math.abs(xy[best][0] - x) && (best = n))
          setAt(best)
        }}
        onPointerLeave={() => setAt(null)}
      >
        <line x1="0" x2={w} y1={h - 1.5} y2={h - 1.5} class="base" />
        {xy.length > 1 && <polyline points={xy.map((q) => q.join(',')).join(' ')} />}
        {at !== null && xy[at] && <circle cx={xy[at][0]} cy={xy[at][1]} r="4" />}
      </svg>
    </figure>
  )
}

export function Overview({ server: s }: { server: Server }) {
  const { host } = useApp()
  const owner = useMay()('owner')
  const cores = host?.cores ?? 1
  const latest = host?.branches?.find((b) => b.name === (s.branch || 'public'))?.build
  const old = latest && s.build && !s.switchDue && latest !== s.build
  const mods = (s.mods ?? []).filter((m) => m.enabled).length
  const address = `${host?.address || location.hostname}:${s.port}`
  return (
    <>
      {isUp(s) && (
        <div class="charts">
          <Chart label="Players" points={s.history.map((x) => ({ t: x.t, v: x.players }))} format={(v) => `${v} / ${s.maxPlayers}`} max={s.maxPlayers} />
          <Chart label="CPU" points={s.history.map((x) => ({ t: x.t, v: x.cpu / cores }))} format={(v) => `${v.toFixed(0)}%`} />
          <Chart label="Memory" points={s.history.map((x) => ({ t: x.t, v: x.rss }))} format={bytes} />
        </div>
      )}
      <dl class="facts">
        <div>
          <dt>Address on your network</dt>
          <dd>
            <button class="copy" title="Copy" onClick={() => attempt(() => navigator.clipboard.writeText(address)).then((ok) => ok && toast('Address copied'))}>
              {address}
            </button>
          </dd>
        </div>
        <div>
          <dt>Shown in the browser as</dt>
          <dd>{s.sessionName}</dd>
        </div>
        <div>
          <dt>Game build</dt>
          <dd>
            {s.build || 'Unknown'} {old && <em>{latest} is available</em>}
          </dd>
        </div>
        {owner && (
          <>
            <div>
              <dt>Mods</dt>
              <dd>
                <Link to={`/server/${s.id}/mods`}>{mods ? `${mods} active` : 'None'}</Link>
              </dd>
            </div>
            <div>
              <dt>Cluster</dt>
              <dd>
                <Link to="/clusters">{s.clusterId || 'None'}</Link>
              </dd>
            </div>
          </>
        )}
      </dl>
      {owner && <LogView server={s} short />}
    </>
  )
}
