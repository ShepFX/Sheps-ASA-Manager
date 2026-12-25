import { useEffect, useRef, useState } from 'preact/hooks'
import { put, type Boost, type Schedule, type Server } from '../api'
import { attempt, Field, Icon, Num, same, SaveBar, Section, Switch, Text } from '../ui'

const actions: Record<string, string> = {
  restart: 'Restart',
  update: 'Update the game and restart',
  wipe: 'Replace all wild creatures',
  backup: 'Back up the world',
  broadcast: 'Send a chat message',
  command: 'Run a command',
  start: 'Start the server',
  stop: 'Stop the server',
}
const rates: Record<string, string> = {
  XPMultiplier: 'Experience',
  HarvestAmountMultiplier: 'Harvest',
  TamingSpeedMultiplier: 'Taming',
  BabyMatureSpeedMultiplier: 'Maturing',
  EggHatchSpeedMultiplier: 'Hatching',
  BabyImprintAmountMultiplier: 'Imprinting',
  CropGrowthSpeedMultiplier: 'Crops',
}
const days = ['Sun', 'Mon', 'Tue', 'Wed', 'Thu', 'Fri', 'Sat']

function Boosts({ list, setList }: { list: Boost[]; setList: (b: Boost[]) => void }) {
  const edit = (i: number, p: Partial<Boost>) => setList(list.map((b, n) => (n === i ? { ...b, ...p } : b)))
  const when = (b: Boost, i: number, d: 'startDay' | 'endDay', t: 'startTime' | 'endTime') => (
    <span class="row">
      <select aria-label="Day" value={b[d]} onChange={(e) => edit(i, { [d]: Number(e.currentTarget.value) })}>
        {days.map((name, n) => (
          <option key={n} value={n}>
            {name}
          </option>
        ))}
      </select>
      <input type="time" aria-label="Time" value={b[t]} onInput={(e) => edit(i, { [t]: e.currentTarget.value })} />
    </span>
  )
  return (
    <Section title="Boosted rates" note="Multiplies your normal rates during part of the week. They switch on and off while the server runs. The first boost you add needs one restart.">
      <ul class="tasks">
        {list.map((b, i) => (
          <li key={b.id || i} class={b.enabled ? '' : 'off'}>
            <div class="fields">
              <Field label="From">{when(b, i, 'startDay', 'startTime')}</Field>
              <Field label="Until">{when(b, i, 'endDay', 'endTime')}</Field>
            </div>
            <div class="boosts">
              {Object.entries(rates).map(([k, name]) => (
                <label key={k}>
                  <span>{name}</span>
                  <input
                    type="number"
                    min={0}
                    step="any"
                    placeholder="1"
                    value={b.rates[k] ?? ''}
                    onInput={(e) => {
                      const { [k]: _, ...rest } = b.rates
                      const v = e.currentTarget.valueAsNumber
                      edit(i, { rates: v > 0 ? { ...rest, [k]: v } : rest })
                    }}
                  />
                </label>
              ))}
              <Switch label="On" on={b.enabled} onChange={(enabled) => edit(i, { enabled })} />
              <button class="icon" aria-label="Remove boost" onClick={() => setList(list.filter((_, n) => n !== i))}>
                <Icon name="trash" />
              </button>
            </div>
          </li>
        ))}
      </ul>
      <button onClick={() => setList([...list, { id: '', enabled: true, startDay: 5, startTime: '18:00', endDay: 0, endTime: '23:00', rates: { XPMultiplier: 2, HarvestAmountMultiplier: 2, TamingSpeedMultiplier: 2 } }])}>Add a weekend boost</button>
    </Section>
  )
}

