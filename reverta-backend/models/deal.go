package models

import (
	"time"

	"go.laravel.com/date"
)

type DealStatus string

const (
	DealActive       DealStatus = "active"
	DealConstruction DealStatus = "construction"
	DealLeasing      DealStatus = "leasing"
	DealHandedOver   DealStatus = "handed_over"
)

type Deal struct {
	ID           int64      `json:"id"`
	ProposalID   int64      `json:"proposal_id"`
	PropertyID   int64      `json:"property_id"`
	OwnerID      int64      `json:"owner_id"`
	DeveloperID  int64      `json:"developer_id"`
	Status       DealStatus `json:"status" db:",default"`
	LeaseStart   *date.Date `json:"lease_start"`
	LeaseEnd     *date.Date `json:"lease_end"`
	HandedOverAt *time.Time `json:"handed_over_at"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`

	Proposal   *Proposal   `json:"proposal,omitzero" model:"belongs_to"`
	Property   *Property   `json:"property,omitzero" model:"belongs_to"`
	Owner      *User       `json:"owner,omitzero" model:"belongs_to"`
	Developer  *User       `json:"developer,omitzero" model:"belongs_to"`
	Milestones []Milestone `json:"milestones,omitzero" model:"has_many"`
}

func (d Deal) IsParty(userID int64) bool {
	return d.OwnerID == userID || d.DeveloperID == userID
}
