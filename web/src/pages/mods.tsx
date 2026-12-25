import { useEffect, useRef, useState } from 'preact/hooks'
import { get, post, put, type CFMod, type Mod, type Server } from '../api'
import { ago, attempt, bytes, Dialog, Empty, Icon, Link, same, SaveBar, Section, Switch, toast } from '../ui'

const compact = new Intl.NumberFormat('en', { notation: 'compact', maximumFractionDigits: 1 })

function Details({ mod, added, onToggle, onClose }: { mod: CFMod; added: boolean; onToggle: () => void; onClose: () => void }) {
  const [text, setText] = useState('')
  useEffect(() => {
    get<string>(`/mods/${mod.id}/description`).then(setText, () => setText(mod.summary))
  }, [mod.id])
  return (
    <Dialog title={mod.name} onClose={onClose} wide>
      <p class="muted">
        By {mod.author}. {compact.format(mod.downloads)} downloads, updated {ago(mod.updated)}
        {mod.size > 0 && `, ${bytes(mod.size)}`}.
      </p>
      {mod.screenshots.length > 0 && (
        <div class="shots">
          {mod.screenshots.slice(0, 8).map((u) => (
            <img key={u} src={u} alt="" loading="lazy" />
          ))}
        </div>
      )}
      <div class="description">{text || 'Loading the description'}</div>
      <footer>
        {/^https:\/\//.test(mod.url) && (
          <a class="button" href={mod.url} target="_blank" rel="noreferrer">
            Open on CurseForge
          </a>
        )}
        <button class={added ? 'danger' : 'primary'} onClick={onToggle}>
          {added ? 'Remove from server' : 'Add to server'}
        </button>
      </footer>
    </Dialog>
  )
}

function Browse({ has, toggle }: { has: (id: number) => boolean; toggle: (m: CFMod) => void }) {
  const [q, setQ] = useState('')
  const [sort, setSort] = useState('popular')
  const [category, setCategory] = useState(0)
  const [cats, setCats] = useState<{ id: number; name: string }[]>([])
  const [page, setPage] = useState<{ mods: CFMod[]; total: number } | null>(null)
  const [error, setError] = useState('')
  const [busy, setBusy] = useState(true)
  const [open, setOpen] = useState<CFMod | null>(null)
  const run = useRef(0)

  const load = async (index: number) => {
    const n = ++run.current
    setBusy(true)
    setError('')
    try {
      const r = await get<{ mods: CFMod[]; total: number }>(`/mods/search?${new URLSearchParams({ q, sort, category: String(category), index: String(index) })}`)
      if (n === run.current) setPage((old) => (index && old ? { total: r.total, mods: [...old.mods, ...r.mods] } : r))
    } catch (e) {
      if (n === run.current) setError((e as Error).message)
    }
    if (n === run.current) setBusy(false)
  }
  useEffect(() => {
    const t = setTimeout(() => load(0), q ? 350 : 0)
    return () => clearTimeout(t)
  }, [q, sort, category])
  useEffect(() => {
    get<{ id: number; name: string }[]>('/mods/categories').then((c) => setCats(c.sort((a, b) => a.name.localeCompare(b.name))), () => {})
  }, [])

  return (
    <Section title="Find mods">
      <div class="row wrap filters">
        <input type="search" aria-label="Search mods" placeholder="Search CurseForge" value={q} onInput={(e) => setQ(e.currentTarget.value)} />
        <select aria-label="Category" value={category} onChange={(e) => setCategory(Number(e.currentTarget.value))}>
          <option value={0}>All categories</option>
          {cats.map((c) => (
            <option key={c.id} value={c.id}>
              {c.name}
            </option>
          ))}
        </select>
        <select aria-label="Sort by" value={sort} onChange={(e) => setSort(e.currentTarget.value)}>
          <option value="popular">Most popular</option>
          <option value="downloads">Most downloads</option>
          <option value="updated">Recently updated</option>
          <option value="new">Newest</option>
          <option value="name">Name</option>
        </select>
      </div>
      {error && <div class="notice bad">{error}</div>}
      {page && !page.mods.length && !busy && <p class="muted">No mods match that search.</p>}
      <ul class={busy && !page ? 'mods busy' : 'mods'}>
        {page?.mods.map((m) => (
          <li key={m.id}>
            <button class="open" onClick={() => setOpen(m)}>
              {m.logo ? <img src={m.logo} alt="" loading="lazy" width="56" height="56" /> : <span class="nologo" />}
              <span>
                <b>{m.name}</b>
                <small>
                  {m.author}, {compact.format(m.downloads)} downloads
                </small>
                <span class="summary">{m.summary}</span>
              </span>
            </button>
            <button class={has(m.id) ? '' : 'primary'} onClick={() => toggle(m)}>
              {has(m.id) ? 'Remove' : 'Add'}
            </button>
          </li>
        ))}
      </ul>
      {page && page.mods.length < Math.min(page.total, 9990) && (
        <button class="more" disabled={busy} onClick={() => load(page.mods.length)}>
          Show more
        </button>
      )}
      {open && <Details mod={open} added={has(open.id)} onClose={() => setOpen(null)} onToggle={() => (toggle(open), setOpen(null))} />}
    </Section>
  )
}

