package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// EscrowHold has no default parents: its payer and payee come from the deal it belongs to, so build one
// with UpfrontPaymentFor(deal, amount)...
var EscrowHold = factory.New(func(*factory.Faker) models.EscrowHold {
	return models.EscrowHold{}
})

func UpfrontPaymentFor(deal models.Deal, amountKobo int64) func(*factory.Faker, *models.EscrowHold) {
	return func(_ *factory.Faker, hold *models.EscrowHold) {
		hold.SubjectType = models.SubjectDeal
		hold.SubjectID = deal.ID
		hold.Purpose = models.PurposeUpfrontPayment
		hold.PayerID = deal.DeveloperID
		hold.PayeeID = deal.OwnerID
		hold.AmountKobo = amountKobo
	}
}

var EscrowEntry = factory.New(func(*factory.Faker) models.EscrowEntry {
	return models.EscrowEntry{Type: models.EscrowDeposit}
})

func EntryOn(hold models.EscrowHold, actor models.User) func(*factory.Faker, *models.EscrowEntry) {
	return func(_ *factory.Faker, entry *models.EscrowEntry) {
		entry.EscrowHoldID = hold.ID
		entry.AmountKobo = hold.AmountKobo
		entry.CreatedBy = actor.ID
	}
}
