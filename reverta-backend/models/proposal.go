package models

import (
	"reflect"
	"strings"
	"time"

	"go.laravel.com/db"
)

type ProposalStatus string

// A pending proposal waits for the owner; one with changes requested waits for the developer.
const (
	ProposalPending          ProposalStatus = "pending"
	ProposalChangesRequested ProposalStatus = "changes_requested"
	ProposalAccepted         ProposalStatus = "accepted"
	ProposalRejected         ProposalStatus = "rejected"
	ProposalWithdrawn        ProposalStatus = "withdrawn"
)

// OpenProposalStatuses are those where the two sides are still talking.
var OpenProposalStatuses = []ProposalStatus{ProposalPending, ProposalChangesRequested}

// UnitGroup is one kind of unit in a planned building and how many of them: 8 × "2-bed flat".
type UnitGroup struct {
	Type  string `json:"type"`
	Count int64  `json:"count"`
}

// UnitKind is a type of unit without the differences that don't matter: "Shop" and "shop " are one kind.
func UnitKind(name string) string {
	return strings.ToLower(strings.TrimSpace(name))
}

func (g UnitGroup) Kind() string { return UnitKind(g.Type) }

// ProposalTerms are what a developer offers. Money is held in kobo and the owner's rent share in basis points
// (3000 = 30%), so no amount is ever a float.
type ProposalTerms struct {
	LeaseYears      int64                `json:"lease_years"`
	DevelopmentPlan string               `json:"development_plan"`
	Units           db.JSON[[]UnitGroup] `json:"units"`
	// OwnerUnits are those of Units that go to the owner, who keeps all the rent they earn. It may be empty.
	OwnerUnits db.JSON[[]UnitGroup] `json:"owner_units"`
	// Floors counts every level including the ground: 1 is a bungalow, 2 or more a storey building.
	Floors             int64 `json:"floors"`
	ConstructionMonths int64 `json:"construction_months"`
	UpfrontPaymentKobo int64 `json:"upfront_payment_kobo"`
	// OwnerShareBps is the owner's part of the rent from the units the developer lets.
	OwnerShareBps int64 `json:"owner_share_bps"`
}

func (t ProposalTerms) Equal(other ProposalTerms) bool {
	return reflect.DeepEqual(t, other)
}

// Kinds of ProposalEvent.
const (
	ProposalEventSubmitted        = "submitted"
	ProposalEventRevised          = "revised"
	ProposalEventChangesRequested = "changes_requested"
	ProposalEventWithdrawn        = "withdrawn"
	ProposalEventAccepted         = "accepted"
	ProposalEventRejected         = "rejected"
)

// ProposalEvent is one step in a proposal's history. Version is the version it created or was about. Terms are
// set when the developer sent a version, and Note when the owner asked for changes
// or gave a reason for saying no.
type ProposalEvent struct {
	Type    string         `json:"type"`
	Version int64          `json:"version"`
	Terms   *ProposalTerms `json:"terms,omitempty"`
	Note    string         `json:"note,omitempty"`
	At      time.Time      `json:"at"`
}

// Proposal holds the latest terms; History has every version before them.
type Proposal struct {
	ID          int64 `json:"id"`
	PropertyID  int64 `json:"property_id"`
	DeveloperID int64 `json:"developer_id"`
	ProposalTerms
	Version      int64                    `json:"version" db:",default"`
	History      db.JSON[[]ProposalEvent] `json:"history"`
	Status       ProposalStatus           `json:"status" db:",default"`
	RejectReason *string                  `json:"reject_reason"`
	CreatedAt    time.Time                `json:"created_at"`
	UpdatedAt    time.Time                `json:"updated_at"`

	Property  *Property `json:"property,omitzero" model:"belongs_to"`
	Developer *User     `json:"developer,omitzero" model:"belongs_to"`
	Deal      *Deal     `json:"-" model:"has_one"`
}

// IsOpen reports whether the owner and developer are still talking.
func (p Proposal) IsOpen() bool {
	return p.Status == ProposalPending || p.Status == ProposalChangesRequested
}

// Record adds a step to the history, about the current version.
func (p *Proposal) Record(at time.Time, event ProposalEvent) {
	event.Version = p.Version
	event.At = at.UTC()
	p.History.V = append(p.History.V, event)
}
