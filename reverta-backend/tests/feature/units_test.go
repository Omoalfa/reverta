package feature_test

import (
	"fmt"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/handlers/deals"
	"app/handlers/units"
	"app/models"
	"app/tests"
)

type row = map[string]any

// finishedBuilding takes a deal for two mini-flats and a shop through its last milestone. The owner gets ownerGets of the flats.
func finishedBuilding(t *testing.T, client *laraveltest.Client, ownerGets int64) (path string, made []units.UnitView, owner, developer *models.User) {
	t.Helper()
	path, milestones, owner, developer := boundDeal(t, client)
	deal, err := model.Query[models.Deal]().With("proposal").Find(client.Context(), milestones[0].DealID)
	if err != nil {
		t.Fatal(err)
	}
	deal.Proposal.Units = db.NewJSON([]models.UnitGroup{{Type: "Mini-flat", Count: 2}, {Type: "Shop", Count: 1}})
	if ownerGets > 0 {
		deal.Proposal.OwnerUnits = db.NewJSON([]models.UnitGroup{{Type: "mini-flat ", Count: ownerGets}})
	}
	if err := model.Save(client.Context(), deal.Proposal); err != nil {
		t.Fatal(err)
	}

	for _, milestone := range milestones {
		client.ActingAs(owner).GetJSON(path).AssertJSONCount("units", 0)
		addEvidence(client, developer, milestone).AssertCreated()
		client.ActingAs(developer).PostJSON(at(milestone, "submission"), nil).AssertOK()
		if err := actions.ApproveMilestone(client.Context(), milestone); err != nil {
			t.Fatal(err)
		}
	}

	return path, client.ActingAs(owner).GetJSON(path).AssertOK().JSON[deals.DealView]().Units, owner, developer
}

func unitPath(unit units.UnitView) string { return fmt.Sprintf("/api/v1/units/%d", unit.ID) }

func choose(chosen ...units.UnitView) row {
	ids := []int64{}
	for _, unit := range chosen {
		ids = append(ids, unit.ID)
	}

	return row{"unit_ids": ids}
}

func TestAFinishedBuildingGetsItsUnits(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	path, made, owner, developer := finishedBuilding(t, client, 0)

	if len(made) != 3 || made[0].Label != "Mini-flat 1" || made[1].Label != "Mini-flat 2" || made[2].Label != "Shop 1" {
		t.Errorf("units = %+v", made)
	}
	for _, unit := range made {
		if unit.ListedAt == nil || unit.ManagerID != developer.ID || unit.ForOwner || unit.RentKobo != nil {
			t.Errorf("unit = %+v", unit)
		}
	}

	// With nothing for the owner, there is nothing to choose.
	if client.ActingAs(owner).GetJSON(path).JSON[deals.DealView]().OwnerUnitsApprovedAt == nil {
		t.Error("the owner's units should be settled")
	}
	client.ActingAs(developer).PutJSON(path+"/owner-units", choose(made[0])).AssertStatus(409)
	client.ActingAs(owner).PostJSON(path+"/owner-units/approval", nil).AssertStatus(409)
}

