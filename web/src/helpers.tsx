import { useEffect, useState } from 'preact/hooks'
import { call, get, post, type Helper } from './api'
import { useApp } from './state'
import { ask, attempt, Dialog, Field, Secret, Section, Switch, Text } from './ui'

const rights = [
  ['power', 'Start, stop and restart', ''],
  ['players', 'Message and kick players', 'They also see who has played and when.'],
  ['ban', 'Ban and whitelist players', 'They also see who has played and when.'],
  ['world', 'Look after the world', 'Save it, set the time of day and replace wild creatures.'],
] as const

function Edit({ helper, onClose, onDone }: { helper: Helper; onClose: () => void; onDone: () => void }) {
  const servers = useApp().servers ?? []
  const [h, setH] = useState(helper)
  const [password, setPassword] = useState('')
  const flip = (list: string[], id: string, on: boolean) => (on ? [...list, id] : list.filter((x) => x !== id))
  return (
    <Dialog title={helper.id ? `Change ${helper.name}` : 'Add a helper'} onClose={onClose}>
      <form
        onSubmit={async (e) => {
          e.preventDefault()
          if (await attempt(() => post('/helpers', { ...h, password }), 'Helper saved')) {
            onDone()
            onClose()
          }
        }}
      >
        <Field label="Name" help="They sign in with this name.">
          <Text value={h.name} maxLength={40} required onChange={(name) => setH({ ...h, name })} />
        </Field>
        <Field label={helper.id ? 'New password' : 'Password'} help={helper.id ? 'Leave this empty to keep the current one.' : 'At least 8 characters. Pick a new one, not your own.'}>
          <Secret value={password} onChange={setPassword} />
        </Field>
        <fieldset>
          <legend>They can</legend>
          {rights.map(([id, name, help]) => (
            <Switch key={id} label={name} help={help || undefined} on={h.can.includes(id)} onChange={(on) => setH({ ...h, can: flip(h.can, id, on) })} />
          ))}
        </fieldset>
        {servers.length > 1 && (
          <fieldset>
            <legend>Servers</legend>
            <Switch label="Every server" on={!h.servers.length} onChange={(on) => setH({ ...h, servers: on ? [] : servers.map((s) => s.id) })} />
            {h.servers.length > 0 && servers.map((s) => <Switch key={s.id} label={s.name} on={h.servers.includes(s.id)} disabled={h.servers.length === 1 && h.servers[0] === s.id} onChange={(on) => setH({ ...h, servers: flip(h.servers, s.id, on) })} />)}
          </fieldset>
        )}
        <footer>
          <button type="button" onClick={onClose}>
            Cancel
          </button>
          <button class="primary">Save</button>
        </footer>
      </form>
    </Dialog>
  )
}

export function Helpers({ hasPassword }: { hasPassword: boolean }) {
  const servers = useApp().servers ?? []
  const [list, setList] = useState<Helper[]>([])
  const [edit, setEdit] = useState<Helper | null>(null)
  const load = () => attempt(async () => setList(await get<Helper[]>('/helpers')))
  useEffect(() => void load(), [])
  const about = (h: Helper) => {
    const can = rights.filter(([id]) => h.can.includes(id)).map(([, name]) => name.toLowerCase())
    const where = h.servers.length ? h.servers.map((id) => servers.find((s) => s.id === id)?.name).filter(Boolean).join(', ') : 'every server'
    return `${can.length ? `Can ${can.join('; ')}` : 'Can only look'}. Sees ${where || 'no servers'}.`
  }
  return (
    <Section
      title="Helpers"
      note={`Let friends help run your servers with a login of their own. They never see your passwords, settings, console or files.${hasPassword ? '' : ' Set a password for yourself first.'}`}
      side={
        <button disabled={!hasPassword} onClick={() => setEdit({ id: '', name: '', can: ['power', 'players'], servers: [] })}>
          Add a helper
        </button>
      }
    >
      {list.length > 0 && (
        <ul class="rows">
          {list.map((h) => (
            <li key={h.id}>
              <span>
                <b>{h.name}</b>
                <small>{about(h)}</small>
              </span>
              <button onClick={() => setEdit(h)}>Change</button>
              <button
                class="danger"
                onClick={async () => {
                  if (await ask({ title: `Remove ${h.name}?`, body: 'They are signed out and can no longer sign in.', action: 'Remove', danger: true })) (await attempt(() => call('DELETE', `/helpers/${h.id}`), 'Helper removed')) && load()
                }}
              >
                Remove
              </button>
            </li>
          ))}
        </ul>
      )}
      {edit && <Edit helper={edit} onClose={() => setEdit(null)} onDone={load} />}
    </Section>
  )
}
