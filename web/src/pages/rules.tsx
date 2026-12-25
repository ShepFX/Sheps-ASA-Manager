import { useEffect, useMemo, useState } from 'preact/hooks'
import { act, get, put, type Entry, type Server } from '../api'
import { groups, sectionOf, statColumns, statDefault, stats, type Rule } from '../rules'
import { CopyDialog, Setups } from '../setups'
import { useApp } from '../state'
import { ask, attempt, same, SaveBar, Section, toast } from '../ui'

type File = 'gus' | 'game'
type Values = Record<string, string>
const slot = (file: string, section: string, key: string) => `${file}|${section}|${key}`.toLowerCase()
const ruleSlot = (r: Rule) => slot(r.file, sectionOf(r), r.key)
const files: Record<File, string> = { gus: 'GameUserSettings.ini', game: 'Game.ini' }

function RuleRow({ rule: r, value, onChange }: { rule: Rule; value: string | undefined; onChange: (v: string | undefined) => void }) {
  const v = value ?? r.def
  const on = v.toLowerCase() === 'true' || v === '1'
  const changed = value !== undefined && (r.type === 'bool' ? on !== (r.def === 'True') : r.type === 'text' ? v !== '' : Number(v) !== Number(r.def))
  const id = 'rule-' + r.key
  return (
    <li class={changed ? 'rule changed' : 'rule'}>
      <label for={id}>
        {r.label}
        <span class="help">{r.help}</span>
      </label>
      <div class="control">
        {changed && (
          <button class="reset" title={`Back to ${r.def || 'empty'}`} onClick={() => onChange(undefined)}>
            Reset
          </button>
        )}
        {r.type === 'bool' && <input id={id} type="checkbox" role="switch" checked={on} onChange={(e) => onChange(e.currentTarget.checked ? 'True' : 'False')} />}
        {r.type === 'num' && (
          <>
            <input type="range" tabIndex={-1} aria-hidden="true" min={0} max={r.max} step={r.max! <= 1 ? 0.05 : r.max! <= 10 ? 0.1 : r.max! <= 100 ? 0.5 : 5} value={v} onInput={(e) => onChange(e.currentTarget.value)} />
            <input id={id} type="number" min={0} step="any" value={v} onInput={(e) => onChange(e.currentTarget.value === '' ? undefined : e.currentTarget.value)} />
          </>
        )}
        {r.type === 'int' && <input id={id} type="number" min={0} step={1} class="long" value={v} onInput={(e) => onChange(e.currentTarget.value === '' ? undefined : e.currentTarget.value)} />}
        {r.type === 'text' && <input id={id} type="text" value={v} onInput={(e) => onChange(e.currentTarget.value || undefined)} />}
      </div>
    </li>
  )
}

function Raw({ server: s, file, onSaved }: { server: Server; file: File; onSaved: () => void }) {
  const [saved, setSaved] = useState<string | null>(null)
  const [text, setText] = useState('')
  const load = () => attempt(async () => {
    const t = (await get<{ text: string }>(`/servers/${s.id}/ini/${file}`)).text
    setSaved(t)
    setText(t)
  })
  useEffect(() => void load(), [file])
  if (saved === null) return null
  return (
    <>
      <p class="muted">Names, passwords, ports and player slots come from Server setup and are filled in when the server starts.</p>
      <textarea class="raw" spellcheck={false} aria-label={files[file]} value={text} onInput={(e) => setText(e.currentTarget.value)} />
      <SaveBar
        show={text !== saved}
        onReset={() => setText(saved)}
        onSave={async () => {
          if (await attempt(() => put(`/servers/${s.id}/ini/${file}`, { text }), 'File saved')) {
            await load()
            onSaved()
          }
        }}
      />
    </>
  )
}

