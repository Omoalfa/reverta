package models

import "time"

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
	ID              int64          `json:"id"`
	OwnerID         int64          `json:"owner_id"`
	Title           string         `json:"title"`
	State           string         `json:"state"`
	City            string         `json:"city"`
	Area            string         `json:"area"`
	PlotSizeSqm     int64          `json:"plot_size_sqm"`
	IntendedUse     IntendedUse    `json:"intended_use"`
	Description     string         `json:"description"`
	DesiredTerms    *string        `json:"desired_terms"`
	TitleStatus     TitleStatus    `json:"title_status" db:",default"`
	TitleNote       *string        `json:"title_note"`
	TitleReviewedBy *int64         `json:"-"`
	TitleReviewedAt *time.Time     `json:"title_reviewed_at"`
	Status          PropertyStatus `json:"status" db:",default"`
	CreatedAt       time.Time      `json:"created_at"`
	UpdatedAt       time.Time      `json:"updated_at"`

	Owner     *User              `json:"owner,omitzero" model:"belongs_to"`
	Photos    []PropertyPhoto    `json:"photos,omitzero" model:"has_many"`
	Documents []PropertyDocument `json:"documents,omitzero" model:"has_many"`
}

func (p Property) IsLocked() bool {
	return p.Status != PropertyListed
}

type PropertyPhoto struct {
	ID         int64     `json:"id"`
	PropertyID int64     `json:"property_id"`
	Path       string    `json:"path"`
	Position   int64     `json:"position" db:",default"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
}

type DocumentType string

const (
	CertificateOfOccupancy DocumentType = "c_of_o"
	SurveyPlan             DocumentType = "survey"
	Deed                   DocumentType = "deed"
	OtherDocument          DocumentType = "other"
)

// Title documents live on the private disk, so the path is never serialized; clients get signed URLs instead...
type PropertyDocument struct {
	ID           int64        `json:"id"`
	PropertyID   int64        `json:"property_id"`
	Type         DocumentType `json:"type"`
	Path         string       `json:"-"`
	OriginalName string       `json:"original_name"`
	Mime         string       `json:"mime"`
	Size         int64        `json:"size"`
	CreatedAt    time.Time    `json:"created_at"`
	UpdatedAt    time.Time    `json:"updated_at"`

	Property *Property `json:"property,omitzero" model:"belongs_to"`
}
