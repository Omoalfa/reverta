import { ImagePlus, LoaderCircle, X } from 'lucide-react'
import { useEffect, useRef, useState, type DragEvent } from 'react'

import { firstError } from '../api/client'
import type { FileLink } from '../api/types'

const maxPhotos = 20
const maxBytes = 10 * 1024 * 1024
const accepted = ['image/jpeg', 'image/png', 'image/webp']

type Pending = { id: string; preview: string; progress: number; error?: string }

// Adds photos by picking or dropping them, shows how each upload goes, and takes photos off again.
export function PhotoManager({
  photos,
  holder,
  coverNote,
  uploadPhoto,
  removePhoto,
}: {
  photos: FileLink[]
  /** What the photos belong to: "listing" or "unit". */
  holder: string
  coverNote: string
  uploadPhoto: { mutateAsync: (input: { file: File; onProgress: (fraction: number) => void }) => Promise<unknown> }
  removePhoto: { isPending: boolean; variables?: string; error: Error | null; mutate: (key: string) => void }
}) {
  const [pending, setPending] = useState<Pending[]>([])
  const [notice, setNotice] = useState<string | null>(null)
  const [dragging, setDragging] = useState(false)
  const input = useRef<HTMLInputElement>(null)
  const previews = useRef(new Set<string>())

  useEffect(() => {
    const urls = previews.current
    return () => urls.forEach((url) => URL.revokeObjectURL(url))
  }, [])

  const update = (id: string, change: Partial<Pending>) =>
    setPending((list) => list.map((item) => (item.id === id ? { ...item, ...change } : item)))
  const drop = (id: string) => setPending((list) => list.filter((item) => item.id !== id))

  async function add(files: File[]) {
    setNotice(null)
    const room = maxPhotos - photos.length - pending.filter((item) => !item.error).length
    const images = files.filter((file) => accepted.includes(file.type))
    const small = images.filter((file) => file.size <= maxBytes)
    const taken = small.slice(0, Math.max(room, 0))

    const skipped = [
      images.length < files.length && 'only JPG, PNG and WebP photos can be added',
      small.length < images.length && 'photos over 10 MB were left out',
      taken.length < small.length && `a ${holder} holds up to ${maxPhotos} photos`,
    ].filter(Boolean)
    if (skipped.length) setNotice(`Some files were skipped: ${skipped.join('; ')}.`)

    const queued = taken.map((file) => {
      const preview = URL.createObjectURL(file)
      previews.current.add(preview)
      return { file, item: { id: crypto.randomUUID(), preview, progress: 0 } }
    })
    setPending((list) => [...list, ...queued.map((q) => q.item)])

    // One at a time, so the photos keep the order they were chosen in.
    for (const { file, item } of queued) {
      try {
        await uploadPhoto.mutateAsync({ file, onProgress: (progress) => update(item.id, { progress }) })
        drop(item.id)
      } catch (error) {
        update(item.id, { error: firstError(error as Error) ?? 'The upload failed.' })
      }
    }
  }

  function onDrop(event: DragEvent) {
    event.preventDefault()
    setDragging(false)
    add([...event.dataTransfer.files])
  }

  const count = photos.length
  const full = count >= maxPhotos

  return (
    <>
      <label
        onDragOver={(event) => {
          event.preventDefault()
          setDragging(true)
        }}
        onDragLeave={() => setDragging(false)}
        onDrop={onDrop}
        className={`flex flex-col items-center gap-3 rounded-md border-2 border-dashed px-6 py-10 text-center transition-colors has-focus-visible:outline-2 has-focus-visible:outline-offset-2 has-focus-visible:outline-(--focus-ring) ${
          full ? 'cursor-not-allowed border-line opacity-60' : 'cursor-pointer hover:border-primary'
        } ${dragging ? 'border-primary bg-primary-soft' : 'border-line bg-bg'}`}
      >
        <span className="flex size-12 items-center justify-center rounded-pill bg-primary-soft text-primary">
          <ImagePlus size={24} strokeWidth={1.5} aria-hidden="true" />
        </span>
        <span className="text-label">
          {full ? `This ${holder} has the most photos it can hold` : <>Drag photos here or <span className="text-primary underline underline-offset-2">choose files</span></>}
        </span>
        <span className="text-body-sm text-ink-muted">JPG, PNG or WebP, up to 10 MB each. Up to {maxPhotos} photos.</span>
        <input
          ref={input}
          type="file"
          accept={accepted.join(',')}
          multiple
          disabled={full}
          className="sr-only"
          onChange={(event) => {
            add([...(event.target.files ?? [])])
            event.target.value = ''
          }}
        />
      </label>

      {notice && (
        <p role="status" className="rounded-sm bg-warning-soft p-3 text-body-sm text-ink">
          {notice}
        </p>
      )}
      {removePhoto.error && (
        <p role="alert" className="rounded-sm bg-danger-soft p-3 text-body-sm text-danger">
          {firstError(removePhoto.error)}
        </p>
      )}

      {(count > 0 || pending.length > 0) && (
        <div className="flex flex-col gap-3">
          <p className="text-body-sm text-ink-muted rv-figure">
            {count} of {maxPhotos} photos. {coverNote}
          </p>
          <ul className="grid grid-cols-2 gap-3 sm:grid-cols-3">
            {photos.map((photo, i) => {
              const removing = removePhoto.isPending && removePhoto.variables === photo.key
              return (
                <li key={photo.key} className="relative aspect-[4/3] overflow-hidden rounded-sm border border-line bg-bg">
                  <img src={photo.url} alt={`Photo ${i + 1}`} className={`size-full object-cover ${removing ? 'opacity-40' : ''}`} />
                  {i === 0 && <span className="rv-badge rv-badge-primary absolute bottom-2 left-2">Cover</span>}
                  <button
                    type="button"
                    onClick={() => removePhoto.mutate(photo.key)}
                    disabled={removePhoto.isPending}
                    aria-label={`Remove photo ${i + 1}`}
                    className="absolute top-2 right-2 flex size-8 items-center justify-center rounded-pill bg-surface/90 text-ink shadow-overlay hover:text-danger disabled:opacity-50"
                  >
                    {removing ? <LoaderCircle size={16} className="animate-spin" aria-hidden="true" /> : <X size={16} aria-hidden="true" />}
                  </button>
                </li>
              )
            })}
            {pending.map((item) => (
              <li key={item.id} className="relative aspect-[4/3] overflow-hidden rounded-sm border border-line bg-bg">
                <img src={item.preview} alt="" className="size-full object-cover opacity-50" />
                {item.error ? (
                  <div role="alert" className="absolute inset-0 flex flex-col items-center justify-center gap-2 bg-danger-soft/90 p-3 text-center text-body-sm text-danger">
                    {item.error}
                    <button type="button" onClick={() => drop(item.id)} className="text-label underline underline-offset-2">
                      Dismiss
                    </button>
                  </div>
                ) : (
                  <div className="absolute inset-x-3 bottom-3" role="progressbar" aria-label="Uploading photo" aria-valuenow={Math.round(item.progress * 100)}>
                    <div className="h-1.5 overflow-hidden rounded-pill bg-surface/80">
                      <div className="h-full rounded-pill bg-primary transition-[width]" style={{ width: `${Math.max(item.progress, 0.05) * 100}%` }} />
                    </div>
                  </div>
                )}
              </li>
            ))}
          </ul>
        </div>
      )}
    </>
  )
}
