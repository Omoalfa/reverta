package models

import "time"

type PaymentStatus string

const (
	PaymentPending PaymentStatus = "pending"
	PaymentPaid    PaymentStatus = "paid"
	PaymentFailed  PaymentStatus = "failed"
	// PaymentReversed was paid, but the payer's bank took the money back.
	PaymentReversed PaymentStatus = "reversed"
)

// Payment is one try at paying for an escrow hold through a provider's checkout. A hold may take several before one is paid.
type Payment struct {
	ID           int64 `json:"id"`
	EscrowHoldID int64 `json:"escrow_hold_id"`
	// Gateway is the provider it started with, which also has to finish it.
	Gateway     string        `json:"gateway"`
	Reference   string        `json:"reference"`
	AmountKobo  int64         `json:"amount_kobo"`
	Status      PaymentStatus `json:"status" db:",default"`
	CheckoutURL *string       `json:"checkout_url"`
	PaidAt      *time.Time    `json:"paid_at"`
	// DisputedAt is when the payer asked their bank for the money back, and DisputeResolvedAt when the bank decided.
	// An admin then closes the dispute by saying which way it went.
	DisputedAt        *time.Time `json:"disputed_at"`
	DisputeResolvedAt *time.Time `json:"dispute_resolved_at"`
	DisputeClosedAt   *time.Time `json:"dispute_closed_at"`
	CreatedAt         time.Time  `json:"created_at"`
	UpdatedAt         time.Time  `json:"updated_at"`

	EscrowHold *EscrowHold `json:"escrow_hold,omitzero" model:"belongs_to"`
}

// IsFinal reports whether the provider's word on the payment is already in the books.
func (p Payment) IsFinal() bool {
	return p.Status == PaymentPaid || p.Status == PaymentReversed
}

func (p Payment) HasOpenDispute() bool {
	return p.DisputedAt != nil && p.DisputeClosedAt == nil
}
