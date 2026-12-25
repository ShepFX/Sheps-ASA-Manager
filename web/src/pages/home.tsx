import { mapOf } from '../catalog'
import { useApp, useMay } from '../state'
import { Actions, Progress, statusText } from '../status'
import { bytes, Empty, Link, uptime } from '../ui'

export function MapTile({ map }: { map: string }) {
  const m = mapOf(map)
  const letters = m.name.replace(/^The /, '').split(/\s+/).map((w) => w[0]).join('').slice(0, 2)
  return (
    <span class="tile" style={{ '--tint': m.tint }} aria-hidden="true">
      {letters.length > 1 ? letters : m.name.replace(/^The /, '').slice(0, 2)}
    </span>
  )
}

export function Home({ onAdd }: { onAdd: () => void }) {
  const servers = useApp().servers ?? []
  const owner = useMay()('owner')
  const online = servers.reduce((n, s) => n + s.players.length, 0)
  const running = servers.filter((s) => s.status === 'running').length
  if (!servers.length && !owner)
    return (
      <Empty title="No servers to show">
        <p>The owner hasn't given you a server to help with yet.</p>
      </Empty>
    )
  if (!servers.length)
    return (
      <Empty title="Add your first server">
        <p>The manager downloads the game server from Steam, sets it up and keeps it running. You can also point it at a server you already have.</p>
        <button class="primary" onClick={onAdd}>
          Add a server
        </button>
      </Empty>
    )
  return (
    <>
      <div class="page-head">
        <div>
          <h1>All servers</h1>
          <p>
            {running} of {servers.length} running, {online} player{online === 1 ? '' : 's'} online
          </p>
        </div>
        {owner && (
          <button class="primary" onClick={onAdd}>
            Add a server
          </button>
        )}
      </div>
      <ul class="servers">
        {servers.map((s) => {
          const last = s.history[s.history.length - 1]
          return (
            <li key={s.id}>
              <Link to={'/server/' + s.id} class="who">
                <MapTile map={s.map} />
                <span>
                  <b>{s.name}</b>
                  <small>{mapOf(s.map).name}</small>
                </span>
              </Link>
              <span class={'state ' + s.status}>
                <i class={'dot ' + s.status} /> {statusText(s)}
                {s.status === 'running' && <small>{uptime(s.startedAt)}</small>}
              </span>
              <dl>
                <div>
                  <dt>Players</dt>
                  <dd>{s.status === 'running' ? `${s.players.length} / ${s.maxPlayers}` : '-'}</dd>
                </div>
                <div>
                  <dt>Memory</dt>
                  <dd>{last ? bytes(last.rss) : '-'}</dd>
                </div>
                <div>
                  <dt>Port</dt>
                  <dd>{s.port}</dd>
                </div>
              </dl>
              <Actions server={s} compact />
              {s.operation && <Progress server={s} />}
              {s.error && !s.operation && <p class="error">{s.error}</p>}
            </li>
          )
        })}
      </ul>
    </>
  )
}
