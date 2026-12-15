import { ChevronLeft, ChevronRight, Expand, X } from 'lucide-react'
import { useState, type KeyboardEvent } from 'react'

import type { FileLink } from '../../../api/types'
import { useDialog } from '../../../lib/useDialog'

const round =
  'flex size-11 items-center justify-center rounded-pill bg-surface/90 text-ink shadow-overlay hover:text-primary'

// One large photo with the rest as thumbnails. The large one opens full screen, uncropped.
export function Gallery({ photos, title }: { photos: FileLink[]; title: string }) {
  const [index, setIndex] = useState(0)
  const [full, setFull] = useState(false)
  const dialog = useDialog(full)

  const several = photos.length > 1
  const step = (by: number) => setIndex((i) => (i + by + photos.length) % photos.length)
  const onKeyDown = (event: KeyboardEvent) => {
    if (several && event.key === 'ArrowLeft') step(-1)
    if (several && event.key === 'ArrowRight') step(1)
  }

  const photo = photos[index] ?? photos[0]
  const alt = `${title}, photo ${index + 1} of ${photos.length}`
  const arrows = several && (
    <>
      <button type="button" onClick={() => step(-1)} aria-label="Previous photo" className={`${round} absolute top-1/2 left-3 -translate-y-1/2`}>
        <ChevronLeft size={24} strokeWidth={1.5} aria-hidden="true" />
      </button>
      <button type="button" onClick={() => step(1)} aria-label="Next photo" className={`${round} absolute top-1/2 right-3 -translate-y-1/2`}>
        <ChevronRight size={24} strokeWidth={1.5} aria-hidden="true" />
      </button>
    </>
  )

  return (
    <section aria-label="Photos" onKeyDown={onKeyDown} className="flex min-w-0 flex-col gap-3">
      <div className="relative aspect-[16/10] overflow-hidden rounded-md border border-line bg-surface">
        <button type="button" onClick={() => setFull(true)} aria-label="View photo full screen" className="absolute inset-0 cursor-zoom-in -outline-offset-4">
          <img src={photo.url} alt={alt} className="size-full object-cover" />
        </button>
        {arrows}
        <span className="pointer-events-none absolute right-3 bottom-3 flex items-center gap-1.5 rounded-pill bg-surface/90 px-3 py-1 text-caption text-ink rv-figure">
          <Expand size={14} strokeWidth={1.5} aria-hidden="true" />
          {index + 1} / {photos.length}
        </span>
      </div>

      {several && (
        <ul className="-m-1 flex gap-2 overflow-x-auto p-1">
          {photos.map((thumb, i) => (
            <li key={thumb.key} className="shrink-0">
              <button
                type="button"
                onClick={() => setIndex(i)}
                aria-label={`Show photo ${i + 1}`}
                aria-current={i === index || undefined}
                className="block h-16 w-24 overflow-hidden rounded-sm border-2 border-transparent opacity-70 hover:opacity-100 aria-[current=true]:border-primary aria-[current=true]:opacity-100"
              >
                <img src={thumb.url} alt="" loading="lazy" className="size-full object-cover" />
              </button>
            </li>
          ))}
        </ul>
      )}

      <dialog
        ref={dialog}
        aria-label={`Photos of ${title}`}
        onCancel={(event) => {
          event.preventDefault()
          setFull(false)
        }}
        className="fixed inset-0 m-0 h-svh max-h-none w-full max-w-none bg-black"
      >
        {full && (
          <div className="relative size-full p-4 md:p-16">
            <img src={photo.url} alt={alt} className="size-full object-contain" />
            {arrows}
            <button type="button" onClick={() => setFull(false)} aria-label="Close" className={`${round} absolute top-3 right-3`}>
              <X size={24} strokeWidth={1.5} aria-hidden="true" />
            </button>
          </div>
        )}
      </dialog>
    </section>
  )
}
