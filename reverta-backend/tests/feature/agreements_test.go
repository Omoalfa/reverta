package feature_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"strings"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/documents"
	"app/models"
	"app/tests"
)

// draft is a version of the agreement that fits a build of 18 months, as openTalksOver18Months has.
func draft(client *laraveltest.Client, changes map[string]any) map[string]any {
	form := map[string]any{
		"version":           1,
		"commencement_date": date.Today(client.Context()).AddMonths(2).String(),
		"milestones":        []map[string]any{{"name": "Foundation", "month": 5}, {"name": "Ready for leasing", "month": 18}},
		"responsibilities":  []map[string]any{{"task": "Building approvals", "party": "developer"}, {"task": "Security on site", "party": "both"}},
	}
	maps.Copy(form, changes)

	return form
}

func openTalksOver18Months(t *testing.T, client *laraveltest.Client) (deal models.Deal, owner, developer *models.User) {
	t.Helper()
	property := client.Create(factories.Property.State(factories.TitleVerified), func(p *models.Property) {
		p.SiteCondition = models.ExistingBuilding
		p.DevelopmentType = models.Rebuild
		p.ExistingStructure = new("A bungalow.")
		p.Address = new("27 Bodija Road")
		p.State, p.City, p.Area = "Oyo", "Ibadan", "Bodija"
		p.PlotSizeSqm = 1200
		p.Documents = db.NewJSON([]models.File{{Type: models.Deed}, {Type: models.SurveyPlan}})
	})
	proposal := client.Create(factories.Proposal.For("property", property), func(p *models.Proposal) { p.ConstructionMonths = 18 })
	owner = ownerOf(t, client, proposal)
	client.ActingAs(owner).PostJSON(fmt.Sprintf("/api/v1/proposals/%d/acceptance", proposal.ID), map[string]any{"version": 1}).AssertOK()

	deal, err := model.Query[models.Deal]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return deal, owner, proposal.Developer
}

func TestTalksStartFromAStandardDraft(t *testing.T) {
	client := tests.New(t)
	deal, owner, developer := openTalksOver18Months(t, client)
	stranger := client.Create(factories.User)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)

	for _, side := range []*models.User{owner, developer} {
		client.ActingAs(side).GetJSON(path).
			AssertOK().
			AssertJSONPath("status", "agreement").
			AssertJSONPath("proposal.construction_months", float64(18)).
			AssertJSONPath("developer.name", developer.Name).
			AssertJSONMissingPath("developer.email").
			AssertJSONMissingPath("owner.phone").
			AssertJSONPath("agreement.version", float64(1)).
			AssertJSONPath("agreement.commencement_date", nil).
			AssertJSONPath("agreement.milestones.0.month", float64(4)).
			AssertJSONPath("agreement.milestones.4.name", "Ready for leasing").
			AssertJSONPath("agreement.milestones.4.month", float64(18)).
			AssertJSONMissingPath("agreement.checks").
			AssertJSONPath("agreement.responsibilities.2.task", "Demolish the existing building and clear the site").
			AssertJSONPath("agreement.owner_agreed_at", nil).
			AssertJSONPath("agreement.history.0.type", "drafted").
			AssertJSONPath("agreement.history.0.by", nil)
	}
	client.ActingAs(&stranger).GetJSON(path).AssertNotFound()
	client.ActingAs(&stranger).GetJSON(path + "/agreement/document").AssertNotFound()
}

func TestTheDeveloperCarriesEveryCostByDefault(t *testing.T) {
	client := tests.New(t)
	openTalksOver18Months(t, client)

	agreement, err := model.Query[models.Agreement]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, responsibility := range agreement.Responsibilities.V {
		tenancies := strings.Contains(responsibility.Task, "no tenancy")
		if (responsibility.Party == models.PartyOwner) != tenancies {
			t.Errorf("%q is given to the %s", responsibility.Task, responsibility.Party)
		}
	}
}

