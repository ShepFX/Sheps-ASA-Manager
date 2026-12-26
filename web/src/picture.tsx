import { useRef, useState } from 'preact/hooks'
import { call, upload, type Server } from './api'
import { mapOf } from './catalog'
import { attempt } from './ui'

/** The square beside a server's name: its own picture, or else the letters of its map. */
export function Tile({ server: s }: { server: Pick<Server, 'id' | 'map' | 'picture'> }) {
  const m = mapOf(s.map)
  if (s.picture) return <img class="tile" src={`/api/servers/${s.id}/picture?v=${s.picture}`} alt="" />
  const name = m.name.replace(/^The /, '')
  const letters = name.split(/\s+/).map((w) => w[0]).join('').slice(0, 2)
  return (
    <span class="tile" style={{ '--tint': m.tint }} aria-hidden="true">
      {letters.length > 1 ? letters : name.slice(0, 2)}
    </span>
  )
}

/** Cuts the middle square out of a picture and shrinks it, so a phone photo becomes a few KB. */
async function shrink(file: File): Promise<Blob> {
  const img = await createImageBitmap(file).catch(() => {
    throw new Error("That file can't be read as a picture")
  })
  const side = Math.min(img.width, img.height)
  const canvas = document.createElement('canvas')
  canvas.width = canvas.height = 192
  const g = canvas.getContext('2d')!
  g.imageSmoothingQuality = 'high'
  g.drawImage(img, (img.width - side) / 2, (img.height - side) / 2, side, side, 0, 0, 192, 192)
  img.close()
  const out = await new Promise<Blob | null>((done) => canvas.toBlob(done, 'image/webp', 0.9))
  if (!out) throw new Error("That picture can't be used")
  return out
}

export function PicturePicker({ server: s }: { server: Server }) {
  const input = useRef<HTMLInputElement>(null)
  const [busy, setBusy] = useState(false)
  const path = `/servers/${s.id}/picture`
  return (
    <div class="picture">
      <Tile server={s} />
      <div>
        <div class="row wrap">
          <input
            ref={input}
            type="file"
            accept="image/*"
            hidden
            aria-label="Picture"
            onChange={async (e) => {
              const file = e.currentTarget.files?.[0]
              e.currentTarget.value = ''
              if (!file) return
              setBusy(true)
              await attempt(async () => upload(path, await shrink(file)), 'Picture changed')
              setBusy(false)
            }}
          />
          <button type="button" disabled={busy} onClick={() => input.current?.click()}>
            {s.picture ? 'Change picture' : 'Choose a picture'}
          </button>
          {s.picture && (
            <button type="button" onClick={() => attempt(() => call('DELETE', path), 'Back to the map letters')}>
              Use the map letters
            </button>
          )}
        </div>
        <span class="help">Shown beside the server's name in this app. It doesn't change ARK's own server list.</span>
      </div>
    </div>
  )
}
