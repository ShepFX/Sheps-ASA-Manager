import { useEffect } from 'preact/hooks'
import { act, type Server } from '../api'
import { mapOf } from '../catalog'
import { Tile } from '../picture'
import { useMay } from '../state'
import { Actions, isUp, Progress, statusText } from '../status'
import { attempt, Link, uptime } from '../ui'
import { versionName } from '../version'
import { Admin } from './admin'
import { Backups } from './backups'
import { Console } from './console'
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
  admin: ['Admin', Admin],
  players: ['Players', Players],
  map: ['Map', MapTab],
  mods: ['Mods', Mods],
  creatures: ['Creatures', Creatures],
  rules: ['Game settings', Rules],
  setup: ['Server setup', Setup],
  tasks: ['Schedule', Tasks],
  backups: ['Backups', Backups],
} as const
const forHelpers: Record<string, string[]> = { overview: [], admin: ['players', 'ban', 'world'], players: ['players', 'ban'] }

export function ServerPage({ server: s, tab }: { server: Server; tab: string }) {
  const may = useMay()
  const mine = Object.entries(tabs).filter(([id]) => may('owner') || (forHelpers[id] && (!forHelpers[id].length || forHelpers[id].some(may))))
  const key = (mine.some(([id]) => id === tab) ? tab : 'overview') as keyof typeof tabs
  const Page = tabs[key][1]
  // On a phone the row of tabs is wider than the screen.
  useEffect(() => document.querySelector('.tabs [aria-current]')?.scrollIntoView({ block: 'nearest', inline: 'center' }), [key])
  const why = [s.restartNeeded && 'your changes', s.modsDue.length > 0 && `${s.modsDue.length} mod update${s.modsDue.length > 1 ? 's' : ''}`].filter(Boolean)
  return (
    <>
      <div class="page-head server">
        {may('owner') ? (
          <Link to={`/server/${s.id}/setup`} class="edit-picture">
            <Tile server={s} />
            <span class="hidden">Change picture</span>
          </Link>
        ) : (
          <Tile server={s} />
        )}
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
      {s.switchDue && !s.operation && may('owner') && (
        <div class="notice row wrap">
          <span>The {versionName(s.branch)} version is chosen but not installed yet. The world is backed up first.</span>
          <button onClick={() => attempt(() => (isUp(s) ? act(s.id, 'restart', `?update=true&warn=${s.players.length ? s.warnMinutes : 0}`) : act(s.id, 'install')))}>
            {isUp(s) ? 'Restart and switch' : 'Switch now'}
          </button>
        </div>
      )}
      {why.length > 0 && !s.operation && <div class="notice">Restart the server to apply {why.join(' and ')}.</div>}
      <nav class="tabs" aria-label="Server pages">
        {mine.map(([id, [name]]) => (
          <Link key={id} to={`/server/${s.id}/${id}`} current={id === key}>
            {name}
            {id === 'admin' && s.players.length > 0 && <em>{s.players.length}</em>}
          </Link>
        ))}
      </nav>
      <Page server={s} />
    </>
  )
}
