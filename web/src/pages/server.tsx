import { useEffect } from 'preact/hooks'
import type { Server } from '../api'
import { mapOf } from '../catalog'
import { Actions, isUp, Progress, statusText } from '../status'
import { Link, uptime } from '../ui'
import { Backups } from './backups'
import { Console } from './console'
import { MapTile } from './home'
import { Creatures } from './creatures'
import { MapTab } from './map'
import { Mods } from './mods'
import { Overview } from './overview'
import { Players } from './players'
import { Rules } from './rules'
import { Setup } from './setup'
import { Tasks } from './tasks'

const tabs = {
  overview: ['Overview', Overview],
  console: ['Console', Console],
  players: ['Players', Players],
  map: ['Map', MapTab],
  mods: ['Mods', Mods],
  creatures: ['Creatures', Creatures],
  rules: ['Game settings', Rules],
  setup: ['Server setup', Setup],
  tasks: ['Schedule', Tasks],
  backups: ['Backups', Backups],
} as const

export function ServerPage({ server: s, tab }: { server: Server; tab: string }) {
  const key = (tab in tabs ? tab : 'overview') as keyof typeof tabs
  const Page = tabs[key][1]
  // On a phone the row of tabs is wider than the screen.
  useEffect(() => document.querySelector('.tabs [aria-current]')?.scrollIntoView({ block: 'nearest', inline: 'center' }), [key])
  const why = [s.restartNeeded && 'your changes', s.modsDue.length > 0 && `${s.modsDue.length} mod update${s.modsDue.length > 1 ? 's' : ''}`].filter(Boolean)
  return (
    <>
      <div class="page-head server">
        <MapTile map={s.map} />
        <div>
          <h1>{s.name}</h1>
          <p class={'state ' + s.status}>
            <i class={'dot ' + s.status} /> {statusText(s)}
            <small>
              {mapOf(s.map).name}
              {isUp(s) && `, up ${uptime(s.startedAt)}`}
            </small>
          </p>
        </div>
        <Actions server={s} />
      </div>
      <Progress server={s} />
      {s.error && <div class="notice bad">{s.error}</div>}
      {why.length > 0 && !s.operation && <div class="notice">Restart the server to apply {why.join(' and ')}.</div>}
      <nav class="tabs" aria-label="Server pages">
        {Object.entries(tabs).map(([id, [name]]) => (
          <Link key={id} to={`/server/${s.id}/${id}`} current={id === key}>
            {name}
            {id === 'players' && s.players.length > 0 && <em>{s.players.length}</em>}
          </Link>
        ))}
      </nav>
      <Page server={s} />
    </>
  )
}
