# EscrowCard

The escrow card shows the money held for a deal: the current balance, and how much of the total deposited has been released to milestones.

It is the main place `escrow` gold appears: the dot, and the released share of the bar, on an `escrow-soft` ground with `ink` text. Balance is always deposits minus releases minus refunds, computed from the ledger. The consumer provides the three amounts and the released percentage, and should label the bar for screen readers.