export function Mods({ server: s }: { server: Server }) {
  const saved = s.mods ?? []
  const [list, setList] = useState<Mod[]>(saved)
  const [info, setInfo] = useState<Record<number, CFMod>>({})
  const [ids, setIds] = useState('')
  const [key, setKey] = useState<boolean | null>(null)
  const changed = !same(list, saved)

  // Follow changes made in another window, unless there are edits here.
  const base = useRef(saved)
  useEffect(() => {
    if (same(list, base.current)) setList(saved)
    base.current = saved
  }, [JSON.stringify(saved)])
  useEffect(() => {
    get<{ curseforgeKey: string }>('/settings').then((c) => setKey(!!c.curseforgeKey), () => {})
  }, [])
  const wanted = list.map((m) => m.id).filter((id) => !info[id]).join()
  useEffect(() => {
    if (key && wanted)
      post<CFMod[]>('/mods/lookup', wanted.split(',').map(Number)).then((f) => setInfo((i) => ({ ...i, ...Object.fromEntries(f.map((m) => [m.id, m])) })), () => {})
  }, [wanted, key])

  const edit = (id: number, p: Partial<Mod>) => setList(list.map((m) => (m.id === id ? { ...m, ...p } : m)))
  const move = (i: number, by: number) => {
    const n = [...list]
    n.splice(i + by, 0, ...n.splice(i, 1))
    setList(n)
  }
  const toggle = (m: CFMod) => {
    setInfo((i) => ({ ...i, [m.id]: m }))
    setList((l) => (l.some((x) => x.id === m.id) ? l.filter((x) => x.id !== m.id) : [...l, { id: m.id, enabled: true, passive: false }]))
  }
  const addIds = () => {
    const found = [...new Set((ids.match(/\d{4,}/g) ?? []).map(Number))].filter((id) => !list.some((m) => m.id === id))
    if (!found.length) return toast('No new mod IDs in that text', true)
    setList([...list, ...found.map((id) => ({ id, enabled: true, passive: false }))])
    setIds('')
  }

  return (
    <>
      <Section
        title="On this server"
        note="The game downloads and updates these when it starts. Mods higher in the list win when two change the same thing."
        side={
          list.length > 0 && (
            <button onClick={() => attempt(() => navigator.clipboard.writeText(list.filter((m) => m.enabled).map((m) => m.id).join(',')), 'Mod IDs copied')}>Copy IDs</button>
          )
        }
      >
        {list.length ? (
          <ol class="rows modlist">
            {list.map((m, i) => (
              <li key={m.id} class={m.enabled ? '' : 'off'}>
                <span class="order">
                  <button class="icon" aria-label="Move up" disabled={!i} onClick={() => move(i, -1)}>
                    <Icon name="up" />
                  </button>
                  <button class="icon" aria-label="Move down" disabled={i === list.length - 1} onClick={() => move(i, 1)}>
                    <Icon name="down" />
                  </button>
                </span>
                {info[m.id]?.logo && <img src={info[m.id].logo} alt="" width="36" height="36" />}
                <span>
                  {info[m.id] ? (
                    <b>{info[m.id].name}</b>
                  ) : (
                    <input class="note" type="text" aria-label={`Label for mod ${m.id}`} placeholder={`Mod ${m.id}`} value={m.note ?? ''} onInput={(e) => edit(m.id, { note: e.currentTarget.value })} />
                  )}
                  <small>
                    {m.id}
                    {s.modsDue.includes(m.id) && <em> Update ready, restart to install</em>}
                  </small>
                </span>
                <select aria-label="How it loads" value={m.passive ? 'passive' : 'active'} onChange={(e) => edit(m.id, { passive: e.currentTarget.value === 'passive' })}>
                  <option value="active">Active</option>
                  <option value="passive">Data only (for transfers)</option>
                </select>
                <Switch label="On" on={m.enabled} onChange={(enabled) => edit(m.id, { enabled })} />
                <button class="icon" aria-label="Remove" onClick={() => setList(list.filter((x) => x.id !== m.id))}>
                  <Icon name="trash" />
                </button>
              </li>
            ))}
          </ol>
        ) : (
          <p class="muted">No mods yet.</p>
        )}
        <form class="row" onSubmit={(e) => (e.preventDefault(), addIds())}>
          <input type="text" aria-label="Mod IDs" placeholder="Paste one or more mod IDs" value={ids} onInput={(e) => setIds(e.currentTarget.value)} />
          <button>Add by ID</button>
        </form>
      </Section>
      {key === true && <Browse has={(id) => list.some((m) => m.id === id)} toggle={toggle} />}
      {key === false && (
        <Empty title="Search CurseForge from here">
          <p>Add your own free CurseForge API key to browse mods and see their names and updates. Without one you can still add mods by ID.</p>
          <Link class="button" to="/settings">
            Add a key in Settings
          </Link>
        </Empty>
      )}
      <SaveBar show={changed} note="Your mod list has unsaved changes" onReset={() => setList(saved)} onSave={() => attempt(() => put(`/servers/${s.id}`, { mods: list }), 'Mods saved')} />
    </>
  )
}
