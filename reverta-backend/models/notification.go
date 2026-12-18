package models

import "time"

// Notification types, stored in Notification.Type.
const (
	NotifyTitleVerified            = "title_verified"
	NotifyTitleRejected            = "title_rejected"
	NotifyProposalReceived         = "proposal_received"
	NotifyProposalRevised          = "proposal_revised"
	NotifyProposalChangesRequested = "proposal_changes_requested"
	NotifyProposalAccepted         = "proposal_accepted"
	NotifyProposalRejected         = "proposal_rejected"
	NotifyTalksEnded               = "talks_ended"
	NotifyAgreementRevised         = "agreement_revised"
	NotifyAgreementAgreed          = "agreement_agreed"
	NotifyUpfrontPaid              = "upfront_paid"
	NotifyOwnerSigned              = "owner_signed"
	NotifyMilestoneSubmitted       = "milestone_submitted"
	NotifyMilestoneReminder        = "milestone_reminder"
	NotifyMilestoneReturned        = "milestone_returned"
	NotifyMilestoneApproved        = "milestone_approved"
	NotifyBuildingReady            = "building_ready"
	NotifyOwnerUnitsAssigned       = "owner_units_assigned"
	NotifyOwnerUnitsReminder       = "owner_units_reminder"
	NotifyOwnerUnitsReturned       = "owner_units_returned"
	NotifyOwnerUnitsApproved       = "owner_units_approved"
	NotifyDealBound                = "deal_bound"
	NotifyCopyReported             = "copy_reported"
	NotifyCopyReviewed             = "copy_reviewed"
	NotifyOwnerUnsigned            = "owner_unsigned"
	NotifyPaymentDisputed          = "payment_disputed"
	NotifyWalletCredited           = "wallet_credited"
	NotifyDisputeClosed            = "dispute_closed"
	NotifyPaymentReversed          = "payment_reversed"
)

// Notification is an in-app message. Link is a portal or admin path, built when the notification is created.
type Notification struct {
	ID        int64      `json:"id"`
	UserID    int64      `json:"user_id"`
	Type      string     `json:"type"`
	Message   string     `json:"message"`
	Link      *string    `json:"link"`
	ReadAt    *time.Time `json:"read_at"`
	CreatedAt time.Time  `json:"created_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}

func (n Notification) IsRead() bool { return n.ReadAt != nil }
