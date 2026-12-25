import { useState } from 'preact/hooks'
import { post, put, type Server } from './api'
import { presets, presetKeys, standard, weekendBoost, type Preset } from './presets'
import { groups, type Rule } from './rules'
import { useApp } from './state'
import { ask, attempt, Dialog, go, Section, Switch } from './ui'

const all = new Map(groups.flatMap((g) => g.rules.map((r) => [r.key, r] as const)))
const show = (r: Rule, v: string) => (r.type === 'bool' ? (v === 'True' ? 'on' : 'off') : v)

/** Fills in a ready-made setup. Nothing is saved until the user presses Save. */
export function Setups({ server: s, unsaved, onPick }: { server: Server; unsaved: boolean; onPick: (changes: [Rule, string | undefined][]) => void }) {
  const [open, setOpen] = useState('')
  const pick = (p: Preset) => {
    const keys = p === standard ? presetKeys : Object.keys(p.set)
    onPick(keys.map((k) => [all.get(k)!, p.set[k]]))
  }
  return (
    <Section title="Ready-made setups" note="Pick a starting point. Its settings are filled in for you to look over, and nothing changes until you save.">
      <ul class="rows setups">
        {[...presets, standard].map((p) => (
          <li key={p.id}>
            <span>
              <b>{p.name}</b>
              <small>{p.about}</small>
              {p !== standard && (
                <button class="copy" aria-expanded={open === p.id} onClick={() => setOpen(open === p.id ? '' : p.id)}>
                  {open === p.id ? 'Hide the settings' : `See its ${Object.keys(p.set).length} settings`}
                </button>
              )}
              {open === p.id && <small>{Object.entries(p.set).map(([k, v]) => `${all.get(k)!.label}: ${show(all.get(k)!, v)}`).join(', ')}</small>}
            </span>
            <button onClick={() => pick(p)}>Use</button>
          </li>
        ))}
        <li>
          <span>
            <b>Boosted weekend</b>
            <small>Doubles experience, gathering, taming and breeding speed from Friday 18:00 to Sunday 23:00 every week, on top of your own rates.</small>
          </span>
          <button
            disabled={unsaved}
            title={unsaved ? 'Save or discard your changes first' : undefined}
            onClick={async () => {
              if (s.boosts?.length && !(await ask({ title: 'Add another boost?', body: 'This server already has boosted rates. When two overlap, the higher rate counts.', action: 'Add it' }))) return
              if (await attempt(() => put(`/servers/${s.id}`, { boosts: [...(s.boosts ?? []), weekendBoost] }), 'Boosted weekend added to the schedule')) go(`/server/${s.id}/tasks`)
            }}
          >
            Add
          </button>
        </li>
      </ul>
    </Section>
  )
}

const parts = [
  ['rules', 'Game settings', 'Everything on this page, including both INI files.'],
  ['mods', 'Mods', 'The list and its order.'],
  ['creatures', 'Creatures from other maps', ''],
  ['schedule', 'Schedule and boosted rates', ''],
  ['access', 'Admins and whitelist', 'Added to the people already on those lists.'],
] as const

export function CopyDialog({ server: s, onClose }: { server: Server; onClose: () => void }) {
  const others = (useApp().servers ?? []).filter((o) => o.id !== s.id)
  const [what, setWhat] = useState<string[]>(['rules'])
  const [to, setTo] = useState<string[]>(others.length === 1 ? [others[0].id] : [])
  const flip = (list: string[], id: string, on: boolean) => (on ? [...list, id] : list.filter((x) => x !== id))
  return (
    <Dialog title={`Copy from ${s.name}`} onClose={onClose}>
      <fieldset>
        <legend>What to copy</legend>
        {parts.map(([id, name, help]) => (
          <Switch key={id} label={name} help={help || undefined} on={what.includes(id)} onChange={(on) => setWhat(flip(what, id, on))} />
        ))}
      </fieldset>
      <fieldset>
        <legend>Copy to</legend>
        {others.map((o) => (
          <Switch key={o.id} label={o.name} on={to.includes(o.id)} onChange={(on) => setTo(flip(to, o.id, on))} />
        ))}
      </fieldset>
      <p>This replaces what those servers have now, except admins and the whitelist. Names, passwords and ports are never copied. Running servers change after a restart.</p>
      <footer>
        <button onClick={onClose}>Cancel</button>
        <button class="primary" disabled={!what.length || !to.length} onClick={async () => (await attempt(() => post(`/servers/${s.id}/copy`, { to, parts: what }), 'Copied')) && onClose()}>
          Copy
        </button>
      </footer>
    </Dialog>
  )
}
