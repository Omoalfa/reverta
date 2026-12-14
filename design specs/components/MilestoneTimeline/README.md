# MilestoneTimeline

The milestone timeline lists a deal's construction milestones in order, each with its release amount, state and the next thing that happens.

Markup: an `ol.rv-timeline` of `li.rv-ms` items, with `rv-ms-approved` or `rv-ms-submitted` for those states (pending has no modifier). Each item holds `rv-ms-node`, a `rv-ms-top` row (name and amount) and a `rv-ms-meta` line with a Badge and one plain sentence. Actions (Submit, Approve, Return) sit in the meta line for the party who can act.
