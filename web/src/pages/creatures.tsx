import { useEffect, useRef, useState } from 'preact/hooks'
import { post, put, type Server, type Spawn } from '../api'
import { mapOf } from '../catalog'
import { areas, creatures, suggested, type Creature } from '../creatures'
import { ask, attempt, Empty, same, SaveBar, Section, Switch } from '../ui'

const rarities = { rare: 'Rare', normal: 'Normal', common: 'Common' }

export function Creatures({ server: s }: { server: Server }) {
  const saved = s.spawns ?? []
  const [list, setList] = useState<Spawn[]>(saved)
  const base = useRef(saved)
  useEffect(() => {
    if (same(list, base.current)) setList(saved)
    base.current = saved
  }, [JSON.stringify(saved)])

  const here = areas[s.map]
  const map = mapOf(s.map).name
  const wipe = async () => {
    const ok = await ask({ title: 'Replace all wild creatures?', body: 'Every wild creature disappears and new ones spawn over the next few minutes. Tamed creatures are safe.', action: 'Replace them' })
    if (ok) attempt(() => post(`/servers/${s.id}/console`, { command: 'DestroyWildDinos' }), 'Wild creatures are respawning')
  }
  const wipeButton = (
    <button disabled={s.status !== 'running'} title={s.status === 'running' ? undefined : 'The server must be running'} onClick={wipe}>
      Replace wild creatures
    </button>
  )
  if (!here)
    return (
      <Empty title={`Not available for ${map} yet`}>
        <p>The manager doesn't know this map's spawn areas. You can still add spawn entries by hand in Game.ini, under Game settings.</p>
        {wipeButton}
      </Empty>
    )

  const get = (c: Creature) => list.find((x) => x.map === s.map && x.creature === c.id)
  const others = (c?: Creature) => list.filter((x) => x.map !== s.map || (c && x.creature !== c.id))
  const set = (c: Creature, v: Spawn | null) => setList(v ? (get(c) ? list.map((x) => (x.map === s.map && x.creature === c.id ? v : x)) : [...list, v]) : others(c))
  const fresh = (c: Creature): Spawn => ({ map: s.map, creature: c.id, areas: suggested(c, s.map), rarity: c.danger ? 'rare' : 'normal' })
  const visitors = creatures.filter((c) => c.from !== s.map)
  const chosen = visitors.filter(get).length
  const origins = [...new Set(visitors.map((c) => c.from))]

  return (
    <>
      <Section
        title={`Add creatures to ${map}`}
        note="Creatures best known from other maps can spawn in the wild here. They appear after a restart and once the wild creatures have been replaced."
        side={wipeButton}
      >
        <div class="notice">ARK doesn't say which creatures load on every map. Add a few, then check in game before you rely on them.</div>
        <div class="row wrap">
          <button disabled={chosen === visitors.length} onClick={() => setList([...others(), ...visitors.map((c) => get(c) ?? fresh(c))])}>
            Add every creature
          </button>
          <button disabled={!chosen} onClick={() => setList(others())}>
            Clear all
          </button>
          <span class="muted">
            {chosen} of {visitors.length} added
          </span>
        </div>
      </Section>
      {origins.map((from) => (
        <Section key={from} title={`From ${mapOf(from).name}`}>
          <ul class="rows creatures">
            {visitors
              .filter((c) => c.from === from)
              .map((c) => {
                const v = get(c)
                return (
                  <li key={c.id}>
                    <Switch label={c.name} help={c.danger ? 'Dangerous' : undefined} on={!!v} onChange={(on) => set(c, on ? fresh(c) : null)} />
                    {v && (
                      <>
                        <div class="days" role="group" aria-label={`Areas for ${c.name}`}>
                          {here.map((a) => {
                            const on = v.areas.includes(a.id)
                            return (
                              <button
                                key={a.id}
                                aria-pressed={on}
                                onClick={() => {
                                  const next = on ? v.areas.filter((x) => x !== a.id) : [...v.areas, a.id]
                                  if (next.length) set(c, { ...v, areas: next })
                                }}
                              >
                                {a.name}
                              </button>
                            )
                          })}
                        </div>
                        <select aria-label={`How common ${c.name} is`} value={v.rarity} onChange={(e) => set(c, { ...v, rarity: e.currentTarget.value as Spawn['rarity'] })}>
                          {Object.entries(rarities).map(([k, name]) => (
                            <option key={k} value={k}>
                              {name}
                            </option>
                          ))}
                        </select>
                      </>
                    )}
                  </li>
                )
              })}
          </ul>
        </Section>
      ))}
      <SaveBar show={!same(list, saved)} onReset={() => setList(saved)} onSave={() => attempt(() => put(`/servers/${s.id}`, { spawns: list }), 'Creatures saved')} />
    </>
  )
}
