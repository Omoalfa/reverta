package feature_test

import (
	"fmt"
	"maps"
	"testing"

	"go.laravel.com/factory"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func offer(changes map[string]any) map[string]any {
	form := map[string]any{
		"lease_years":      25,
		"development_plan": "Twelve flats over three floors, with a borehole and solar power.",
		"units": []map[string]any{
			{"type": "2-bed flat", "count": 8},
			{"type": "Shop", "count": 4},
		},
		"floors":               3,
		"construction_months":  18,
		"upfront_payment_kobo": 2_000_000_000,
		"owner_share_bps":      3000,
	}
	maps.Copy(form, changes)

	return form
}

func TestDeveloperSubmitsAProposal(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))

	client.ActingAs(&developer).PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(nil)).
		AssertCreated().
		AssertJSONPath("status", "pending").
		AssertJSONPath("upfront_payment_kobo", float64(2_000_000_000)).
		AssertJSONPath("developer_id", float64(developer.ID)).
		AssertJSONPath("floors", float64(3)).
		AssertJSONPath("units.0.type", "2-bed flat").
		AssertJSONPath("units.0.count", float64(8)).
		AssertJSONPath("units.1.type", "Shop")

	client.AssertDatabaseHas("notifications", map[string]any{
		"user_id": property.OwnerID,
		"type":    models.NotifyProposalReceived,
		"link":    fmt.Sprintf("/owner/properties/%d/proposals/%d", property.ID, onlyProposal(t, client).ID),
	})
}

func TestAProposalMayOfferNothingUpfront(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))

	client.ActingAs(&developer).
		PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(map[string]any{"upfront_payment_kobo": 0})).
		AssertCreated()
}

func TestProposalTermsAreChecked(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))

	for name, tt := range map[string]struct {
		field string
		value any
	}{
		"lease over 99 years": {"lease_years", 100},
		"no plan":             {"development_plan", ""},
		"no units":            {"units", []map[string]any{}},

		"upfront payment left out":          {"upfront_payment_kobo", nil},
		"negative payment":                  {"upfront_payment_kobo", -1},
		"no floors":                         {"floors", 0},
		"share over 100%":                   {"owner_share_bps", 10_001},
		"building for longer than 10 years": {"construction_months", 121},
	} {
		t.Run(name, func(t *testing.T) {
			client.ActingAs(&developer).
				PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(map[string]any{tt.field: tt.value})).
				AssertInvalid(tt.field)
		})
	}

	client.ActingAs(&developer).
		PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(map[string]any{"lease_years": 1, "construction_months": 12})).
		AssertInvalidMessage("construction_months", "Construction must finish before the lease ends.")
	client.AssertDatabaseCount("proposals", 0)
}

func TestDeveloperHasOnePendingProposalPerProperty(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))
	path := fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID)
	first := client.Create(factories.Proposal.For("property", property).For("developer", developer))

	client.ActingAs(&developer).PostJSON(path, offer(nil)).AssertStatus(409)
	client.AssertDatabaseCount("proposals", 1)

	client.ActingAs(&developer).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/withdrawal", first.ID), nil).AssertOK()
	client.ActingAs(&developer).PostJSON(path, offer(nil)).AssertCreated()
}

func TestProposalsNeedAnOpenListing(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	unverified := client.Create(factories.Property)
	inDeal := client.Create(factories.Property.State(factories.TitleVerified), func(p *models.Property) {
		p.Status = models.PropertyInDeal
	})

	for _, property := range []models.Property{unverified, inDeal} {
		client.ActingAs(&developer).
			PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(nil)).
			AssertNotFound()
	}
}

func TestOwnersCannotSubmitProposals(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	stranger := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner).State(factories.TitleVerified))
	path := fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID)

	client.ActingAs(&owner).PostJSON(path, offer(nil)).AssertForbidden()
	client.ActingAs(&stranger).PostJSON(path, offer(nil)).AssertNotFound()
	client.ActingAs(&owner).GetJSON("/api/v1/proposals").AssertForbidden()
}

