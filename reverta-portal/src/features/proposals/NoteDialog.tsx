import type { UseMutationResult } from '@tanstack/react-query'
import { useState, type FormEvent } from 'react'

import { fieldErrors } from '../../api/client'
import type { Proposal } from '../../api/types'
import { TextArea } from '../../components/Field'
import { FormError } from '../../components/FormError'
import { Modal } from '../../components/Modal'

export type Answer = { version: number; note: string }

// The owner's words to the developer, sent with their answer to one version of a proposal. `version` is set
// while the dialog is open. What was typed is kept if the dialog is closed or the answer refused.
export function NoteDialog({
  title,
  version,
  onClose,
  answer,
  label,
  placeholder,
  hint,
  required,
  submitLabel,
  danger,
}: {
  title: string
  version: number | null
  onClose: () => void
  answer: UseMutationResult<Proposal, Error, Answer>
  label: string
  placeholder: string
  hint: string
  /** What to say when nothing was typed. Without it, the note is optional. */
  required?: string
  submitLabel: string
  danger?: boolean
}) {
  const [note, setNote] = useState('')
  const [missing, setMissing] = useState(false)
  const sent = fieldErrors(answer.error)

  function close() {
    setMissing(false)
    onClose()
  }

  function onSubmit(event: FormEvent) {
    event.preventDefault()
    if (version === null) return
    if (required && !note.trim()) return setMissing(true)

    answer.mutate(
      { version, note: note.trim() },
      {
        onSuccess: () => {
          setNote('')
          close()
        },
      },
    )
  }

  return (
    <Modal title={title} open={version !== null} onClose={close}>
      <form onSubmit={onSubmit} noValidate className="flex flex-col gap-4">
        <TextArea
          label={label}
          autoFocus
          optional={!required}
          value={note}
          onChange={(e) => {
            setNote(e.target.value)
            setMissing(false)
            if (answer.error) answer.reset()
          }}
          maxLength={1000}
          rows={5}
          placeholder={placeholder}
          hint={hint}
          errors={missing && required ? [required] : (sent.note ?? sent.reason)}
        />
        <FormError error={answer.error} />
        <div className="flex flex-col gap-3 sm:flex-row-reverse">
          <button
            type="submit"
            disabled={answer.isPending}
            className={`rv-btn h-11 justify-center ${danger ? 'rv-btn-danger' : 'rv-btn-primary'}`}
          >
            {answer.isPending ? 'Sending…' : submitLabel}
          </button>
          <button type="button" onClick={close} className="rv-btn h-11 justify-center">
            Cancel
          </button>
        </div>
      </form>
    </Modal>
  )
}
