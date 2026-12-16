package models

import (
	"reflect"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// Party is which side of a deal takes something on.
type Party string

const (
	PartyOwner     Party = "owner"
	PartyDeveloper Party = "developer"
	PartyBoth      Party = "both"
)

// PlannedMilestone is a stage of the build, due a number of months after the commencement date. Counting in months
// keeps the plan right when that date moves.
type PlannedMilestone struct {
	Name  string `json:"name"`
	Month int64  `json:"month"`
}

type Responsibility struct {
	Task  string `json:"task"`
	Party Party  `json:"party"`
}

// AgreementTerms are the parts of the agreement the two sides settle between them. The money, the lease and the
// building come from the accepted proposal and don't change.
type AgreementTerms struct {
	// CommencementDate is when the lease starts and the developer takes over the property. Nil until a side proposes one.
	CommencementDate *date.Date                  `json:"commencement_date"`
	Milestones       db.JSON[[]PlannedMilestone] `json:"milestones"`
	Responsibilities db.JSON[[]Responsibility]   `json:"responsibilities"`
}

func (t AgreementTerms) Equal(other AgreementTerms) bool {
	return reflect.DeepEqual(t, other)
}

// Kinds of AgreementEvent.
const (
	AgreementEventDrafted = "drafted"
	AgreementEventRevised = "revised"
	AgreementEventAgreed  = "agreed"
)

// AgreementEvent is one step in settling an agreement. By is nil for Reverta's own first draft. Terms are set on
// every event that made a version.
type AgreementEvent struct {
	Type    string          `json:"type"`
	By      *int64          `json:"by"`
	Version int64           `json:"version"`
	Terms   *AgreementTerms `json:"terms,omitempty"`
	Note    string          `json:"note,omitempty"`
	At      time.Time       `json:"at"`
}

// Agreement is what a deal's two sides will sign. Either may change the draft. Each change is a new version that
// the other side has to agree to again.
type Agreement struct {
	ID     int64 `json:"id"`
	DealID int64 `json:"deal_id"`
	AgreementTerms
	Version           int64                     `json:"version" db:",default"`
	History           db.JSON[[]AgreementEvent] `json:"history"`
	OwnerAgreedAt     *time.Time                `json:"owner_agreed_at"`
	DeveloperAgreedAt *time.Time                `json:"developer_agreed_at"`
	CreatedAt         time.Time                 `json:"created_at"`
	UpdatedAt         time.Time                 `json:"updated_at"`

	Deal *Deal `json:"deal,omitzero" model:"belongs_to"`
}

// IsSettled reports whether both sides agree to the current version.
func (a Agreement) IsSettled() bool {
	return a.OwnerAgreedAt != nil && a.DeveloperAgreedAt != nil
}

// Record adds a step to the history, about the current version.
func (a *Agreement) Record(at time.Time, event AgreementEvent) {
	event.Version = a.Version
	event.At = at.UTC()
	a.History.V = append(a.History.V, event)
}
