import { useState } from 'preact/hooks'
import { post, type Server } from '../api'
import { ask, attempt, Empty, Section } from '../ui'

export function Players({ server: s }: { server: Server }) {
  const [msg, setMsg] = useState('')
  const [id, setId] = useState('')
  const ready = s.status === 'running'
  const send = (command: string, done: string) => attempt(() => post(`/servers/${s.id}/console`, { command }), done)
  if (!ready)
    return (
      <Empty title="The server isn't running">
        <p>Start it to see who is online, send messages and manage access.</p>
      </Empty>
    )
  return (
    <>
      <Section title={s.players.length ? `${s.players.length} online` : 'Nobody is online'}>
        {s.players.length > 0 && (
          <ul class="rows">
            {s.players.map((p) => (
              <li key={p.id}>
                <span>
                  <b>{p.name}</b>
                  <small class="mono">{p.id}</small>
                </span>
                <button onClick={async () => (await ask({ title: `Kick ${p.name}?`, body: 'They can join again straight away.', action: 'Kick' })) && send(`KickPlayer ${p.id}`, `${p.name} was kicked`)}>Kick</button>
                <button
                  class="danger"
                  onClick={async () =>
                    (await ask({ title: `Ban ${p.name}?`, body: 'They stay banned until you unban their ID.', action: 'Ban', danger: true })) && send(`BanPlayer ${p.id}`, `${p.name} was banned`)
                  }
                >
                  Ban
                </button>
              </li>
            ))}
          </ul>
        )}
      </Section>
      <Section title="Message everyone">
        <form
          class="row"
          onSubmit={async (e) => {
            e.preventDefault()
            if (msg.trim() && (await send(`ServerChat ${msg.trim()}`, 'Message sent'))) setMsg('')
          }}
        >
          <input type="text" aria-label="Message" placeholder="Appears in the game chat" value={msg} onInput={(e) => setMsg(e.currentTarget.value)} />
          <button class="primary">Send</button>
        </form>
      </Section>
      <Section title="Manage by player ID" note="For players who aren't online right now. Whitelisting matters when the server is set to whitelist only.">
        <div class="row wrap">
          <input type="text" class="mono" aria-label="Player ID" placeholder="0002abc..." value={id} onInput={(e) => setId(e.currentTarget.value.trim())} />
          {([['UnbanPlayer', 'Unban'], ['BanPlayer', 'Ban'], ['AllowPlayerToJoinNoCheck', 'Whitelist'], ['DisallowPlayerToJoinNoCheck', 'Remove from whitelist']] as const).map(([c, name]) => (
            <button key={c} disabled={!/^\w+$/.test(id)} onClick={() => send(`${c} ${id}`, 'Sent')}>
              {name}
            </button>
          ))}
        </div>
      </Section>
    </>
  )
}
