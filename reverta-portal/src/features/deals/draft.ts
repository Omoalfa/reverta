import type { AgreementTerms, Party } from '../../api/types'
import { formatDay } from '../../lib/format'
import { addMonths } from './agreement'

// The agreement as the form edits it. The last milestone is where construction ends, so its month is fixed.
export type AgreementDraft = {
  commencement_date: string
  milestones: { id: number; name: string; month: string }[]
  responsibilities: { id: number; task: string; party: Party | '' }[]
}

export type Errors = Record<string, string[]>

export const maxMilestones = 20
export const maxResponsibilities = 30

export function toDraft(terms: AgreementTerms): AgreementDraft {
  return {
    commencement_date: terms.commencement_date ?? '',
    milestones: terms.milestones.map(({ name, month }, id) => ({ id, name, month: String(month) })),
    responsibilities: terms.responsibilities.map((responsibility, id) => ({ id, ...responsibility })),
  }
}

// Sorted by month, so the order they were added in doesn't matter. Rows still empty are left out.
export function toTerms(draft: AgreementDraft): AgreementTerms {
  return {
    commencement_date: draft.commencement_date || null,
    milestones: draft.milestones
      .map(({ name, month }) => ({ name: name.trim(), month: Number(month) }))
      .filter(({ name, month }) => name && month)
      .sort((a, b) => a.month - b.month),
    responsibilities: draft.responsibilities
      .map(({ task, party }) => ({ task: task.trim(), party }))
      .filter((row): row is { task: string; party: Party } => row.task !== '' && row.party !== ''),
  }
}

// Today where the reader is, as YYYY-MM-DD.
export function today() {
  const now = new Date()
  return new Date(now.getTime() - now.getTimezoneOffset() * 60_000).toISOString().slice(0, 10)
}

// The quick checks before sending. The server repeats them and has the last word.
export function check(draft: AgreementDraft, constructionMonths: number): Errors {
  const errors: Errors = {}

  if (!draft.commencement_date) errors.commencement_date = ['Choose the day the lease starts.']
  else if (draft.commencement_date <= today()) errors.commencement_date = ['Choose a day after today.']

  const milestones = new Set<string>()
  draft.milestones.forEach(({ name, month }, i) => {
    const key = name.trim().toLowerCase()
    if (!key) errors[`milestones.${i}.name`] = ['Name this milestone.']
    else if (milestones.has(key)) errors[`milestones.${i}.name`] = ['This is already listed above.']
    milestones.add(key)
    if (!Number(month)) errors[`milestones.${i}.month`] = ['Which month?']
    else if (Number(month) > constructionMonths) errors[`milestones.${i}.month`] = [`At most ${constructionMonths}.`]
  })

  const tasks = new Set<string>()
  draft.responsibilities.forEach(({ task, party }, i) => {
    const key = task.trim().toLowerCase()
    if (!key) errors[`responsibilities.${i}.task`] = ['Say what has to be done.']
    else if (tasks.has(key)) errors[`responsibilities.${i}.task`] = ['This is already listed above.']
    tasks.add(key)
    if (!party) errors[`responsibilities.${i}.party`] = ['Choose who does it.']
  })

  return errors
}

export function dueDay(commencement: string, month: string) {
  return commencement && Number(month) ? formatDay(addMonths(commencement, Number(month))) : undefined
}
