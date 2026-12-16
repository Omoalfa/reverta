package feature_test

import (
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDealLoadsWithPartiesAndMilestones(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal.State(factories.Accepted))
	deal := client.Create(factories.Deal.State(factories.OpenedFrom(proposal)))
	client.CreateMany(3, factories.Milestone.For("deal", deal).Sequence(factories.InOrder))

	loaded, err := model.Query[models.Deal]().
		With("owner", "developer", "property", "milestones").
		Find(client.Context(), deal.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Owner.ID != proposal.Property.OwnerID || loaded.Developer.ID != proposal.DeveloperID {
		t.Errorf("deal parties %d/%d do not match the proposal", loaded.OwnerID, loaded.DeveloperID)
	}
	if loaded.Status != models.DealAgreement {
		t.Errorf("new deal status = %s, want active", loaded.Status)
	}
	if len(loaded.Milestones) != 3 {
		t.Fatalf("got %d milestones, want 3", len(loaded.Milestones))
	}
	if !loaded.IsParty(loaded.OwnerID) || !loaded.IsParty(loaded.DeveloperID) {
		t.Error("owner and developer should both be parties to the deal")
	}

	stranger := client.Create(factories.User)
	if loaded.IsParty(stranger.ID) {
		t.Error("an unrelated user should not be a party to the deal")
	}
}

func TestPropertyCannotHaveTwoLiveDeals(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property.State(factories.TitleVerified))
	first := client.Create(factories.Proposal.For("property", property).State(factories.Accepted))
	second := client.Create(factories.Proposal.For("property", property).State(factories.Accepted))
	client.Create(factories.Deal.State(factories.OpenedFrom(first)))

	deal := factories.Deal.State(factories.OpenedFrom(second)).Make(client.Context())

	err := model.Create(client.Context(), &deal)
	if db.FailureOf(err) != db.UniqueViolation {
		t.Fatalf("second live deal: got %v, want a unique violation", err)
	}
}

func TestPropertyMayStartANewDealAfterHandover(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property.State(factories.TitleVerified))
	first := client.Create(factories.Proposal.For("property", property).State(factories.Accepted))
	second := client.Create(factories.Proposal.For("property", property).State(factories.Accepted))
	client.Create(factories.Deal.State(factories.OpenedFrom(first)), func(d *models.Deal) {
		d.Status = models.DealHandedOver
	})

	client.Create(factories.Deal.State(factories.OpenedFrom(second)))

	client.AssertDatabaseCount("deals", 2)
}

func TestLeaseMustEndAfterItStarts(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal.State(factories.Accepted))
	today := date.Today(client.Context())

	deal := factories.Deal.State(factories.OpenedFrom(proposal)).Make(client.Context(), func(d *models.Deal) {
		d.LeaseStart = &today
		d.LeaseEnd = new(today.AddDays(-1))
	})

	err := model.Create(client.Context(), &deal)
	if db.FailureOf(err) != db.CheckViolation {
		t.Fatalf("lease ending before it starts: got %v, want a check violation", err)
	}
}

func TestMilestonePositionsAreUniquePerDeal(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal.State(factories.Accepted))
	deal := client.Create(factories.Deal.State(factories.OpenedFrom(proposal)))
	client.Create(factories.Milestone.For("deal", deal))

	duplicate := factories.Milestone.For("deal", deal).Make(client.Context())

	err := model.Create(client.Context(), &duplicate)
	if db.FailureOf(err) != db.UniqueViolation {
		t.Fatalf("two milestones at position 1: got %v, want a unique violation", err)
	}
}
