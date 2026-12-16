package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type DealStatus string

// A deal starts at the agreement stage, where either side may still end the talks, and binds them from active on.
const (
	DealAgreement    DealStatus = "agreement"
	DealCancelled    DealStatus = "cancelled"
	DealActive       DealStatus = "active"
	DealConstruction DealStatus = "construction"
	DealLeasing      DealStatus = "leasing"
	DealHandedOver   DealStatus = "handed_over"
)

type Deal struct {
	ID           int64           `json:"id"`
	ProposalID   int64           `json:"proposal_id"`
	PropertyID   int64           `json:"property_id"`
	OwnerID      int64           `json:"owner_id"`
	DeveloperID  int64           `json:"developer_id"`
	Status       DealStatus      `json:"status" db:",default"`
	LeaseStart   *date.Date      `json:"lease_start"`
	LeaseEnd     *date.Date      `json:"lease_end"`
	HandedOverAt *time.Time      `json:"handed_over_at"`
	Documents    db.JSON[[]File] `json:"documents" db:",default"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Proposal   *Proposal     `json:"proposal,omitzero" model:"belongs_to"`
	Property   *Property     `json:"property,omitzero" model:"belongs_to"`
	Owner      *User         `json:"owner,omitzero" model:"belongs_to"`
	Developer  *User         `json:"developer,omitzero" model:"belongs_to"`
	Agreement  *Agreement    `json:"agreement,omitzero" model:"has_one"`
	Milestones []Milestone   `json:"milestones,omitzero" model:"has_many"`
	Activity   []ActivityLog `json:"activity,omitzero" model:"has_many"`
}

func (d Deal) IsParty(userID int64) bool {
	return d.OwnerID == userID || d.DeveloperID == userID
}

// Deal document types, stored as File.Type in Deal.Documents.
const (
	SignedAgreement  = "agreement"
	BuildingApproval = "approval"
	OtherDealFile    = "other"
)

// Kinds of ActivityLog, stored in ActivityLog.Action.
const (
	ActivityTalksOpened = "talks_opened"
	ActivityTalksEnded  = "talks_ended"
)

// ActivityLog records every action on a deal (DL-6). A nil actor means the system acted, such as a scheduled handover.
type ActivityLog struct {
	ID        int64                   `json:"id"`
	DealID    int64                   `json:"deal_id"`
	ActorID   *int64                  `json:"actor_id"`
	Action    string                  `json:"action"`
	Detail    db.JSON[map[string]any] `json:"detail" db:",default"`
	CreatedAt time.Time               `json:"created_at"`

	Actor *User `json:"actor,omitzero" model:"belongs_to"`
}
