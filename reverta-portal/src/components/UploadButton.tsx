import { LoaderCircle, Upload } from 'lucide-react'
import { useRef, useState } from 'react'

import { firstError } from '../api/client'

const kinds = {
  document: { accepted: ['application/pdf', 'image/jpeg', 'image/png'], maxMB: 20, wrong: 'Upload a PDF, JPG or PNG.', smaller: 'Upload a smaller scan.' },
  video: { accepted: ['video/mp4', 'video/quicktime', 'video/webm'], maxMB: 100, wrong: 'Upload an MP4, MOV or WebM video.', smaller: 'Upload a shorter video.' },
}

// Picks PDFs and photos, or videos, and sends them one after the other. What goes wrong is given to `onError`, or null when a new try starts.
export function UploadButton({
  label,
  about,
  kind = 'document',
  multiple = false,
  disabled = false,
  upload,
  onError,
  className = '',
}: {
  label: string
  /** What the files are, for screen readers. */
  about: string
  kind?: keyof typeof kinds
  multiple?: boolean
  disabled?: boolean
  upload: (file: File, onProgress: (fraction: number) => void) => Promise<unknown>
  onError: (message: string | null) => void
  className?: string
}) {
  const [progress, setProgress] = useState<number | null>(null)
  const { accepted, maxMB, wrong, smaller } = kinds[kind]
  const input = useRef<HTMLInputElement>(null)

  async function send(files: File[]) {
    if (files.length === 0) return
    onError(null)
    if (files.some((file) => !accepted.includes(file.type))) return onError(wrong)
    if (files.some((file) => file.size > maxMB * 1024 * 1024)) return onError(`${files.length > 1 ? 'One of the files' : 'That file'} is over ${maxMB} MB. ${smaller}`)

    setProgress(0)
    try {
      for (const [done, file] of files.entries()) {
        await upload(file, (fraction) => setProgress((done + fraction) / files.length))
      }
    } catch (error) {
      onError(firstError(error as Error) ?? 'The upload failed.')
    } finally {
      setProgress(null)
    }
  }

  return (
    <>
      <button type="button" className={`rv-btn ${className}`} onClick={() => input.current?.click()} disabled={disabled || progress !== null}>
        {progress !== null ? (
          <LoaderCircle size={20} strokeWidth={1.5} aria-hidden="true" className="animate-spin" />
        ) : (
          <Upload size={20} strokeWidth={1.5} aria-hidden="true" />
        )}
        {progress !== null ? `Uploading ${Math.round(progress * 100)}%` : label}
        <span className="sr-only"> {about}</span>
      </button>
      <input
        ref={input}
        type="file"
        accept={accepted.join(',')}
        multiple={multiple}
        className="sr-only"
        tabIndex={-1}
        aria-hidden="true"
        onChange={(event) => {
          send([...(event.target.files ?? [])])
          event.target.value = ''
        }}
      />
    </>
  )
}
