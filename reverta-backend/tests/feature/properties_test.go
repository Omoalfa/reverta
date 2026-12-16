package feature_test

import (
	"fmt"
	"testing"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func listing(overrides map[string]any) map[string]any {
	form := map[string]any{
		"title":            "Corner plot off Admiralty Way",
		"state":            "Lagos",
		"city":             "Lagos",
		"area":             "Lekki Phase 1",
		"address":          "14 Admiralty Way",
		"plot_size_sqm":    900,
		"intended_use":     "residential",
		"site_condition":   "bare_land",
		"development_type": "new_build",
		"description":      "Dry, fenced plot with road access on two sides.",
		"desired_terms":    "Open to a 20-year lease with an upfront payment.",
	}
	for k, v := range overrides {
		form[k] = v
	}

	return form
}

func TestLandownerListsBareLand(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client.ActingAs(&owner).PostJSON("/api/v1/properties", listing(nil)).
		AssertCreated().
		AssertJSONPath("owner_id", float64(owner.ID)).
		AssertJSONPath("site_condition", "bare_land").
		AssertJSONPath("title_status", "pending").
		AssertJSONPath("status", "listed")
}

func TestLandownerListsABuildingToRebuild(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client.ActingAs(&owner).PostJSON("/api/v1/properties", listing(map[string]any{
		"site_condition":     "existing_building",
		"development_type":   "rebuild",
		"existing_structure": "Old bungalow, to be taken down.",
	})).
		AssertCreated().
		AssertJSONPath("development_type", "rebuild").
		AssertJSONPath("existing_structure", "Old bungalow, to be taken down.")
}

func TestDevelopmentTypeMustFitTheSite(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client.ActingAs(&owner).PostJSON("/api/v1/properties", listing(map[string]any{"development_type": "renovation"})).
		AssertUnprocessable().
		AssertInvalid("development_type")

	client.ActingAs(&owner).PostJSON("/api/v1/properties", listing(map[string]any{
		"site_condition":   "existing_building",
		"development_type": "new_build",
	})).
		AssertUnprocessable().
		AssertInvalid("development_type", "existing_structure")
}

func TestListingNeedsARealState(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)

	client.ActingAs(&owner).PostJSON("/api/v1/properties", listing(map[string]any{"state": "Atlantis", "plot_size_sqm": 0})).
		AssertUnprocessable().
		AssertInvalid("state", "plot_size_sqm")
}

func TestDevelopersCannotListProperties(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))

	client.ActingAs(&developer).PostJSON("/api/v1/properties", listing(nil)).AssertForbidden()
}

func TestOwnersSeeOnlyTheirOwnProperties(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	client.CreateMany(2, factories.Property.For("owner", owner))
	someoneElses := client.Create(factories.Property)

	client.ActingAs(&owner).GetJSON("/api/v1/properties").AssertOK().AssertJSONPath("total", float64(2))
	client.ActingAs(&owner).GetJSON(fmt.Sprintf("/api/v1/properties/%d", someoneElses.ID)).AssertNotFound()
}

func TestDevelopersSeeOnlyVerifiedListings(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	verified := client.Create(factories.Property.State(factories.TitleVerified))
	pending := client.Create(factories.Property)
	client.Create(factories.Property.State(factories.TitleRejected))

	client.ActingAs(&developer).GetJSON("/api/v1/properties").
		AssertOK().
		AssertJSONPath("total", float64(1)).
		AssertJSONPath("data.0.id", float64(verified.ID))
	client.ActingAs(&developer).GetJSON(fmt.Sprintf("/api/v1/properties/%d", verified.ID)).AssertOK()
	client.ActingAs(&developer).GetJSON(fmt.Sprintf("/api/v1/properties/%d", pending.ID)).AssertNotFound()
}

func TestOwnerEditsTheirListing(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner))

	client.ActingAs(&owner).PatchJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID), listing(map[string]any{
		"state": property.State, "city": property.City, "area": property.Area, "address": property.Address, "plot_size_sqm": property.PlotSizeSqm,
		"title": "Renamed plot",
	})).
		AssertOK().
		AssertJSONPath("title", "Renamed plot")
}

func TestMovingAVerifiedListingSendsItsTitleBackForReview(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner).State(factories.TitleVerified))

	client.ActingAs(&owner).PatchJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID), listing(map[string]any{
		"state": property.State, "city": property.City, "area": property.Area, "address": property.Address,
		"plot_size_sqm": property.PlotSizeSqm + 100,
	})).
		AssertOK().
		AssertJSONPath("title_status", "pending").
		AssertJSONPath("title_note", nil)
}

func TestChangingTheAddressSendsTheTitleBackButAddingItDoesNot(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner).State(factories.TitleVerified), func(p *models.Property) { p.Address = nil })
	save := func(address string) *webtest.Response {
		return client.ActingAs(&owner).PatchJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID), listing(map[string]any{
			"state": property.State, "city": property.City, "area": property.Area, "plot_size_sqm": property.PlotSizeSqm, "address": address,
		}))
	}

	save("").AssertUnprocessable().AssertInvalid("address")
	save("3 Unity Close").AssertOK().AssertJSONPath("address", "3 Unity Close").AssertJSONPath("title_status", "verified")
	save("5 Unity Close").AssertOK().AssertJSONPath("title_status", "pending")
}

