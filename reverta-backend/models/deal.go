package models

import (
	"context"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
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
	// The choice of the owner's units is with the owner once submitted, and settled once approved or when they get none.
	// The note says what they want instead.
	OwnerUnitsSubmittedAt *time.Time `json:"owner_units_submitted_at"`
	OwnerUnitsApprovedAt  *time.Time `json:"owner_units_approved_at"`
	OwnerUnitsReturnNote  *string    `json:"owner_units_return_note"`
	// OwnerUnitsReviewBy is when the owner's time to answer runs out and the choice counts as approved.
	OwnerUnitsReviewBy     *time.Time `json:"owner_units_review_by"`
	OwnerUnitsRemindedAt   *time.Time `json:"-"`
	OwnerUnitsAutoApproved bool       `json:"owner_units_auto_approved" db:",default"`
	CreatedAt              time.Time  `json:"created_at"`
	UpdatedAt              time.Time  `json:"updated_at"`

	Proposal   *Proposal     `json:"proposal,omitzero" model:"belongs_to"`
	Property   *Property     `json:"property,omitzero" model:"belongs_to"`
	Owner      *User         `json:"owner,omitzero" model:"belongs_to"`
	Developer  *User         `json:"developer,omitzero" model:"belongs_to"`
	Agreement  *Agreement    `json:"agreement,omitzero" model:"has_one"`
	Milestones []Milestone   `json:"milestones,omitzero" model:"has_many"`
	Units      []Unit        `json:"units,omitzero" model:"has_many"`
	Activity   []ActivityLog `json:"activity,omitzero" model:"has_many"`
}

func (d Deal) IsParty(userID int64) bool {
	return d.OwnerID == userID || d.DeveloperID == userID
}

// IsBinding reports whether both sides have signed.
func (d Deal) IsBinding() bool {
	return d.Status != DealAgreement && d.Status != DealCancelled
}

// LeaseEnd is the last day of a lease that starts on start.
func LeaseEnd(start date.Date, years int64) date.Date {
	return start.AddYears(int(years)).AddDays(-1)
}

// UpfrontHold finds the escrow for the deal's upfront payment. Nil until the developer first goes to pay.
func (d Deal) UpfrontHold(ctx context.Context) (*EscrowHold, error) {
	holds, err := model.Query[EscrowHold]().
		WhereEq("subject_type", SubjectDeal).
		WhereEq("subject_id", d.ID).
		WhereEq("purpose", PurposeUpfrontPayment).
		Get(ctx)
	if err != nil || len(holds) == 0 {
		return nil, err
	}

	return &holds[0], nil
}

// Deal document types, stored as File.Type in Deal.Documents.
const (
	SignedAgreement  = "agreement"
	BuildingApproval = "approval"
	OtherDealFile    = "other"
)

// Kinds of ActivityLog, stored in ActivityLog.Action.
const (
	ActivityTalksOpened        = "talks_opened"
	ActivityTalksEnded         = "talks_ended"
	ActivityUpfrontPaid        = "upfront_paid"
	ActivityOwnerSigned        = "owner_signed"
	ActivityMilestoneSubmitted = "milestone_submitted"
	ActivityMilestoneReturned  = "milestone_returned"
	ActivityMilestoneApproved  = "milestone_approved"
	ActivityOwnerUnitsAssigned = "owner_units_assigned"
	ActivityOwnerUnitsReturned = "owner_units_returned"
	ActivityOwnerUnitsApproved = "owner_units_approved"
	ActivityDealBound          = "deal_bound"
	ActivityCopyReported       = "copy_reported"
	ActivityCopyReviewed       = "copy_reviewed"
	ActivityOwnerUnsigned      = "owner_unsigned"
	ActivityPaymentDisputed    = "payment_disputed"
	ActivityDisputeClosed      = "dispute_closed"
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
