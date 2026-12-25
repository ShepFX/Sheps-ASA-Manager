import { render } from 'preact'
import { useState } from 'preact/hooks'
import { mapOf } from './catalog'
import { PlayerMap, useMaps } from './playermap'
import './style.css'

function Page() {
  const { maps, lost } = useMaps()
  const [id, setId] = useState(location.hash.slice(1))
  const view = maps?.find((v) => v.id === id) ?? maps?.[0]
  return (
    <main class="map-page">
      <div class="page-head">
        <div>
          <h1>{view ? view.name : 'Player map'}</h1>
          {view && <p>{mapOf(view.map).name}</p>}
        </div>
      </div>
      {lost && <div class="notice bad">Can't reach the server manager. Trying again.</div>}
      {maps && maps.length > 1 && (
        <nav class="tabs" aria-label="Servers">
          {maps.map((v) => (
            <a key={v.id} href={'#' + v.id} aria-current={v === view ? 'page' : undefined} onClick={() => setId(v.id)}>
              {v.name}
              {v.players.length > 0 && <em>{v.players.length}</em>}
            </a>
          ))}
        </nav>
      )}
      {view ? <PlayerMap key={view.id} view={view} /> : maps && <p class="muted">No server is using the map.</p>}
    </main>
  )
}

render(<Page />, document.getElementById('app')!)
