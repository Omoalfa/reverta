package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

const naira = 100

var Proposal = factory.New(func(fake *factory.Faker) models.Proposal {
	units := int64(fake.Number(4, 24))

	return models.Proposal{
		LeaseYears:           int64(fake.Number(15, 30)),
		DevelopmentPlan:      fake.Paragraph(),
		UnitsPlanned:         units,
		UnitTypes:            pick(fake, []string{"2-bed flats", "3-bed terraces", "Shop units", "Mixed flats and shops"}),
		ConstructionMonths:   int64(fake.Number(12, 30)),
		UpfrontPaymentKobo:   int64(fake.Number(5, 40)) * 1_000_000 * naira,
		OwnerShareBps:        int64(fake.Number(15, 40)) * 100,
		EscrowCommitmentKobo: units * int64(fake.Number(8, 20)) * 1_000_000 * naira,
	}
}).
	For("property", Property.State(TitleVerified)).
	For("developer", User.State(AsDeveloper))

func Withdrawn(_ *factory.Faker, proposal *models.Proposal) {
	proposal.Status = models.ProposalWithdrawn
}

func Accepted(_ *factory.Faker, proposal *models.Proposal) {
	proposal.Status = models.ProposalAccepted
}

func Rejected(_ *factory.Faker, proposal *models.Proposal) {
	proposal.Status = models.ProposalRejected
	proposal.RejectReason = new("Another proposal was accepted.")
}
