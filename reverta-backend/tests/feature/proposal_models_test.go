package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestProposalLoadsWithPropertyAndDeveloper(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)

	loaded, err := model.Query[models.Proposal]().With("property", "developer").Find(client.Context(), proposal.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.Developer.Role != models.Developer {
		t.Errorf("developer role = %s, want developer", loaded.Developer.Role)
	}
	if loaded.Property.TitleStatus != models.TitleVerified {
		t.Errorf("property title = %s, want verified", loaded.Property.TitleStatus)
	}
	if loaded.Status != models.ProposalPending {
		t.Errorf("new proposal status = %s, want pending", loaded.Status)
	}
}

func TestDeveloperCannotHaveTwoPendingProposalsOnOneProperty(t *testing.T) {
	client := tests.New(t)
	first := client.Create(factories.Proposal)

	second := factories.Proposal.Make(client.Context(), func(p *models.Proposal) {
		p.PropertyID = first.PropertyID
		p.DeveloperID = first.DeveloperID
	})

	err := model.Create(client.Context(), &second)
	if db.FailureOf(err) != db.UniqueViolation {
		t.Fatalf("second pending proposal: got %v, want a unique violation", err)
	}
}

func TestDeveloperMayProposeAgainAfterWithdrawing(t *testing.T) {
	client := tests.New(t)
	withdrawn := client.Create(factories.Proposal.State(factories.Withdrawn))

	client.Create(factories.Proposal, func(p *models.Proposal) {
		p.PropertyID = withdrawn.PropertyID
		p.DeveloperID = withdrawn.DeveloperID
	})

	client.AssertDatabaseCount("proposals", 2)
}

func TestDifferentDevelopersMayEachProposeOnOneProperty(t *testing.T) {
	client := tests.New(t)
	property := client.Create(factories.Property.State(factories.TitleVerified))

	client.CreateMany(3, factories.Proposal.For("property", property))

	client.AssertDatabaseCount("proposals", 3)
}

func TestOwnerShareCannotExceedOneHundredPercent(t *testing.T) {
	client := tests.New(t)
	proposal := factories.Proposal.Make(client.Context(), func(p *models.Proposal) {
		p.OwnerShareBps = 10_001
	})

	err := model.Create(client.Context(), &proposal)
	if db.FailureOf(err) != db.CheckViolation {
		t.Fatalf("owner share of 100.01%%: got %v, want a check violation", err)
	}
}
