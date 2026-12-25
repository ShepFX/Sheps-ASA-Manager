import { put, type Server } from '../api'
import { PlayerMap, useMaps } from '../playermap'
import { useApp } from '../state'
import { attempt, Section, Switch } from '../ui'

function Live({ id }: { id: string }) {
  const { maps } = useMaps()
  const view = maps?.find((v) => v.id === id)
  return view ? <PlayerMap view={view} /> : null
}

export function MapTab({ server: s }: { server: Server }) {
  const { host } = useApp()
  return (
    <>
      {s.playerMap && host?.mapError && <div class="notice bad">The map's port could not be opened: {host.mapError}. Choose another one in Settings.</div>}
      {s.playerMap && <Live id={s.id} />}
      <Section title="Player map" note="See where everyone is, live, in any browser on your network. Best for PvE, because it shows every player to anyone who opens it.">
        <Switch
          label="Show players on a map"
          help={
            <>
              Adds the free{' '}
              <a href="https://www.curseforge.com/ark-survival-ascended/mods/asa-companion-tracker" target="_blank" rel="noreferrer">
                ASA Companion Tracker
              </a>{' '}
              mod, which sends the positions. Players download it when they join.
            </>
          }
          on={s.playerMap}
          onChange={(playerMap) => attempt(() => put(`/servers/${s.id}`, { playerMap }), playerMap ? 'The map is on' : 'The map is off')}
        />
        {s.playerMap && host && (
          <p>
            Share this address with people on your network:{' '}
            <a href={host.mapUrl} target="_blank" rel="noreferrer">
              {host.mapUrl.replace('http://', '')}
            </a>
          </p>
        )}
      </Section>
    </>
  )
}