func TestDevelopersSeeOnlyTheirOwnProposals(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified, factories.WithTitleDocuments))
	client.Create(factories.Proposal.For("property", property))
	mine := client.Create(factories.Proposal.For("property", property).For("developer", developer).State(factories.Rejected))

	res := client.ActingAs(&developer).GetJSON("/api/v1/proposals").
		AssertOK().
		AssertJSONPath("total", float64(1)).
		AssertJSONPath("data.0.id", float64(mine.ID)).
		AssertJSONPath("data.0.status", "rejected").
		AssertJSONPath("data.0.property.title", property.Title).
		AssertJSONMissingPath("data.0.property.documents")
	for _, document := range property.Documents.V {
		res.AssertDontSee(document.Key)
	}
}

func TestOnlyAPendingProposalCanBeWithdrawn(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	accepted := client.Create(factories.Proposal.For("developer", developer).State(factories.Accepted))

	client.ActingAs(&developer).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/withdrawal", accepted.ID), nil).AssertStatus(409)
	client.AssertDatabaseHas("proposals", map[string]any{"id": accepted.ID, "status": models.ProposalAccepted})
}

func TestNobodyWithdrawsSomeoneElsesProposal(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	rival := client.Create(factories.User.State(factories.AsDeveloper))

	client.ActingAs(&rival).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/withdrawal", proposal.ID), nil).AssertNotFound()
	client.AssertDatabaseHas("proposals", map[string]any{"id": proposal.ID, "status": models.ProposalPending})
}

func TestAListingShowsTheDeveloperTheirOwnPendingProposal(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))
	path := fmt.Sprintf("/api/v1/properties/%d", property.ID)
	client.Create(factories.Proposal.For("property", property))

	client.ActingAs(&developer).GetJSON(path).AssertOK().AssertJSONMissingPath("my_proposal")

	mine := client.Create(factories.Proposal.For("property", property).For("developer", developer))
	client.ActingAs(&developer).GetJSON(path).AssertOK().AssertJSONPath("my_proposal.id", float64(mine.ID))
}

func TestUnitsAreCheckedOneByOne(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))

	for name, tt := range map[string]struct {
		field string
		units []map[string]any
	}{
		"no type":        {"units.1.type", []map[string]any{{"type": "Shop", "count": 2}, {"type": "", "count": 3}}},
		"no count":       {"units.0.count", []map[string]any{{"type": "Shop", "count": 0}}},
		"the same twice": {"units", []map[string]any{{"type": "Shop", "count": 2}, {"type": "shop ", "count": 3}}},
	} {
		t.Run(name, func(t *testing.T) {
			client.ActingAs(&developer).
				PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(map[string]any{"units": tt.units})).
				AssertInvalid(tt.field)
		})
	}
}

func TestAProposalIsNegotiatedInPlace(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.For("owner", owner).State(factories.TitleVerified))

	client.ActingAs(&developer).PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(nil)).
		AssertCreated().
		AssertJSONPath("version", float64(1)).
		AssertJSONPath("history.0.type", "submitted")
	proposal := onlyProposal(t, client)
	path := fmt.Sprintf("/api/v1/proposals/%d", proposal.ID)

	client.ActingAs(&owner).PostJSON(path+"/change-requests", map[string]any{"version": 1, "note": "Make it 20 years and I'm in."}).
		AssertOK().
		AssertJSONPath("status", "changes_requested").
		AssertJSONPath("version", float64(1))
	client.AssertDatabaseHas("notifications", map[string]any{
		"user_id": developer.ID,
		"type":    models.NotifyProposalChangesRequested,
		"link":    fmt.Sprintf("/dev/proposals/%d", proposal.ID),
	})

	client.ActingAs(&developer).PutJSON(path, offer(map[string]any{"version": 1, "lease_years": 20})).
		AssertOK().
		AssertJSONPath("status", "pending").
		AssertJSONPath("version", float64(2)).
		AssertJSONPath("lease_years", float64(20))
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": owner.ID, "type": models.NotifyProposalRevised})

	for _, user := range []models.User{owner, developer} {
		client.ActingAs(&user).GetJSON(path).
			AssertOK().
			AssertJSONPath("property.title", property.Title).
			AssertJSONPath("history.0.terms.lease_years", float64(25)).
			AssertJSONPath("history.1.note", "Make it 20 years and I'm in.").
			AssertJSONPath("history.2.type", "revised").
			AssertJSONPath("history.2.version", float64(2)).
			AssertJSONPath("history.2.terms.lease_years", float64(20)).
			AssertJSONPath("history.2.terms.units.0.type", "2-bed flat")
	}
	client.AssertDatabaseCount("proposals", 1)
}

