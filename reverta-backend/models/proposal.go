package models

import "time"

type ProposalStatus string

const (
	ProposalPending   ProposalStatus = "pending"
	ProposalAccepted  ProposalStatus = "accepted"
	ProposalRejected  ProposalStatus = "rejected"
	ProposalWithdrawn ProposalStatus = "withdrawn"
)

// Money is held in kobo and the owner's rent share in basis points (3000 = 30%), so no amount is ever a float...
type Proposal struct {
	ID                   int64          `json:"id"`
	PropertyID           int64          `json:"property_id"`
	DeveloperID          int64          `json:"developer_id"`
	LeaseYears           int64          `json:"lease_years"`
	DevelopmentPlan      string         `json:"development_plan"`
	UnitsPlanned         int64          `json:"units_planned"`
	UnitTypes            string         `json:"unit_types"`
	ConstructionMonths   int64          `json:"construction_months"`
	UpfrontPaymentKobo   int64          `json:"upfront_payment_kobo"`
	OwnerShareBps        int64          `json:"owner_share_bps"`
	EscrowCommitmentKobo int64          `json:"escrow_commitment_kobo"`
	Status               ProposalStatus `json:"status" db:",default"`
	RejectReason         *string        `json:"reject_reason"`
	CreatedAt            time.Time      `json:"created_at"`
	UpdatedAt            time.Time      `json:"updated_at"`

	Property  *Property `json:"property,omitzero" model:"belongs_to"`
	Developer *User     `json:"developer,omitzero" model:"belongs_to"`
}

func (p Proposal) IsPending() bool {
	return p.Status == ProposalPending
}
