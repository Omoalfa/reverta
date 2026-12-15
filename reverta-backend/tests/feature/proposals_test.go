package feature_test

import (
	"fmt"
	"maps"
	"testing"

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
		"link":    fmt.Sprintf("/owner/properties/%d", property.ID),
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
