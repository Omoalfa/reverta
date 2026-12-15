package models

import (
	"time"

	"go.laravel.com/db"
)

type ProposalStatus string

const (
	ProposalPending   ProposalStatus = "pending"
	ProposalAccepted  ProposalStatus = "accepted"
	ProposalRejected  ProposalStatus = "rejected"
	ProposalWithdrawn ProposalStatus = "withdrawn"
)

// UnitGroup is one kind of unit in a planned building and how many of them: 8 × "2-bed flat".
type UnitGroup struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

// Money is held in kobo and the owner's rent share in basis points (3000 = 30%), so no amount is ever a float...
type Proposal struct {
	ID              int64                `json:"id"`
	PropertyID      int64                `json:"property_id"`
	DeveloperID     int64                `json:"developer_id"`
	LeaseYears      int64                `json:"lease_years"`
	DevelopmentPlan string               `json:"development_plan"`
	Units           db.JSON[[]UnitGroup] `json:"units"`
	// Floors counts every level including the ground: 1 is a bungalow, 2 or more a storey building.
	Floors             int64          `json:"floors"`
	ConstructionMonths int64          `json:"construction_months"`
	UpfrontPaymentKobo int64          `json:"upfront_payment_kobo"`
	OwnerShareBps      int64          `json:"owner_share_bps"`
	Status             ProposalStatus `json:"status" db:",default"`
	RejectReason       *string        `json:"reject_reason"`
	CreatedAt          time.Time      `json:"created_at"`
	UpdatedAt          time.Time      `json:"updated_at"`

	Property  *Property `json:"property,omitzero" model:"belongs_to"`
	Developer *User     `json:"developer,omitzero" model:"belongs_to"`
}

func (p Proposal) IsPending() bool {
	return p.Status == ProposalPending
}
