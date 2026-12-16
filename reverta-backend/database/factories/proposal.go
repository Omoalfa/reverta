package factories

import (
	"time"

	"go.laravel.com/db"
	"go.laravel.com/factory"

	"app/models"
)

const naira = 100

var Proposal = factory.New(func(fake *factory.Faker) models.Proposal {
	return models.Proposal{
		ProposalTerms: models.ProposalTerms{
			LeaseYears:      int64(fake.Number(15, 30)),
			DevelopmentPlan: fake.Paragraph(),
			Units: db.NewJSON([]models.UnitGroup{
				{Type: pick(fake, []string{"2-bed flat", "3-bed flat", "Studio flat"}), Count: int64(fake.Number(4, 24))},
				{Type: "Shop", Count: int64(fake.Number(1, 6))},
			}),
			OwnerUnits:         db.NewJSON([]models.UnitGroup{}),
			Floors:             int64(fake.Number(1, 5)),
			ConstructionMonths: int64(fake.Number(12, 30)),
			UpfrontPaymentKobo: int64(fake.Number(5, 40)) * 1_000_000 * naira,
			OwnerShareBps:      int64(fake.Number(15, 40)) * 100,
		},
	}
}).
	For("property", Property.State(TitleVerified)).
	For("developer", User.State(AsDeveloper)).
	AfterMaking(func(proposal *models.Proposal) {
		terms := proposal.ProposalTerms
		proposal.Version = 1
		proposal.Record(time.Now(), models.ProposalEvent{Type: models.ProposalEventSubmitted, Terms: &terms})
	})

func ChangesRequested(_ *factory.Faker, proposal *models.Proposal) {
	proposal.Status = models.ProposalChangesRequested
}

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
