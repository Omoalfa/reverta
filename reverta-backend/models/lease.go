package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// RentCycle is how often rent falls due: yearly for most residential lets, per day for shortlets.
type RentCycle string

const (
	RentPerDay   RentCycle = "day"
	RentPerMonth RentCycle = "month"
	RentPerYear  RentCycle = "year"
)

// A Unit belongs to its property for good. DealID is set while a developer manages it under a lease-and-develop
// deal, and is nil once the property is handed back or rented out directly. Its rent is the asking price;
// each tenancy records what was actually agreed. ManagerID is who lets it and collects its rent.
type Unit struct {
	ID         int64     `json:"id"`
	PropertyID int64     `json:"property_id"`
	DealID     *int64    `json:"deal_id"`
	ManagerID  int64     `json:"manager_id"`
	Label      string    `json:"label"`
	UnitType   string    `json:"unit_type"`
	RentKobo   *int64    `json:"rent_kobo"` // nil until the manager decides it
	RentCycle  RentCycle `json:"rent_cycle"`
	// ForOwner marks the units chosen for the owner, who manages them once they approve the choice.
	ForOwner    bool    `json:"for_owner" db:",default"`
	Description *string `json:"description"`
	// Facilities are nil while the unit has those of its building, Property.UnitFacilities.
	Facilities *db.JSON[[]string] `json:"facilities"`
	Photos     db.JSON[[]File]    `json:"photos" db:",default"`
	Videos     db.JSON[[]File]    `json:"videos" db:",default"`
	// ListedAt is when the unit went up for rent: as soon as it's settled which units are the owner's.
	ListedAt  *time.Time `json:"listed_at"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`

	Property  *Property `json:"property,omitzero" model:"belongs_to"`
	Deal      *Deal     `json:"deal,omitzero" model:"belongs_to"`
	Manager   *User     `json:"manager,omitzero" model:"belongs_to"`
	Tenancies []Tenancy `json:"tenancies,omitzero" model:"has_many"`
}

// A Tenancy is one tenant's occupation of a unit on agreed terms: a yearly residential let, or a shortlet stay
// charged per day, whose EndDate is the check-out date...
type Tenancy struct {
	ID          int64      `json:"id"`
	UnitID      int64      `json:"unit_id"`
	TenantName  string     `json:"tenant_name"`
	TenantPhone string     `json:"tenant_phone"`
	RentKobo    int64      `json:"rent_kobo"`
	RentCycle   RentCycle  `json:"rent_cycle"`
	StartDate   date.Date  `json:"start_date"`
	EndDate     *date.Date `json:"end_date"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Unit         *Unit         `json:"unit,omitzero" model:"belongs_to"`
	RentPayments []RentPayment `json:"rent_payments,omitzero" model:"has_many"`
}

type RentStatus string

const (
	RentPaid     RentStatus = "paid"
	RentPartial  RentStatus = "partial"
	RentOverdue  RentStatus = "overdue"
	RentUpcoming RentStatus = "upcoming"
)

// RentPayment is the rent for one period of a tenancy: a year, a month, or a whole shortlet stay. Rent is due
// in advance on PeriodStart; PeriodEnd is the day the next period would begin...
type RentPayment struct {
	ID             int64      `json:"id"`
	TenancyID      int64      `json:"tenancy_id"`
	PeriodStart    date.Date  `json:"period_start"`
	PeriodEnd      date.Date  `json:"period_end"`
	AmountDueKobo  int64      `json:"amount_due_kobo"`
	AmountPaidKobo int64      `json:"amount_paid_kobo" db:",default"`
	PaidAt         *time.Time `json:"paid_at"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`

	Tenancy *Tenancy `json:"tenancy,omitzero" model:"belongs_to"`
}

// Status is derived, never stored: rent not paid in full becomes overdue once more than graceDays have passed
// since its period started...
func (r RentPayment) Status(today date.Date, graceDays int) RentStatus {
	switch {
	case r.AmountPaidKobo >= r.AmountDueKobo:
		return RentPaid
	case today.After(r.PeriodStart.AddDays(graceDays)):
		return RentOverdue
	case r.AmountPaidKobo > 0:
		return RentPartial
	default:
		return RentUpcoming
	}
}
