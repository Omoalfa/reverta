package models

import (
	"time"

	"go.laravel.com/db"
)

type IntendedUse string

const (
	Residential IntendedUse = "residential"
	Commercial  IntendedUse = "commercial"
	MixedUse    IntendedUse = "mixed_use"
	Industrial  IntendedUse = "industrial"
)

type TitleStatus string

const (
	TitlePending  TitleStatus = "pending"
	TitleVerified TitleStatus = "verified"
	TitleRejected TitleStatus = "rejected"
)

type PropertyStatus string

const (
	PropertyListed     PropertyStatus = "listed"
	PropertyInDeal     PropertyStatus = "in_deal"
	PropertyDeveloped  PropertyStatus = "developed"
	PropertyHandedBack PropertyStatus = "handed_back"
)

type Property struct {
	ID              int64           `json:"id"`
	OwnerID         int64           `json:"owner_id"`
	Title           string          `json:"title"`
	State           string          `json:"state"`
	City            string          `json:"city"`
	Area            string          `json:"area"`
	PlotSizeSqm     int64           `json:"plot_size_sqm"`
	IntendedUse     IntendedUse     `json:"intended_use"`
	Description     string          `json:"description"`
	DesiredTerms    *string         `json:"desired_terms"`
	TitleStatus     TitleStatus     `json:"title_status" db:",default"`
	TitleNote       *string         `json:"title_note"`
	TitleReviewedBy *int64          `json:"-"`
	TitleReviewedAt *time.Time      `json:"title_reviewed_at"`
	Status          PropertyStatus  `json:"status" db:",default"`
	Photos          db.JSON[[]File] `json:"photos" db:",default"`
	Documents       db.JSON[[]File] `json:"documents" db:",default"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`

	Owner *User `json:"owner,omitzero" model:"belongs_to"`
}

func (p Property) IsLocked() bool {
	return p.Status != PropertyListed
}

// Title document types, stored as File.Type in Property.Documents.
const (
	CertificateOfOccupancy = "c_of_o"
	SurveyPlan             = "survey"
	Deed                   = "deed"
	OtherDocument          = "other"
)