func onlyProposal(t *testing.T, client *laraveltest.Client) models.Proposal {
	t.Helper()
	proposal, err := model.Query[models.Proposal]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return proposal
}

func ownerOf(t *testing.T, client *laraveltest.Client, proposal models.Proposal) *models.User {
	t.Helper()
	owner, err := model.Query[models.User]().Find(client.Context(), proposal.Property.OwnerID)
	if err != nil {
		t.Fatal(err)
	}

	return &owner
}

func TestNeitherSideActsOnAnOldVersion(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	path := fmt.Sprintf("/api/v1/proposals/%d", proposal.ID)

	client.ActingAs(proposal.Developer).PutJSON(path, offer(map[string]any{"version": 1})).AssertOK()

	client.ActingAs(proposal.Developer).PutJSON(path, offer(map[string]any{"version": 1, "lease_years": 9})).AssertStatus(409)
	owner := ownerOf(t, client, proposal)
	client.ActingAs(owner).PostJSON(path+"/change-requests", map[string]any{"version": 1, "note": "Shorter, please."}).AssertStatus(409)
	client.AssertDatabaseHas("proposals", map[string]any{"id": proposal.ID, "version": 2, "lease_years": 25, "status": "pending"})
}

func TestARevisionMustChangeSomething(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))

	client.ActingAs(&developer).PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(nil)).AssertCreated()
	proposal := onlyProposal(t, client)
	path := fmt.Sprintf("/api/v1/proposals/%d", proposal.ID)

	client.ActingAs(&developer).PutJSON(path, offer(map[string]any{"version": 1})).AssertStatus(409)
	client.ActingAs(&developer).PutJSON(path, offer(nil)).AssertInvalid("version")
	client.ActingAs(&developer).PutJSON(path, offer(map[string]any{"version": 1, "floors": 0})).AssertInvalid("floors")
	client.AssertDatabaseHas("proposals", map[string]any{"id": proposal.ID, "version": 1})
}

func TestAProposalWithChangesRequestedIsStillOpen(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal.State(factories.ChangesRequested))
	listing := fmt.Sprintf("/api/v1/properties/%d", proposal.PropertyID)

	client.ActingAs(proposal.Developer).PostJSON(listing+"/proposals", offer(nil)).AssertStatus(409)
	client.ActingAs(proposal.Developer).GetJSON(listing).
		AssertJSONPath("my_proposal.status", "changes_requested").
		AssertJSONPath("proposals_count", float64(1))
	owner := ownerOf(t, client, proposal)
	client.ActingAs(owner).GetJSON(listing).AssertJSONPath("proposals_count", float64(0))

	client.ActingAs(proposal.Developer).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/withdrawal", proposal.ID), nil).
		AssertOK().
		AssertJSONPath("history.1.type", "withdrawn")
}

func TestClosedProposalsStayAsTheyAre(t *testing.T) {
	client := tests.New(t)
	for _, state := range []func(*factory.Faker, *models.Proposal){factories.Accepted, factories.Rejected, factories.Withdrawn} {
		proposal := client.Create(factories.Proposal.State(state))
		path := fmt.Sprintf("/api/v1/proposals/%d", proposal.ID)
		owner := ownerOf(t, client, proposal)

		client.ActingAs(proposal.Developer).PutJSON(path, offer(map[string]any{"version": 1})).AssertStatus(409)
		client.ActingAs(owner).PostJSON(path+"/change-requests", map[string]any{"version": 1, "note": "One more thing."}).AssertStatus(409)
		client.AssertDatabaseHas("proposals", map[string]any{"id": proposal.ID, "version": 1, "status": proposal.Status})
	}
}

