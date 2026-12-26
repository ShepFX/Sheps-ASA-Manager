import { useEffect, useRef, useState } from 'preact/hooks'
import { get, post, type Played, type Server } from '../api'
import { useMay } from '../state'
import { ask, attempt, Icon, Section } from '../ui'
import { ban, type Lists } from './players'

const all: { id: keyof Lists; name: string; help: string }[] = [
  { id: 'admins', name: 'Admins', help: 'Get admin commands in game without typing the password. A running server checks for changes about every 10 minutes, as long as this app is open.' },
  { id: 'allowed', name: 'Whitelist', help: 'The only people who can join while "Whitelist only" is on in Server setup.' },
  { id: 'priority', name: 'Always let in', help: 'Can join even when the server is full.' },
]

export async function replaceWild(s: Server) {
  const ok = await ask({
    title: 'Replace all wild creatures?',
    body: 'Every wild creature disappears and new ones spawn over the next few minutes. Tamed creatures are safe.',
    action: 'Replace them',
  })
  if (ok) attempt(() => post(`/servers/${s.id}/console`, { command: 'DestroyWildDinos' }), 'Wild creatures are respawning')
}

export function Admin({ server: s }: { server: Server }) {
  const [msg, setMsg] = useState('')
  const [to, setTo] = useState('chat')
  const [time, setTime] = useState('08:00')
  const [id, setId] = useState('')
  const [access, setAccess] = useState<Lists | null>(null)
  const [known, setKnown] = useState<Played[]>([])
  const may = useMay()
  const lists = all.filter((l) => l.id !== 'admins' || may('owner'))
  const box = useRef<HTMLInputElement>(null)
  const off = s.status !== 'running'
  const send = (command: string, done: string) => attempt(() => post(`/servers/${s.id}/console`, { command }), done)
  const load = () =>
    attempt(async () => {
      if (!may('ban')) return
      setAccess(await get<Lists>(`/servers/${s.id}/access`))
      setKnown(await get<Played[]>(`/servers/${s.id}/players`))
    })
  useEffect(() => void load(), [s.id])
  const change = async (list: keyof Lists, player: string, on: boolean, done: string) => {
    const ok = await attempt(() => post(`/servers/${s.id}/access/${list}`, { player, on }), done)
    if (ok) await load()
    return ok
  }
  const nameOf = (pid: string) =>
    s.players.find((p) => p.id.toLowerCase() === pid.toLowerCase())?.name ?? (known.find((p) => p.id.toLowerCase() === pid.toLowerCase())?.name || undefined)
  // Someone who left can't be messaged, so the choice falls back to everyone.
  const target = to === 'chat' || to === 'screen' || s.players.some((p) => p.id === to) ? to : 'chat'
  const isAdmin = (pid: string) => access?.admins.some((a) => a.toLowerCase() === pid.toLowerCase())
  const valid = /^[A-Za-z0-9]+$/.test(id)

  return (
    <>
      {off && <div class="notice">The server isn't running, so {may('ban') ? 'only bans and the lists at the bottom can be changed' : 'most of this page is off'}.</div>}
      <Section title={s.players.length ? `${s.players.length} online` : 'Nobody is online'}>
        {s.players.length > 0 && (
          <ul class="rows people">
            {s.players.map((p) => (
              <li key={p.id}>
                <span>
                  <b>{p.name}</b>
                  <small class="mono">{p.id}</small>
                </span>
                <div class="row wrap">
                  {may('players') && (
                    <button
                      onClick={() => {
                        setTo(p.id)
                        box.current?.focus()
                      }}
                    >
                      Message
                    </button>
                  )}
                  {may('owner') && access && !isAdmin(p.id) && (
                    <button
                      onClick={async () =>
                        (await ask({
                          title: `Make ${p.name} an admin?`,
                          body: 'They can use every admin command in game, without the password. The server picks this up within about 10 minutes.',
                          action: 'Make admin',
                        })) && change('admins', p.id, true, `${p.name} was added to the admins`)
                      }
                    >
                      Make admin
                    </button>
                  )}
                  {may('players') && (
                    <button
                      onClick={async () =>
                        (await ask({ title: `Kick ${p.name}?`, body: 'They can join again straight away.', action: 'Kick' })) && send(`KickPlayer ${p.id}`, `${p.name} was kicked`)
                      }
                    >
                      Kick
                    </button>
                  )}
                  {may('ban') && (
                    <button class="danger" onClick={() => ban(s, p.id, p.name, true)}>
                      Ban
                    </button>
                  )}
                </div>
              </li>
            ))}
          </ul>
        )}
      </Section>
      {may('players') && (
        <Section title="Send a message">
          <form
            class="row wrap message"
            onSubmit={async (e) => {
              e.preventDefault()
              const text = msg.trim()
              const command = target === 'chat' ? `ServerChat ${text}` : target === 'screen' ? `Broadcast ${text}` : `ServerChatTo "${target}" ${text}`
              if (text && (await send(command, 'Message sent'))) setMsg('')
            }}
          >
            <select aria-label="Send to" disabled={off} value={target} onChange={(e) => setTo(e.currentTarget.value)}>
              <option value="chat">Everyone, in chat</option>
              <option value="screen">Everyone, across the screen</option>
              {s.players.map((p) => (
                <option key={p.id} value={p.id}>
                  Only {p.name}
                </option>
              ))}
            </select>
            <input ref={box} type="text" aria-label="Message" placeholder="Message" disabled={off} value={msg} onInput={(e) => setMsg(e.currentTarget.value)} />
            <button class="primary" disabled={off}>
              Send
            </button>
          </form>
        </Section>
      )}
      {may('world') && (
        <Section title="World">
          <div class="row wrap world">
            <button disabled={off} onClick={() => send('SaveWorld', 'World saved')}>
              Save now
            </button>
            <button disabled={off} onClick={() => replaceWild(s)}>
              Replace wild creatures
            </button>
            <form
              class="row"
              onSubmit={(e) => {
                e.preventDefault()
                if (time) send(`SetTimeOfDay ${time}`, `The time is now ${time}`)
              }}
            >
              <input type="time" aria-label="Time of day in game" disabled={off} value={time} onInput={(e) => setTime(e.currentTarget.value)} />
              <button disabled={off}>Set time of day</button>
            </form>
          </div>
        </Section>
      )}
      {may('ban') && (
        <Section title="Access" note="Bans work straight away. The whitelist and always let in apply after a restart.">
          <div class="row wrap">
            <input type="text" class="mono" aria-label="Player ID" placeholder="Player ID, 0002abc..." value={id} onInput={(e) => setId(e.currentTarget.value.trim())} />
            {lists.map((l) => (
              <button
                key={l.id}
                disabled={!valid}
                onClick={async () => {
                  if (await change(l.id, id, true, `Added to ${l.name}`)) setId('')
                }}
              >
                {l.id === 'admins' ? 'Make admin' : l.id === 'allowed' ? 'Whitelist' : 'Always let in'}
              </button>
            ))}
            <button disabled={!valid} onClick={async () => (await ban(s, id, nameOf(id) ?? id, true)) && setId('')}>
              Ban
            </button>
            <button disabled={!valid} onClick={async () => (await ban(s, id, nameOf(id) ?? id, false)) && setId('')}>
              Unban
            </button>
          </div>
          <div class="access">
            {lists.map((l) => (
              <div key={l.id}>
                <h3>{l.name}</h3>
                <p class="help">{l.help}</p>
                <ul>
                  {access?.[l.id].map((pid) => (
                    <li key={pid}>
                      <span>
                        {nameOf(pid) && <b>{nameOf(pid)}</b>}
                        <small class="mono">{pid}</small>
                      </span>
                      <button class="icon" aria-label={`Remove ${nameOf(pid) ?? pid} from ${l.name}`} onClick={() => change(l.id, pid, false, `Removed from ${l.name}`)}>
                        <Icon name="trash" />
                      </button>
                    </li>
                  ))}
                  {access && !access[l.id].length && <li class="muted">Nobody yet</li>}
                </ul>
              </div>
            ))}
          </div>
        </Section>
      )}
    </>
  )
}
