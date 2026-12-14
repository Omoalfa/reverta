package factories

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/factory"

	"app/models"
)

// Deal has no default parents: a deal's owner, developer and property must match its proposal,
// so build one with OpenedFrom(proposal)...
var Deal = factory.New(func(*factory.Faker) models.Deal {
	return models.Deal{}
})

// OpenedFrom takes a proposal created by the Proposal factory, which has its Property loaded.
func OpenedFrom(proposal models.Proposal) func(*factory.Faker, *models.Deal) {
	return func(_ *factory.Faker, deal *models.Deal) {
		deal.ProposalID = proposal.ID
		deal.PropertyID = proposal.PropertyID
		deal.OwnerID = proposal.Property.OwnerID
		deal.DeveloperID = proposal.DeveloperID
	}
}

var Milestone = factory.New(func(fake *factory.Faker) models.Milestone {
	return models.Milestone{
		Name:     "Foundation",
		Position: 1,
		DueDate:  date.Of(fake.Future(90 * 24 * time.Hour)),
	}
})

// InOrder numbers milestones 1, 2, 3... when a test creates several for one deal.
func InOrder(_ *factory.Faker, milestone *models.Milestone, i int) {
	milestone.Position = int64(i + 1)
}

var ActivityLog = factory.New(func(*factory.Faker) models.ActivityLog {
	return models.ActivityLog{Action: "deal_opened"}
})