export function Tasks({ server: s }: { server: Server }) {
  const saved = s.schedules ?? []
  const savedBoosts = s.boosts ?? []
  const [list, setList] = useState(saved)
  const [boosts, setBoosts] = useState(savedBoosts)
  const base = useRef([saved, savedBoosts] as const)
  useEffect(() => {
    if (same([list, boosts], base.current)) {
      setList(saved)
      setBoosts(savedBoosts)
    }
    base.current = [saved, savedBoosts]
  }, [JSON.stringify([saved, savedBoosts])])
  const edit = (i: number, p: Partial<Schedule>) => setList(list.map((t, n) => (n === i ? { ...t, ...p } : t)))
  const add = (p: Partial<Schedule>) =>
    setList([...list, { id: '', enabled: true, action: 'restart', days: [], time: '05:00', everyHours: 0, text: '', warnMinutes: 10, ...p }])
  return (
    <>
    <Section title="Tasks" note="Times are in the server machine's own time zone. A task is skipped if the server is busy with something else.">
      {!list.length && (
        <p class="muted">Nothing is scheduled. A nightly restart and a backup every few hours suit most servers.</p>
      )}
      <ul class="tasks">
        {list.map((t, i) => (
          <li key={t.id || i} class={t.enabled ? '' : 'off'}>
            <div class="fields">
              <Field label="Do this">
                <select value={t.action} onChange={(e) => edit(i, { action: e.currentTarget.value })}>
                  {Object.entries(actions).map(([k, v]) => (
                    <option key={k} value={k}>
                      {v}
                    </option>
                  ))}
                </select>
              </Field>
              <Field label="When">
                <span class="row">
                  <select aria-label="Repeat" value={t.everyHours ? 'hours' : 'time'} onChange={(e) => edit(i, { everyHours: e.currentTarget.value === 'hours' ? 6 : 0 })}>
                    <option value="time">At</option>
                    <option value="hours">Every</option>
                  </select>
                  {t.everyHours ? (
                    <>
                      <Num aria-label="Hours" value={t.everyHours} min={1} max={168} onChange={(v) => edit(i, { everyHours: Math.max(1, v) })} /> hours
                    </>
                  ) : (
                    <input type="time" aria-label="Time" value={t.time} onInput={(e) => edit(i, { time: e.currentTarget.value })} />
                  )}
                </span>
              </Field>
              {['restart', 'update', 'stop'].includes(t.action) && (
                <Field label="Minutes of warning">
                  <Num value={t.warnMinutes} min={0} max={120} onChange={(v) => edit(i, { warnMinutes: v })} />
                </Field>
              )}
              {['broadcast', 'command'].includes(t.action) && (
                <Field label={t.action === 'command' ? 'Command' : 'Message'} wide>
                  <Text value={t.text} onChange={(v) => edit(i, { text: v })} />
                </Field>
              )}
            </div>
            <div class="days" role="group" aria-label="Days">
              {days.map((d, n) => {
                const every = !(t.days ?? []).length
                const on = every || t.days.includes(n)
                return (
                  <button
                    key={d}
                    aria-pressed={on}
                    onClick={() => {
                      const now = every ? [0, 1, 2, 3, 4, 5, 6] : t.days
                      const next = on ? now.filter((x) => x !== n) : [...now, n].sort()
                      if (next.length) edit(i, { days: next.length === 7 ? [] : next })
                    }}
                  >
                    {d}
                  </button>
                )
              })}
              <Switch label="On" on={t.enabled} onChange={(enabled) => edit(i, { enabled })} />
              <button class="icon" aria-label="Remove task" onClick={() => setList(list.filter((_, n) => n !== i))}>
                <Icon name="trash" />
              </button>
            </div>
          </li>
        ))}
      </ul>
      <div class="row wrap">
        <button onClick={() => add({})}>Add a task</button>
        {!list.length && <button onClick={() => setList([{ id: '', enabled: true, action: 'update', days: [], time: '05:00', everyHours: 0, text: '', warnMinutes: 15 }, { id: '', enabled: true, action: 'backup', days: [], time: '', everyHours: 6, text: '', warnMinutes: 0 }])}>Use the suggested schedule</button>}
      </div>
    </Section>
    <Boosts list={boosts} setList={setBoosts} />
    <SaveBar
      show={!same([list, boosts], [saved, savedBoosts])}
      onReset={() => (setList(saved), setBoosts(savedBoosts))}
      onSave={async () => {
        // The server fills in IDs, so take its version once it is saved.
        const before = [list, boosts] as const
        if (await attempt(() => put(`/servers/${s.id}`, { schedules: list, boosts }), 'Schedule saved')) base.current = before
      }}
    />
    </>
  )
}
