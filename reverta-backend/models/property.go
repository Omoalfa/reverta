package models

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

type IntendedUse string

const (
	Residential IntendedUse = "residential"
	Commercial  IntendedUse = "commercial"
	MixedUse    IntendedUse = "mixed_use"
	Industrial  IntendedUse = "industrial"
)

// SiteCondition is what stands on the property today.
type SiteCondition string

const (
	BareLand         SiteCondition = "bare_land"
	ExistingBuilding SiteCondition = "existing_building"
)

// DevelopmentType is what the owner wants done with the site. The owner decides; developers propose against it.
type DevelopmentType string

const (
	NewBuild   DevelopmentType = "new_build"  // build on empty land
	Renovation DevelopmentType = "renovation" // refurbish or extend the existing building
	Rebuild    DevelopmentType = "rebuild"    // take the existing building down and put up a new one
)

// DevelopmentTypes lists what an owner may ask for on a site in this condition.
func (c SiteCondition) DevelopmentTypes() []DevelopmentType {
	if c == ExistingBuilding {
		return []DevelopmentType{Renovation, Rebuild}
	}

	return []DevelopmentType{NewBuild}
}

type TitleStatus string

const (
	TitlePending  TitleStatus = "pending"
	TitleVerified TitleStatus = "verified"
	TitleRejected TitleStatus = "rejected"
)

type PropertyStatus string

const (
	PropertyListed     PropertyStatus = "listed"
	PropertyInTalks    PropertyStatus = "in_talks" // a proposal is accepted, but nobody has signed yet
	PropertyInDeal     PropertyStatus = "in_deal"
	PropertyDeveloped  PropertyStatus = "developed"
	PropertyHandedBack PropertyStatus = "handed_back"
)

type Property struct {
	ID      int64  `json:"id"`
	OwnerID int64  `json:"owner_id"`
	Title   string `json:"title"`
	State   string `json:"state"`
	City    string `json:"city"`
	Area    string `json:"area"`
	// Address is the street and number. It stays private until a deal: PropertyView shows it to the owner and admins,
	// and the agreement to both sides. Nil on listings from before it was asked for.
	Address         *string         `json:"-"`
	PlotSizeSqm     int64           `json:"plot_size_sqm"`
	IntendedUse     IntendedUse     `json:"intended_use"`
	SiteCondition   SiteCondition   `json:"site_condition"`
	DevelopmentType DevelopmentType `json:"development_type"`
	// ExistingStructure describes the building on the site today; nil for bare land.
	ExistingStructure *string         `json:"existing_structure"`
	Description       string          `json:"description"`
	DesiredTerms      *string         `json:"desired_terms"`
	TitleStatus       TitleStatus     `json:"title_status" db:",default"`
	TitleNote         *string         `json:"title_note"`
	TitleReviewedBy   *int64          `json:"-"`
	TitleReviewedAt   *time.Time      `json:"title_reviewed_at"`
	Status            PropertyStatus  `json:"status" db:",default"`
	Photos            db.JSON[[]File] `json:"photos" db:",default"`
	Documents         db.JSON[[]File] `json:"documents" db:",default"`
	// UnitFacilities are what every unit in the building has, unless a unit has its own list.
	UnitFacilities db.JSON[[]string] `json:"unit_facilities" db:",default"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`

	Owner     *User      `json:"owner,omitzero" model:"belongs_to"`
	Proposals []Proposal `json:"proposals,omitzero" model:"has_many"`
	// ProposalsCount is how many proposals wait for the owner, or to a developer, how many are open. Set on the owner's list and on a single listing.
	ProposalsCount *int `json:"proposals_count,omitzero" model:"count"`
}

func (p Property) IsLocked() bool {
	return p.Status != PropertyListed
}

// IsOpenToDevelopers reports whether developers may see and propose on the listing.
func (p Property) IsOpenToDevelopers() bool {
	return p.Status == PropertyListed && p.TitleStatus == TitleVerified
}

// OpenToDevelopers narrows a query to the listings IsOpenToDevelopers allows.
func OpenToDevelopers(q *model.Builder[Property]) *model.Builder[Property] {
	return q.WhereEq("status", PropertyListed).WhereEq("title_status", TitleVerified)
}

// NigerianStates are the 36 states and the FCT, as stored in Property.State.
var NigerianStates = []string{
	"Abia", "Adamawa", "Akwa Ibom", "Anambra", "Bauchi", "Bayelsa", "Benue", "Borno", "Cross River", "Delta",
	"Ebonyi", "Edo", "Ekiti", "Enugu", "FCT", "Gombe", "Imo", "Jigawa", "Kaduna", "Kano", "Katsina", "Kebbi",
	"Kogi", "Kwara", "Lagos", "Nasarawa", "Niger", "Ogun", "Ondo", "Osun", "Oyo", "Plateau", "Rivers", "Sokoto",
	"Taraba", "Yobe", "Zamfara",
}

// Title document types, stored as File.Type in Property.Documents.
const (
	CertificateOfOccupancy = "c_of_o"
	SurveyPlan             = "survey"
	Deed                   = "deed"
	OtherDocument          = "other"
)