func TestTheDocumentIsWrittenFromTheDeal(t *testing.T) {
	client := tests.New(t)
	deal, owner, developer := openTalksOver18Months(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/agreement", deal.ID)
	write := func(change func(*models.Proposal)) string {
		proposal, err := model.Find[models.Proposal](client.Context(), deal.ProposalID)
		if err != nil {
			t.Fatal(err)
		}
		proposal.LeaseYears = 20
		proposal.Units = db.NewJSON([]models.UnitGroup{{Type: "Studio flat", Count: 3}, {Type: "Shop", Count: 4}})
		change(&proposal)
		if err := model.Save(client.Context(), &proposal); err != nil {
			t.Fatal(err)
		}

		document := client.ActingAs(developer).GetJSON(path + "/document").AssertOK().JSON[documents.Document]()
		text, err := json.Marshal(document)
		if err != nil {
			t.Fatal(err)
		}
		return string(text)
	}
	client.ActingAs(owner).PutJSON(path, draft(client, map[string]any{"commencement_date": "2099-03-31"})).AssertOK()

	full := write(func(p *models.Proposal) {
		p.UpfrontPaymentKobo = 150_000_000
		p.OwnerShareBps = 2550
		p.OwnerUnits = db.NewJSON([]models.UnitGroup{{Type: "Shop", Count: 2}})
	})
	for _, want := range []string{
		owner.Name, developer.Name, "31 March 2099", "ending on 30 March 2119", "by 30 September 2100 at the latest",
		"27 Bodija Road, Bodija, Ibadan, Oyo State", "1,200 square metres", "Deed, Survey plan", "laws of Oyo State", "twenty (20) years", "eighteen (18) months", "demolish the existing building",
		"One Million, Five Hundred Thousand Naira", "two (2) × Shop", "25.5% of all rent", "By 31 August 2099", "Security on site", "Both Parties",
	} {
		if !strings.Contains(full, want) {
			t.Errorf("the document doesn't say %q", want)
		}
	}

	bare := write(func(p *models.Proposal) {
		p.UpfrontPaymentKobo = 0
		p.OwnerShareBps = 0
		p.OwnerUnits = db.NewJSON([]models.UnitGroup{})
	})
	for _, unwanted := range []string{"premium", "Premium", "Owner’s Units", "of all rent"} {
		if strings.Contains(bare, unwanted) {
			t.Errorf("the document mentions %q, which this deal doesn't have", unwanted)
		}
	}
}

func TestBothSidesSettleTheAgreement(t *testing.T) {
	client := tests.New(t)
	deal, owner, developer := openTalksOver18Months(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/agreement", deal.ID)

	client.ActingAs(owner).PostJSON(path+"/approval", map[string]any{"version": 1}).AssertStatus(409)

	client.ActingAs(owner).PutJSON(path, draft(client, map[string]any{"note": " My tenant leaves next month. "})).
		AssertOK().
		AssertJSONPath("version", float64(2)).
		AssertJSONPath("developer_agreed_at", nil).
		AssertJSONPath("history.1.by", float64(owner.ID)).
		AssertJSONPath("history.1.note", "My tenant leaves next month.").
		AssertJSONPath("history.1.terms.milestones.0.name", "Foundation")
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": developer.ID, "type": models.NotifyAgreementRevised})

	client.ActingAs(developer).PostJSON(path+"/approval", map[string]any{"version": 1}).AssertStatus(409)
	client.ActingAs(developer).PostJSON(path+"/approval", map[string]any{"version": 2}).
		AssertOK().
		AssertJSONPath("history.2.type", "agreed")
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": owner.ID, "type": models.NotifyAgreementAgreed})

	agreement, err := model.Query[models.Agreement]().First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !agreement.IsSettled() {
		t.Errorf("agreement = %+v, want both sides agreed", agreement)
	}

	// A change by one side needs the other's word again.
	client.ActingAs(developer).PutJSON(path, draft(client, map[string]any{"version": 2, "responsibilities": []map[string]any{{"task": "Permits", "party": "developer"}}})).
		AssertOK().
		AssertJSONPath("version", float64(3)).
		AssertJSONPath("owner_agreed_at", nil)
}

func TestAgreementVersionsDontOverwriteEachOther(t *testing.T) {
	client := tests.New(t)
	deal, owner, developer := openTalksOver18Months(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/agreement", deal.ID)

	client.ActingAs(owner).PutJSON(path, draft(client, nil)).AssertOK()
	client.ActingAs(developer).PutJSON(path, draft(client, map[string]any{"responsibilities": []map[string]any{{"task": "Permits", "party": "developer"}}})).AssertStatus(409)
	client.ActingAs(developer).PutJSON(path, draft(client, map[string]any{"version": 2})).AssertStatus(409)
}

func TestAgreementTermsAreChecked(t *testing.T) {
	client := tests.New(t)
	deal, owner, _ := openTalksOver18Months(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/agreement", deal.ID)

	for field, changes := range map[string]map[string]any{
		"commencement_date":        {"commencement_date": date.Today(client.Context()).String()},
		"milestones":               {"milestones": []map[string]any{{"name": "Ready", "month": 20}}},
		"milestones.0.name":        {"milestones": []map[string]any{{"name": "", "month": 18}}},
		"responsibilities.0.party": {"responsibilities": []map[string]any{{"task": "Permits", "party": "council"}}},
	} {
		client.ActingAs(owner).PutJSON(path, draft(client, changes)).AssertInvalid(field)
	}
	client.ActingAs(owner).PutJSON(path, draft(client, map[string]any{
		"milestones": []map[string]any{{"name": "Structure", "month": 9}, {"name": "Foundation", "month": 3}, {"name": "Ready", "month": 18}},
	})).AssertInvalidMessage("milestones", "Put the milestones in the order they fall due.")
}

func TestNobodyAgreesToADateThatHasPassed(t *testing.T) {
	client := tests.New(t)
	deal, owner, developer := openTalksOver18Months(t, client)
	path := fmt.Sprintf("/api/v1/deals/%d/agreement", deal.ID)
	client.ActingAs(owner).PutJSON(path, draft(client, nil)).AssertOK()

	client.TravelTo(client.Now().AddDate(0, 3, 0))

	client.ActingAs(developer).PostJSON(path+"/approval", map[string]any{"version": 2}).AssertStatus(409)
}

func TestAnAgreementIsFixedOnceTalksEnd(t *testing.T) {
	client := tests.New(t)
	deal, owner, developer := openTalksOver18Months(t, client)
	stranger := client.Create(factories.User)
	path := fmt.Sprintf("/api/v1/deals/%d", deal.ID)
	client.ActingAs(&stranger).PutJSON(path+"/agreement", draft(client, nil)).AssertNotFound()
	client.ActingAs(&stranger).PostJSON(path+"/agreement/approval", map[string]any{"version": 1}).AssertNotFound()

	client.ActingAs(owner).PostJSON(path+"/cancellation", map[string]any{"reason": "Changed my mind."}).AssertOK()

	client.ActingAs(developer).PutJSON(path+"/agreement", draft(client, nil)).AssertStatus(409)
	client.ActingAs(developer).GetJSON(path).AssertOK().AssertJSONPath("status", "cancelled")
}
