import { useEffect, useState } from 'preact/hooks'
import { act, call, get, post, type Backup, type Server } from '../api'
import { ago, ask, attempt, bytes, Dialog, Empty, Section, Switch } from '../ui'

const reasons: Record<string, string> = { manual: 'Made by you', stop: 'When the server stopped', scheduled: 'Scheduled', 'before-restore': 'Before a restore', 'before-version-change': 'Before changing version' }

export function Backups({ server: s }: { server: Server }) {
  const [list, setList] = useState<Backup[] | null>(null)
  const [restoring, setRestoring] = useState<Backup | null>(null)
  const [withConfig, setWithConfig] = useState(false)
  const load = () => attempt(async () => setList(await get<Backup[]>(`/servers/${s.id}/backups`)))
  // A finished operation may have added or removed one.
  useEffect(() => void load(), [s.id, !!s.operation])
  if (!list) return null
  const stopped = !s.operation && (s.status === 'stopped' || s.status === 'crashed')
  const url = (b: Backup) => `/servers/${s.id}/backups/${b.file}`
  const button = (
    <button class="primary" disabled={!!s.operation || !s.installed} onClick={() => attempt(() => act(s.id, 'backup'))}>
      Back up now
    </button>
  )
  if (!list.length)
    return (
      <Empty title="No backups yet">
        <p>A backup holds the world, the players, mod data and your game settings.</p>
        {button}
      </Empty>
    )
  return (
    <Section title="Backups" note={`The newest ${s.backupKeep} are kept.${stopped ? '' : ' Stop the server to restore one.'}`} side={button}>
      <ul class="rows">
        {list.map((b) => (
          <li key={b.file}>
            <span>
              <b>{new Date(b.time).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })}</b>
              <small>
                {ago(b.time)}, {bytes(b.size)}. {reasons[b.reason] ?? b.reason}
              </small>
            </span>
            <button disabled={!stopped} onClick={() => (setWithConfig(false), setRestoring(b))}>
              Restore
            </button>
            <a class="button" href={'/api' + url(b)} download>
              Download
            </a>
            <button
              class="danger"
              onClick={async () => {
                if (await ask({ title: 'Delete this backup?', body: 'It can’t be recovered.', action: 'Delete', danger: true })) (await attempt(() => call('DELETE', url(b)), 'Backup deleted')) && load()
              }}
            >
              Delete
            </button>
          </li>
        ))}
      </ul>
      {restoring && (
        <Dialog title="Restore this backup?" onClose={() => setRestoring(null)}>
          <p>The current world is replaced with the one from {new Date(restoring.time).toLocaleString([], { dateStyle: 'medium', timeStyle: 'short' })}. It is backed up first, so you can go back.</p>
          <Switch label="Also restore the game settings from then" on={withConfig} onChange={setWithConfig} />
          <footer>
            <button onClick={() => setRestoring(null)}>Cancel</button>
            <button class="primary" onClick={async () => (await attempt(() => post(`${url(restoring)}/restore?config=${withConfig}`))) && setRestoring(null)}>
              Restore
            </button>
          </footer>
        </Dialog>
      )}
    </Section>
  )
}