func TestTheDeveloperChoosesTheOwnersUnits(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	path, made, owner, developer := finishedBuilding(t, client, 1)
	first, second, shop := made[0], made[1], made[2]

	for _, body := range []row{{}, choose(first, second), choose(shop), choose(first, shop), {"unit_ids": []int64{first.ID, first.ID}}, {"unit_ids": []int64{999_999}}} {
		client.ActingAs(developer).PutJSON(path+"/owner-units", body).AssertUnprocessable()
	}
	client.ActingAs(owner).PutJSON(path+"/owner-units", choose(first)).AssertForbidden()
	client.ActingAs(developer).PutJSON(path+"/owner-units", choose(first)).AssertOK().AssertJSONPath("units.0.for_owner", true).AssertJSONPath("units.2.listed_at", nil)
	client.AssertDatabaseHas("notifications", row{"user_id": owner.ID, "type": models.NotifyOwnerUnitsAssigned})
	client.ActingAs(developer).PutJSON(path+"/owner-units", choose(second)).AssertStatus(409)
	client.ActingAs(developer).PostJSON(path+"/owner-units/approval", nil).AssertForbidden()
	client.ActingAs(developer).PostJSON(path+"/owner-units/return", row{"note": "x"}).AssertForbidden()

	client.ActingAs(owner).PostJSON(path+"/owner-units/return", row{"note": ""}).AssertUnprocessable()
	client.ActingAs(owner).PostJSON(path+"/owner-units/return", row{"note": "I want the upper flat."}).AssertOK()
	client.ActingAs(owner).PostJSON(path+"/owner-units/approval", nil).AssertStatus(409)

	client.ActingAs(developer).PutJSON(path+"/owner-units", choose(second)).AssertOK().
		AssertJSONPath("units.0.for_owner", false).AssertJSONPath("units.1.for_owner", true).AssertJSONPath("owner_units_return_note", nil)
	// The developer keeps setting units up while the owner decides.
	client.ActingAs(developer).PatchJSON(unitPath(second), row{"label": "Upper flat", "rent_cycle": "year"}).AssertOK()
	client.ActingAs(owner).PatchJSON(unitPath(second), row{"label": "Mine", "rent_cycle": "year"}).AssertNotFound()

	settled := client.ActingAs(owner).PostJSON(path+"/owner-units/approval", nil).AssertOK().AssertJSONPath("units.1.manager_id", float64(owner.ID)).JSON[deals.DealView]()
	for _, unit := range settled.Units {
		if unit.ListedAt == nil {
			t.Errorf("%s should be listed", unit.Label)
		}
	}
	client.ActingAs(developer).PutJSON(path+"/owner-units", choose(first)).AssertStatus(409)
	client.ActingAs(developer).PatchJSON(unitPath(second), row{"label": "Upper flat", "rent_cycle": "year"}).AssertNotFound()
	client.ActingAs(owner).PatchJSON(unitPath(second), row{"label": "Upper flat", "rent_kobo": 90_000_000, "rent_cycle": "year"}).AssertOK()

	// Both sides see everything about every unit.
	client.ActingAs(developer).GetJSON(path).AssertJSONPath("units.1.rent_kobo", float64(90_000_000))
}

func TestAUnitIsSetUpForRent(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	path, made, owner, developer := finishedBuilding(t, client, 0)
	flat := unitPath(made[0])

	client.ActingAs(developer).PatchJSON(flat, row{"label": " Flat A ", "description": "Faces the garden.", "rent_kobo": 8_000_000, "rent_cycle": "month"}).
		AssertOK().AssertJSONPath("label", "Flat A").AssertJSONPath("description", "Faces the garden.").AssertJSONPath("rent_cycle", "month")
	client.ActingAs(owner).GetJSON(path).AssertJSONPath("units.0.rent_kobo", float64(8_000_000))

	for _, bad := range []row{
		{"label": "SHOP 1", "rent_cycle": "year"},
		{"label": "", "rent_cycle": "year"},
		{"label": "Flat A", "rent_kobo": 0, "rent_cycle": "year"},
		{"label": "Flat A", "rent_cycle": "week"},
	} {
		client.ActingAs(developer).PatchJSON(flat, bad).AssertUnprocessable()
	}
}

func TestUnitsShareTheBuildingsFacilities(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	path, made, owner, developer := finishedBuilding(t, client, 0)
	flat := unitPath(made[0])
	setting := func(names ...string) row { return row{"facilities": names} }

	client.ActingAs(owner).PutJSON(path+"/facilities", setting("Borehole")).AssertForbidden()
	client.ActingAs(developer).PutJSON(path+"/facilities", setting(string(make([]byte, 81)))).AssertUnprocessable()
	client.ActingAs(developer).PutJSON(path+"/facilities", setting(" Borehole ", "borehole", "Parking")).
		AssertOK().AssertJSONCount("units.2.facilities", 2).AssertJSONPath("units.2.facilities.0", "Borehole")

	// One unit goes its own way, and the rest keep following the building.
	client.ActingAs(developer).PatchJSON(flat, row{"label": "Flat A", "rent_cycle": "year", "facilities": []string{"Borehole", "Balcony", "Parking"}}).
		AssertOK().AssertJSONPath("own_facilities", true).AssertJSONCount("facilities", 3)
	client.ActingAs(developer).PutJSON(path+"/facilities", setting("Solar")).AssertOK().
		AssertJSONCount("units.0.facilities", 3).AssertJSONPath("units.1.facilities.0", "Solar").AssertJSONPath("units.1.own_facilities", false)

	client.ActingAs(developer).PatchJSON(flat, row{"label": "Flat A", "rent_cycle": "year", "facilities": nil}).
		AssertOK().AssertJSONPath("own_facilities", false).AssertJSONPath("facilities.0", "Solar")
}

