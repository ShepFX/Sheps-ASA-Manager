import type { Branch } from './api'
import { useApp } from './state'
import { Field } from './ui'

const test = 'public_test_realm'
export const versionName = (id: string) => (!id || id === 'public' ? 'stable' : id === test ? 'experimental' : id)
const when = (b?: Branch) => (b?.updated ? `, last updated ${new Date(b.updated * 1000).toLocaleDateString()}` : '')

/** Lists what Steam offers. Until Steam has answered, the two known versions are shown. */
export function VersionPicker({ value, onChange }: { value: string; onChange: (v: string) => void }) {
  const { host } = useApp()
  const now = value === 'public' ? '' : value
  const known = host?.branches ?? []
  const stable = known.find((b) => b.name === 'public')
  const chosen = known.find((b) => b.name === (now || 'public'))
  const ids = known.length ? known.map((b) => b.name).filter((n) => n !== 'public') : [test]
  if (now && !ids.includes(now)) ids.push(now)
  const label = (id: string) => (id === test ? 'Experimental (public test realm)' : id)
  return (
    <>
      <Field label="Version" help={chosen && `Build ${chosen.build}${when(chosen)}.`}>
        <select value={now} onChange={(e) => onChange(e.currentTarget.value)}>
          <option value="">Stable (recommended)</option>
          {ids.map((id) => (
            <option key={id} value={id}>
              {label(id)}
            </option>
          ))}
        </select>
      </Field>
      {now && (
        <div class="notice">
          For testing. Players need the same version in their own game, chosen in Steam under Properties, Game Versions & Betas. Mods may not work, and a world saved here may not open in the stable version again.
          {chosen && stable && chosen.updated < stable.updated && ' Right now this version is older than the stable one.'}
        </div>
      )}
    </>
  )
}
