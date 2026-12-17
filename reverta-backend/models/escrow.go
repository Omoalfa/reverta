package models

import "time"

// Subject types follow the framework's morph names, so a morph_to relationship can be declared later without
// rewriting rows...
const (
	SubjectDeal    = "deal"
	SubjectTenancy = "tenancy"
)

type EscrowPurpose string

const (
	PurposeUpfrontPayment EscrowPurpose = "upfront_payment"
	PurposeRent           EscrowPurpose = "rent"
)

type EscrowStatus string

const (
	EscrowAwaitingDeposit EscrowStatus = "awaiting_deposit"
	EscrowHeld            EscrowStatus = "held"
	EscrowReleased        EscrowStatus = "released"
	EscrowRefunded        EscrowStatus = "refunded"
)

// An EscrowHold is one payment from a payer to a payee, held until both of them confirm its release.
type EscrowHold struct {
	ID               int64         `json:"id"`
	SubjectType      string        `json:"subject_type"`
	SubjectID        int64         `json:"subject_id"`
	Purpose          EscrowPurpose `json:"purpose"`
	PayerID          int64         `json:"payer_id"`
	PayeeID          int64         `json:"payee_id"`
	AmountKobo       int64         `json:"amount_kobo"`
	Status           EscrowStatus  `json:"status" db:",default"`
	PayerConfirmedAt *time.Time    `json:"payer_confirmed_at"`
	PayeeConfirmedAt *time.Time    `json:"payee_confirmed_at"`
	ReleasedAt       *time.Time    `json:"released_at"`
	// HeldUntil is when the developer may take the money back if the owner still hasn't signed.
	HeldUntil *time.Time `json:"held_until"`
	// DisputedAt is set when the payer asked their bank for the money back. A disputed hold is frozen.
	DisputedAt *time.Time `json:"disputed_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`

	Payer   *User         `json:"payer,omitzero" model:"belongs_to"`
	Payee   *User         `json:"payee,omitzero" model:"belongs_to"`
	Entries []EscrowEntry `json:"entries,omitzero" model:"has_many"`
}

func (h EscrowHold) IsConfirmedByBoth() bool {
	return h.PayerConfirmedAt != nil && h.PayeeConfirmedAt != nil
}

type EscrowEntryType string

const (
	EscrowDeposit  EscrowEntryType = "deposit"
	EscrowRelease  EscrowEntryType = "release"
	EscrowRefund   EscrowEntryType = "refund"
	EscrowReversal EscrowEntryType = "reversal" // the payer's bank took the deposit back
)

// Entries are append-only: a database trigger rejects every update and delete.
type EscrowEntry struct {
	ID           int64           `json:"id"`
	EscrowHoldID int64           `json:"escrow_hold_id"`
	Type         EscrowEntryType `json:"type"`
	AmountKobo   int64           `json:"amount_kobo"`
	CreatedBy    int64           `json:"created_by"`
	CreatedAt    time.Time       `json:"created_at"`
}
