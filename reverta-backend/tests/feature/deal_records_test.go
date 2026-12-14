package feature_test

import (
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestDealKeepsItsDocumentsActivityAndMilestoneEvidence(t *testing.T) {
	client := tests.New(t)
	deal := createDeal(client)
	client.Create(factories.Milestone.For("deal", deal), func(m *models.Milestone) {
		m.Evidence = db.NewJSON([]models.File{
			{Key: "01JF8ZQ4C9V7XW2N3B5M6K7P8A", OriginalName: "foundation-1.jpg", Mime: "image/jpeg"},
			{Key: "01JF8ZQ4C9V7XW2N3B5M6K7P8B", OriginalName: "foundation-2.jpg", Mime: "image/jpeg"},
		})
	})
	deal.Documents = db.NewJSON([]models.File{
		{Key: "01JF8ZQ4C9V7XW2N3B5M6K7P8C", Type: models.SignedAgreement, OriginalName: "agreement.pdf", Mime: "application/pdf"},
	})
	if err := model.Save(client.Context(), &deal); err != nil {
		t.Fatal(err)
	}
	client.Create(factories.ActivityLog, func(a *models.ActivityLog) {
		a.DealID = deal.ID
		a.ActorID = &deal.OwnerID
	})

	loaded, err := model.Query[models.Deal]().With("activity.actor", "milestones").Find(client.Context(), deal.ID)
	if err != nil {
		t.Fatal(err)
	}

	if len(loaded.Documents.V) != 1 || loaded.Documents.V[0].Type != models.SignedAgreement {
		t.Errorf("documents = %+v, want one signed agreement", loaded.Documents.V)
	}
	if len(loaded.Activity) != 1 || loaded.Activity[0].Actor.ID != deal.OwnerID {
		t.Errorf("activity = %+v, want one entry by the landowner %d", loaded.Activity, deal.OwnerID)
	}
	if len(loaded.Milestones) != 1 || len(loaded.Milestones[0].Evidence.V) != 2 {
		t.Errorf("want one milestone with two evidence files, got %+v", loaded.Milestones)
	}
}

func TestSystemActivityKeepsItsDetail(t *testing.T) {
	client := tests.New(t)
	deal := createDeal(client)
	logged := client.Create(factories.ActivityLog, func(a *models.ActivityLog) {
		a.DealID = deal.ID
		a.Action = "deal_handed_over"
		a.Detail = db.NewJSON(map[string]any{"lease_end": "2051-03-01"})
	})

	loaded, err := model.Query[models.ActivityLog]().Find(client.Context(), logged.ID)
	if err != nil {
		t.Fatal(err)
	}

	if loaded.ActorID != nil {
		t.Errorf("system activity actor = %d, want none", *loaded.ActorID)
	}
	if loaded.Detail.V["lease_end"] != "2051-03-01" {
		t.Errorf("detail = %v, want lease_end 2051-03-01", loaded.Detail.V)
	}
}
