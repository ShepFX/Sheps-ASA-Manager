import { useEffect, useState } from 'preact/hooks'
import { call, get, post, type Played, type Server } from '../api'
import { useMay } from '../state'
import { ago, ask, attempt, Dialog, Empty, Section, Switch } from '../ui'

export type Lists = Record<'admins' | 'allowed' | 'priority', string[]>
const has = (l: string[] | undefined, id: string) => !!l?.some((x) => x.toLowerCase() === id.toLowerCase())
const played = (sec: number) => {
  const m = Math.floor(sec / 60)
  return m < 1 ? 'under a minute' : m < 60 ? `${m} min` : `${Math.floor(m / 60)} h ${m % 60} min`
}
const when = (iso: string) => new Date(iso).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })
const sorts = { last: 'Last seen', time: 'Most time played', name: 'Name' }

export async function ban(s: Server, id: string, name: string, on: boolean) {
  const wait = s.status === 'running' ? '' : ' The server is off, so this happens when it starts.'
  if (on && !(await ask({ title: `Ban ${name}?`, body: `They stay banned until you unban them.${wait}`, action: 'Ban', danger: true }))) return false
  return attempt(() => post(`/servers/${s.id}/players/${id}/ban`, { on }), `${name} ${wait ? 'will be' : 'was'} ${on ? 'banned' : 'unbanned'}`)
}

function Person({ server: s, person: p, online, lists, reload, onClose }: { server: Server; person: Played; online: boolean; lists: Lists | null; reload: () => void; onClose: () => void }) {
  const may = useMay()
  const name = p.name || p.id
  const put = async (list: keyof Lists, on: boolean) => {
    if (list === 'admins' && on && !(await ask({ title: `Make ${name} an admin?`, body: 'They can use every admin command in game, without the password. The server picks this up within about 10 minutes.', action: 'Make admin' }))) return
    if (await attempt(() => post(`/servers/${s.id}/access/${list}`, { player: p.id, on }), list === 'admins' ? 'Saved. The server picks it up within about 10 minutes.' : 'Saved. It applies after a restart.')) reload()
  }
  return (
    <Dialog title={name} onClose={onClose}>
      <p class="mono">{p.id}</p>
      <dl class="facts">
        <div>
          <dt>Time played</dt>
          <dd>{played(p.seconds)}</dd>
        </div>
        <div>
          <dt>Visits</dt>
          <dd>{p.count}</dd>
        </div>
        {p.first && (
          <div>
            <dt>First seen</dt>
            <dd>{when(p.first)}</dd>
          </div>
        )}
      </dl>
      {may('ban') && (
        <>
          <Switch label="Whitelisted" help='Only matters while "Whitelist only" is on in Server setup.' on={has(lists?.allowed, p.id)} onChange={(on) => put('allowed', on)} />
          <Switch label="Always let in" help="Can join even when the server is full." on={has(lists?.priority, p.id)} onChange={(on) => put('priority', on)} />
          {may('owner') && <Switch label="Admin" on={has(lists?.admins, p.id)} onChange={(on) => put('admins', on)} />}
        </>
      )}
      {p.visits.length > 0 && (
        <>
          <h3>Latest visits</h3>
          <ul class="visits">
            {[...p.visits].reverse().map((v, i) => (
              <li key={v.start}>
                <span>{when(v.start)}</span>
                <span>{i === 0 && online ? 'online now' : played((Date.parse(v.end) - Date.parse(v.start)) / 1000)}</span>
              </li>
            ))}
          </ul>
        </>
      )}
      <footer>
        {may('owner') && !online && !p.banned && !p.pending && (
          <button
            onClick={async () => {
              if (!(await ask({ title: `Forget ${name}?`, body: "Their visits and time played are deleted from the manager. Their character in the game isn't touched.", action: 'Forget', danger: true }))) return
              if (await attempt(() => call('DELETE', `/servers/${s.id}/players/${p.id}`), 'Forgotten')) {
                reload()
                onClose()
              }
            }}
          >
            Forget
          </button>
        )}
        {may('ban') && (
          <button class={p.banned ? '' : 'danger'} onClick={async () => (await ban(s, p.id, name, !p.banned)) && reload()}>
            {p.banned ? 'Unban' : 'Ban'}
          </button>
        )}
      </footer>
    </Dialog>
  )
}

export function Players({ server: s }: { server: Server }) {
  const may = useMay()
  const [list, setList] = useState<Played[] | null>(null)
  const [lists, setLists] = useState<Lists | null>(null)
  const [find, setFind] = useState('')
  const [sort, setSort] = useState<keyof typeof sorts>('last')
  const [open, setOpen] = useState('')
  const load = () =>
    attempt(async () => {
      setList(await get<Played[]>(`/servers/${s.id}/players`))
      if (may('ban')) setLists(await get<Lists>(`/servers/${s.id}/access`))
    })
  const online = s.players.map((p) => p.id.toLowerCase())
  useEffect(() => void load(), [s.id, online.join(), s.status])
  if (!list) return null
  if (!list.length)
    return (
      <Empty title="Nobody has joined yet">
        <p>Everyone who joins while the manager runs is listed here, with when they played and for how long.</p>
      </Empty>
    )
  const q = find.trim().toLowerCase()
  const isOn = (p: Played) => online.includes(p.id.toLowerCase())
  const shown = list
    .filter((p) => `${p.name} ${p.id}`.toLowerCase().includes(q))
    .sort((a, b) => (sort === 'time' ? b.seconds - a.seconds : sort === 'name' ? a.name.localeCompare(b.name) : Number(isOn(b)) - Number(isOn(a)) || Date.parse(b.last ?? '0') - Date.parse(a.last ?? '0')))
  const person = list.find((p) => p.id === open)
  return (
    <Section title={`${list.length} player${list.length === 1 ? '' : 's'}`} note="Everyone who has joined while the manager was running.">
      <div class="row filters">
        <input type="search" placeholder="Find a player" aria-label="Find a player" value={find} onInput={(e) => setFind(e.currentTarget.value)} />
        <select aria-label="Sort by" value={sort} onChange={(e) => setSort(e.currentTarget.value as keyof typeof sorts)}>
          {Object.entries(sorts).map(([k, v]) => (
            <option key={k} value={k}>
              {v}
            </option>
          ))}
        </select>
      </div>
      <ul class="rows">
        {shown.slice(0, 200).map((p) => (
          <li key={p.id}>
            <span>
              <b>
                {p.name || p.id} {p.banned && <em>Banned{p.pending ? ' from the next start' : ''}</em>}
              </b>
              <small>
                {isOn(p) ? <span class="on">Online now</span> : p.last ? `Last seen ${ago(p.last)}` : 'Never seen'}
                {p.count > 0 && `, played ${played(p.seconds)} in ${p.count} visit${p.count === 1 ? '' : 's'}`}
              </small>
            </span>
            <button aria-label={`Details of ${p.name || p.id}`} onClick={() => setOpen(p.id)}>
              Details
            </button>
          </li>
        ))}
      </ul>
      {!shown.length && <p class="muted">Nobody matches "{find}".</p>}
      {shown.length > 200 && <p class="muted">Showing the first 200. Search to find someone else.</p>}
      {person && <Person server={s} person={person} online={isOn(person)} lists={lists} reload={load} onClose={() => setOpen('')} />}
    </Section>
  )
}
