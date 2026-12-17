package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

type MilestoneStatus string

const (
	MilestonePending   MilestoneStatus = "pending"
	MilestoneSubmitted MilestoneStatus = "submitted"
	MilestoneApproved  MilestoneStatus = "approved"
)

// Milestones track construction progress for the landowner; the developer funds the build,
// so approving a milestone never moves money...
type Milestone struct {
	ID          int64           `json:"id"`
	DealID      int64           `json:"deal_id"`
	Name        string          `json:"name"`
	Position    int64           `json:"position"`
	DueDate     date.Date       `json:"due_date"`
	Status      MilestoneStatus `json:"status" db:",default"`
	Note        *string         `json:"note"`
	ReturnNote  *string         `json:"return_note"`
	SubmittedAt *time.Time      `json:"submitted_at"`
	ApprovedAt  *time.Time      `json:"approved_at"`
	// ReviewBy is when a submitted milestone counts as approved if the owner still hasn't answered.
	ReviewBy   *time.Time `json:"review_by"`
	RemindedAt *time.Time `json:"-"`
	// AutoApproved is set when that happened.
	AutoApproved bool            `json:"auto_approved" db:",default"`
	Evidence     db.JSON[[]File] `json:"evidence" db:",default"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`

	Deal *Deal `json:"deal,omitzero" model:"belongs_to"`
}