func TestAUnitShowsPhotosAndVideos(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"), laraveltest.FakeDisk("public"))
	_, made, owner, developer := finishedBuilding(t, client, 0)
	flat := unitPath(made[0])
	mp4 := append([]byte("\x00\x00\x00\x18ftypisom\x00\x00\x02\x00isomiso2"), make([]byte, 17<<20)...) // over the limit other uploads have
	video := webtest.File{Field: "video", Name: "tour.mp4", Content: mp4}

	client.ActingAs(owner).Upload(flat+"/photos", nil, webtest.FakeImage("photo", "room.png", 80, 60)).AssertNotFound()
	client.ActingAs(developer).Upload(flat+"/photos", nil, webtest.File{Field: "photo", Name: "room.pdf", Content: pdf}).AssertUnprocessable()
	client.ActingAs(developer).Upload(flat+"/videos", nil, webtest.FakeImage("video", "room.png", 80, 60)).AssertUnprocessable()

	client.ActingAs(developer).Upload(flat+"/photos", nil, webtest.FakeImage("photo", "room.png", 80, 60)).AssertCreated().AssertJSONCount("photos", 1)
	var unit units.UnitView
	for range 3 {
		unit = client.ActingAs(developer).Upload(flat+"/videos", nil, video).AssertCreated().JSON[units.UnitView]()
	}
	client.ActingAs(developer).Upload(flat+"/videos", nil, video).AssertUnprocessable()

	gone := unit.Videos[0]
	client.Disk("public").AssertExists(gone.Path())
	client.ActingAs(owner).DeleteJSON(flat + "/videos/" + gone.Key).AssertNotFound()
	client.ActingAs(developer).DeleteJSON(flat+"/videos/"+gone.Key).AssertOK().AssertJSONCount("videos", 2).AssertJSONCount("photos", 1)
	client.Disk("public").AssertMissing(gone.Path())
	client.ActingAs(developer).DeleteJSON(flat+"/photos/"+unit.Photos[0].Key).AssertOK().AssertJSONCount("photos", 0)
}

func TestAQuietOwnerDoesNotHoldUpTheUnits(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	path, made, owner, developer := finishedBuilding(t, client, 1)
	start := time.Now()
	reminders := func() int {
		t.Helper()
		count, err := model.Query[models.Notification]().WhereEq("user_id", owner.ID).WhereEq("type", models.NotifyOwnerUnitsReminder).Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return count
	}
	afterDays := func(days int) deals.DealView {
		t.Helper()
		client.TravelTo(start.AddDate(0, 0, days))
		for range 2 {
			if err := actions.FinishUnitReviews(client.Context()); err != nil {
				t.Fatal(err)
			}
		}
		return client.ActingAs(owner).GetJSON(path).AssertOK().JSON[deals.DealView]()
	}

	// Nothing is settled while the developer hasn't chosen.
	if afterDays(20).OwnerUnitsApprovedAt != nil {
		t.Error("there was nothing to approve yet")
	}
	client.TravelTo(start)
	client.ActingAs(developer).PutJSON(path+"/owner-units", choose(made[0])).AssertOK()
	if afterDays(3); reminders() != 0 {
		t.Error("the owner was reminded too early")
	}
	if afterDays(5); reminders() != 1 {
		t.Error("the owner wasn't reminded once")
	}

	// Asking for others stops the clock, and the next choice starts it again.
	client.ActingAs(owner).PostJSON(path+"/owner-units/return", row{"note": "The other one."}).AssertOK()
	if afterDays(10).OwnerUnitsApprovedAt != nil {
		t.Error("a returned choice can't be approved")
	}
	client.ActingAs(developer).PutJSON(path+"/owner-units", choose(made[1])).AssertOK()
	if afterDays(16).OwnerUnitsApprovedAt != nil {
		t.Error("the owner still had time")
	}
	deal := afterDays(18)
	if deal.OwnerUnitsApprovedAt == nil || !deal.OwnerUnitsAutoApproved || deal.Units[1].ManagerID != owner.ID || deal.Units[0].ListedAt == nil {
		t.Errorf("the units should be settled and listed: %+v", deal.Deal)
	}
	client.AssertDatabaseHas("activity_logs", row{"deal_id": deal.ID, "actor_id": nil, "action": models.ActivityOwnerUnitsApproved})
}

func TestDocumentsMayBeLargerThanOtherUploads(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, milestones, _, developer := boundDeal(t, client)
	large := append([]byte(pdf), make([]byte, 18<<20)...)

	client.ActingAs(developer).Upload(at(milestones[0], "evidence"), nil, webtest.File{Field: "document", Name: "plans.pdf", Content: large}).AssertCreated()
}