func TestDevelopersDoNotSeeTheStreetAddress(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))

	client.ActingAs(&developer).GetJSON("/api/v1/properties").AssertOK().AssertJSONMissingPath("data.0.address")
	client.ActingAs(&developer).GetJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID)).AssertOK().AssertJSONMissingPath("address")
}

func TestOthersCannotEditAListing(t *testing.T) {
	client := tests.New(t)
	stranger := client.Create(factories.User)
	property := client.Create(factories.Property)

	client.ActingAs(&stranger).PatchJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID), listing(nil)).
		AssertNotFound()
}

func TestListingInADealIsLocked(t *testing.T) {
	client := tests.New(t)
	owner := client.Create(factories.User)
	property := client.Create(factories.Property.For("owner", owner), func(p *models.Property) {
		p.Status = models.PropertyInDeal
	})

	client.ActingAs(&owner).PatchJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID), listing(nil)).
		AssertForbidden()

	unchanged, err := model.Find[models.Property](client.Context(), property.ID)
	if err != nil {
		t.Fatal(err)
	}
	if unchanged.Title != property.Title {
		t.Errorf("locked listing was edited: title = %q", unchanged.Title)
	}
}

func TestDevelopersFilterListingsByLocation(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	abuja := client.Create(factories.Property.State(factories.TitleVerified), func(p *models.Property) {
		p.State, p.City, p.Area = "FCT", "Abuja", "Wuse 2"
	})
	client.Create(factories.Property.State(factories.TitleVerified), func(p *models.Property) {
		p.State, p.City, p.Area = "Lagos", "Lagos", "Ikoyi"
	})
	client.Create(factories.Property, func(p *models.Property) {
		p.State, p.City, p.Area = "FCT", "Abuja", "Gwarinpa"
	})

	// The portal filters as the developer types, so the start of a city's name is enough.
	for _, city := range []string{"abuja", "abu"} {
		client.ActingAs(&developer).GetJSON("/api/v1/properties?state=FCT&city="+city).
			AssertOK().
			AssertJSONPath("total", float64(1)).
			AssertJSONPath("data.0.id", float64(abuja.ID))
	}
}

func TestDevelopersCannotFilterTheirWayToUnverifiedListings(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	client.Create(factories.Property)

	client.ActingAs(&developer).GetJSON("/api/v1/properties?title_status=pending").
		AssertOK().
		AssertJSONPath("total", float64(0))
}

func TestListingsFilterByUseDevelopmentAndSize(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	listed := func(use models.IntendedUse, sqm int64, states ...func(*models.Property)) int64 {
		property := client.Create(factories.Property.State(factories.TitleVerified), func(p *models.Property) {
			p.IntendedUse, p.PlotSizeSqm = use, sqm
			for _, state := range states {
				state(p)
			}
		})
		return property.ID
	}
	small := listed(models.Residential, 500)
	medium := listed(models.Commercial, 1000)
	large := listed(models.Residential, 2000, func(p *models.Property) {
		p.SiteCondition, p.DevelopmentType = models.ExistingBuilding, models.Renovation
		p.ExistingStructure = new("A two-storey block")
	})

	for query, want := range map[string][]int64{
		"intended_use=commercial":              {medium},
		"development_type=renovation":          {large},
		"min_sqm=1000":                         {medium, large},
		"max_sqm=1000":                         {small, medium},
		"min_sqm=600&max_sqm=1500":             {medium},
		"intended_use=residential&max_sqm=600": {small},
		"min_sqm=1500&max_sqm=600":             {},
		// Bad and blank values are ignored.
		"intended_use=castle&min_sqm=big": {small, medium, large},
		"min_sqm=&max_sqm=-5":             {small, medium, large},
	} {
		t.Run(query, func(t *testing.T) {
			res := client.ActingAs(&developer).GetJSON("/api/v1/properties?"+query).
				AssertOK().
				AssertJSONPath("total", float64(len(want)))
			for _, id := range want {
				res.AssertSee(fmt.Sprintf(`"id":%d,`, id))
			}
		})
	}
}

func TestDevelopersSeeHowManyProposalsAListingHas(t *testing.T) {
	client := tests.New(t)
	developer := client.Create(factories.User.State(factories.AsDeveloper))
	property := client.Create(factories.Property.State(factories.TitleVerified))
	client.CreateMany(2, factories.Proposal.For("property", property))
	client.Create(factories.Proposal.For("property", property).State(factories.Withdrawn))

	client.ActingAs(&developer).GetJSON(fmt.Sprintf("/api/v1/properties/%d", property.ID)).
		AssertOK().
		AssertJSONPath("proposals_count", float64(2)).
		AssertJSONMissingPath("proposals")
}
