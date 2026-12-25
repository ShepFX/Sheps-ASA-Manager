import { post, type Server, type Webhook } from './api'
import { attempt, Field, Icon, Secret, Section, Switch, Text } from './ui'

const events = [
  ['start', 'Server online'],
  ['stop', 'Server stopped'],
  ['crash', 'Server crashed'],
  ['update', 'Server updated'],
  ['backup', 'Backup made'],
  ['backup-failed', 'Backup failed'],
  ['join', 'Player joins'],
  ['leave', 'Player leaves'],
  ['chat', 'Game chat'],
  ['admin', 'Admin actions'],
] as const

export function Webhooks({ list, servers, onChange }: { list: Webhook[]; servers: Server[]; onChange: (w: Webhook[]) => void }) {
  const edit = (i: number, p: Partial<Webhook>) => onChange(list.map((w, n) => (n === i ? { ...w, ...p } : w)))
  const toggle = (all: string[], id: string, on: boolean) => (on ? [...all, id] : all.filter((x) => x !== id))
  const add = () => onChange([...list, { id: '', name: list.length ? `Webhook ${list.length + 1}` : 'Discord', url: '', enabled: true, events: ['start', 'stop', 'crash', 'update'], servers: [] }])
  return (
    <Section
      title="Webhooks"
      note="Tell Discord, or any other web address, when something happens. For Discord, copy the address from the channel's settings under Integrations, Webhooks."
      side={<button onClick={add}>Add a webhook</button>}
    >
      {list.map((w, i) => (
        <div key={w.id || i} class="hook">
          <div class="fields">
            <Field label="Name">
              <Text value={w.name} onChange={(name) => edit(i, { name })} />
            </Field>
            <Field label="Address">
              <Secret value={w.url} onChange={(url) => edit(i, { url })} placeholder="https://" />
            </Field>
          </div>
          <fieldset>
            <legend>Tell it about</legend>
            <div class="checks">
              {events.map(([id, name]) => (
                <Switch key={id} label={name} on={w.events.includes(id)} onChange={(on) => edit(i, { events: toggle(w.events, id, on) })} />
              ))}
            </div>
          </fieldset>
          {servers.length > 1 && (
            <fieldset>
              <legend>Servers</legend>
              <div class="checks">
                <Switch label="Every server" on={!w.servers.length} onChange={(on) => edit(i, { servers: on ? [] : servers.map((s) => s.id) })} />
                {w.servers.length > 0 &&
                  servers.map((s) => <Switch key={s.id} label={s.name} on={w.servers.includes(s.id)} onChange={(on) => edit(i, { servers: toggle(w.servers, s.id, on) })} />)}
              </div>
            </fieldset>
          )}
          <div class="row">
            <Switch label="On" on={w.enabled} onChange={(enabled) => edit(i, { enabled })} />
            <button disabled={!w.url} onClick={() => attempt(() => post('/webhooks/test', w), 'Test message sent')}>
              Send a test
            </button>
            <button class="icon" aria-label={`Remove ${w.name}`} onClick={() => onChange(list.filter((_, n) => n !== i))}>
              <Icon name="trash" />
            </button>
          </div>
        </div>
      ))}
    </Section>
  )
}