export function Rules({ server: s }: { server: Server }) {
  const [saved, setSaved] = useState<Values | null>(null)
  const [edits, setEdits] = useState<Record<string, string | undefined>>({})
  const [view, setView] = useState('Basics')
  const [find, setFind] = useState('')
  const [copying, setCopying] = useState(false)
  const others = (useApp().servers ?? []).length > 1

  const load = () =>
    attempt(async () => {
      const all: Values = {}
      for (const f of ['gus', 'game'] as const)
        for (const e of (await get<{ entries: Entry[] }>(`/servers/${s.id}/ini/${f}`)).entries) all[slot(f, e.section, e.key)] = e.value
      setSaved(all)
      setEdits({})
    })
  useEffect(() => void load(), [s.id])

  const found = useMemo(() => {
    const q = find.trim().toLowerCase()
    if (!q) return null
    return groups
      .map((g) => ({ name: g.name, rules: g.rules.filter((r) => `${r.label} ${r.help} ${r.key} ${g.name}`.toLowerCase().includes(q)) }))
      .filter((g) => g.rules.length)
  }, [find])

  if (!saved) return null
  const value = (k: string) => (k in edits ? edits[k] : saved[k])
  const change = (k: string, v: string | undefined) => {
    const next = { ...edits, [k]: v }
    if (v === saved[k]) delete next[k]
    setEdits(next)
  }

  const fill = (changes: [Rule, string | undefined][]) => {
    const next = { ...edits }
    for (const [r, v] of changes) {
      const k = ruleSlot(r)
      if (v === saved[k] || (saved[k] === undefined && v === r.def)) delete next[k]
      else next[k] = v
    }
    setEdits(next)
    toast(same(next, {}) ? 'Your settings already match this setup' : 'Filled in. Look it over, then save.')
  }

  const save = async () => {
    const where = new Map<string, { file: File; section: string; key: string }>()
    for (const g of groups) for (const r of g.rules) where.set(ruleSlot(r), { file: r.file, section: sectionOf(r), key: r.key })
    for (const c of statColumns)
      stats.forEach((_, i) => {
        const key = `PerLevelStatsMultiplier_${c.id}[${i}]`
        where.set(slot('game', sectionOf({ file: 'game' }), key), { file: 'game', section: sectionOf({ file: 'game' }), key })
      })
    const ok = await attempt(async () => {
      for (const f of ['gus', 'game'] as const) {
        const mine = Object.entries(edits).filter(([k]) => where.get(k)?.file === f)
        const entry = ([k, v]: [string, string | undefined]) => ({ section: where.get(k)!.section, key: where.get(k)!.key, value: v ?? '' })
        if (mine.length)
          await put(`/servers/${s.id}/ini/${f}`, {
            set: mine.filter(([, v]) => v !== undefined).map(entry),
            delete: mine.filter(([, v]) => v === undefined).map(entry),
          })
      }
    }, 'Settings saved')
    if (ok) await load()
  }

  const list = (rules: Rule[]) => (
    <ul class="rules">
      {rules.map((r) => (
        <RuleRow key={r.file + r.key} rule={r} value={value(ruleSlot(r))} onChange={(v) => change(ruleSlot(r), v)} />
      ))}
    </ul>
  )
  const n = Object.keys(edits).length
  const raw = view === 'gus' || view === 'game'

  return (
    <div class="split">
      <nav class="side" aria-label="Setting groups">
        <input type="search" placeholder="Find a setting" aria-label="Find a setting" value={find} disabled={raw} onInput={(e) => setFind(e.currentTarget.value)} />
        {[['setups', 'Ready-made setups'], ...groups.map((g) => [g.name, g.name]), ['stats', 'Stats per level'], ['gus', files.gus], ['game', files.game]].map(([id, name]) => (
          <button key={id} aria-current={!found && view === id ? 'page' : undefined} disabled={n > 0 && (id === 'gus' || id === 'game')} title={n > 0 && (id === 'gus' || id === 'game') ? 'Save or discard your changes first' : undefined} onClick={() => (setFind(''), setView(id))}>
            {name}
          </button>
        ))}
        {others && (
          <button class="import" disabled={n > 0} title={n > 0 ? 'Save or discard your changes first' : undefined} onClick={() => setCopying(true)}>
            Copy to other servers
          </button>
        )}
        <button
          class="import"
          onClick={async () => {
            const ok = await ask({
              title: "Copy settings from the game's folder?",
              body: "Use this after another tool has edited the game's own INI files. It replaces the settings kept here.",
              action: 'Copy settings',
              danger: true,
            })
            if (ok && (await attempt(() => act(s.id, 'import'), 'Settings copied'))) load()
          }}
        >
          Import from game folder
        </button>
      </nav>
      <div>
        {found ? (
          found.length ? (
            found.map((g) => (
              <Section key={g.name} title={g.name}>
                {list(g.rules)}
              </Section>
            ))
          ) : (
            <p class="muted">No setting matches "{find}". You can add any other setting in the INI files.</p>
          )
        ) : raw ? (
          <Section title={files[view as File]}>
            <Raw server={s} file={view as File} onSaved={load} />
          </Section>
        ) : view === 'setups' ? (
          <Setups server={s} unsaved={n > 0} onPick={fill} />
        ) : view === 'stats' ? (
          <Section title="Stats per level" note="How much each level adds, compared with the normal game.">
            <div class="scroll">
              <table class="stats">
                <thead>
                  <tr>
                    <th>Stat</th>
                    {statColumns.map((c) => (
                      <th key={c.id}>{c.name}</th>
                    ))}
                  </tr>
                </thead>
                <tbody>
                  {stats.map((name, i) => (
                    <tr key={name}>
                      <th>{name}</th>
                      {statColumns.map((c) => {
                        const k = slot('game', sectionOf({ file: 'game' }), `PerLevelStatsMultiplier_${c.id}[${i}]`)
                        return (
                          <td key={c.id}>
                            <input type="number" min={0} step="any" aria-label={`${name}, ${c.name}`} placeholder={statDefault(c.id, i)} value={value(k) ?? ''} onInput={(e) => change(k, e.currentTarget.value || undefined)} />
                          </td>
                        )
                      })}
                    </tr>
                  ))}
                </tbody>
              </table>
            </div>
          </Section>
        ) : (
          <Section title={view}>{list(groups.find((g) => g.name === view)!.rules)}</Section>
        )}
        {copying && <CopyDialog server={s} onClose={() => setCopying(false)} />}
        {!raw && <SaveBar show={n > 0} note={`${n} unsaved change${n > 1 ? 's' : ''}`} onReset={() => setEdits({})} onSave={save} />}
      </div>
    </div>
  )
}
