import type { ProposalTerms } from '../../api/types'
import { ChangeList } from '../../components/ChangeList'
import { changesBetween } from './proposal'

// What one version of a proposal changed from the one before.
export function Changes({ before, after }: { before: ProposalTerms; after: Partial<ProposalTerms> }) {
  return <ChangeList changes={changesBetween(before, after)} />
}