func TestEachSideHasItsOwnPartInANegotiation(t *testing.T) {
	client := tests.New(t)
	proposal := client.Create(factories.Proposal)
	owner := ownerOf(t, client, proposal)
	rival := client.Create(factories.User.State(factories.AsDeveloper))
	path := fmt.Sprintf("/api/v1/proposals/%d", proposal.ID)
	note := map[string]any{"version": 1, "note": "Shorter, please."}

	client.ActingAs(owner).PutJSON(path, offer(map[string]any{"version": 1})).AssertForbidden()
	client.ActingAs(proposal.Developer).PostJSON(path+"/change-requests", note).AssertForbidden()
	client.ActingAs(owner).PostJSON(path+"/change-requests", map[string]any{"version": 1, "note": ""}).AssertInvalid("note")

	client.ActingAs(&rival).GetJSON(path).AssertNotFound()
	client.ActingAs(&rival).PutJSON(path, offer(map[string]any{"version": 1})).AssertNotFound()
	client.ActingAs(&rival).PostJSON(path+"/change-requests", note).AssertNotFound()
}

func TestOwnersCompareOpenProposals(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner).State(factories.TitleVerified))
	first := client.Create(factories.Proposal.For("property", property))
	second := client.Create(factories.Proposal.For("property", property).State(factories.ChangesRequested))
	client.Create(factories.Proposal.For("property", property).State(factories.Withdrawn))
	client.Create(factories.Proposal)
	path := fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID)

	client.ActingAs(&owner).GetJSON(path).
		AssertOK().
		AssertJSONPath("data.0.id", float64(first.ID)).
		AssertJSONPath("data.0.developer.name", first.Developer.Name).
		AssertJSONPath("data.1.id", float64(second.ID)).
		AssertJSONMissingPath("data.2").
		AssertDontSee(first.Developer.Email).
		AssertDontSee(first.Developer.Phone)

	client.ActingAs(&owner).GetJSON(fmt.Sprintf("/api/v1/proposals/%d", first.ID)).
		AssertOK().
		AssertJSONPath("developer.name", first.Developer.Name).
		AssertDontSee(first.Developer.Email)

	stranger := client.Create(factories.User)
	client.ActingAs(first.Developer).GetJSON(path).AssertForbidden()
	client.ActingAs(&stranger).GetJSON(path).AssertNotFound()
}

func TestAProposalMayGiveTheOwnerUnits(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))
	path := fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID)
	giving := func(units ...map[string]any) map[string]any {
		return offer(map[string]any{
			"units":           []map[string]any{{"type": "Studio flat", "count": 3}, {"type": "2-bed flat", "count": 6}},
			"owner_units":     units,
			"owner_share_bps": 0,
		})
	}

	client.ActingAs(&developer).PostJSON(path, giving(map[string]any{"type": "Studio flat", "count": 4})).
		AssertInvalidMessage("owner_units", `The building has 3 of "Studio flat", so the owner can't get 4.`)
	client.ActingAs(&developer).PostJSON(path, giving(map[string]any{"type": "Shop", "count": 1})).
		AssertInvalidMessage("owner_units", `The building has no "Shop".`)
	client.ActingAs(&developer).PostJSON(path, giving(map[string]any{"type": "Studio flat", "count": 2}, map[string]any{"type": "studio flat", "count": 2})).
		AssertInvalid("owner_units")

	client.ActingAs(&developer).PostJSON(path, giving(map[string]any{"type": "Studio flat", "count": 3})).
		AssertCreated().
		AssertJSONPath("owner_units.0.type", "Studio flat").
		AssertJSONPath("owner_units.0.count", float64(3)).
		AssertJSONPath("history.0.terms.owner_units.0.count", float64(3))
}

func TestAProposalMayOfferOnlyAnUpfrontPayment(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))

	client.ActingAs(&developer).
		PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(map[string]any{"owner_share_bps": 0})).
		AssertCreated().
		AssertJSONPath("owner_share_bps", float64(0)).
		AssertJSONMissingPath("owner_units.0")
}

func TestAProposalMayOfferOnlyTheBuilding(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))

	client.ActingAs(&developer).
		PostJSON(fmt.Sprintf("/api/v1/properties/%d/proposals", property.ID), offer(map[string]any{
			"lease_years": 5, "upfront_payment_kobo": 0, "owner_share_bps": 0,
		})).
		AssertCreated().
		AssertJSONPath("upfront_payment_kobo", float64(0))
}
