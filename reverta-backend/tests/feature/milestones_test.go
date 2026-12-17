package feature_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/actions"
	"app/database/factories"
	"app/handlers/deals"
	"app/models"
	"app/tests"
)

// boundDeal is a signed deal with two milestones.
func boundDeal(t *testing.T, client *laraveltest.Client) (path string, milestones []models.Milestone, owner, developer *models.User) {
	t.Helper()
	deal, _, _ := openTalks(t, client)
	deal, err := model.Query[models.Deal]().With("owner", "developer").Find(client.Context(), deal.ID)
	if err != nil {
		t.Fatal(err)
	}
	deal.Status = models.DealActive
	if err := model.Save(client.Context(), &deal); err != nil {
		t.Fatal(err)
	}
	for i, name := range []string{"Approvals 100%", "Ready"} {
		milestones = append(milestones, client.Create(factories.Milestone.For("deal", deal), func(m *models.Milestone) {
			m.Name, m.Position, m.DueDate = name, int64(i+1), date.Today(client.Context())
		}))
	}

	return fmt.Sprintf("/api/v1/deals/%d", deal.ID), milestones, deal.Owner, deal.Developer
}

func at(milestone models.Milestone, rest string) string {
	return fmt.Sprintf("/api/v1/milestones/%d/%s", milestone.ID, rest)
}

func addEvidence(client *laraveltest.Client, user *models.User, milestone models.Milestone) *webtest.Response {
	return client.ActingAs(user).Upload(at(milestone, "evidence"), nil, webtest.File{Field: "document", Name: "permit.pdf", Content: pdf})
}

func TestMilestonesTakeADealToLeasing(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	path, milestones, owner, developer := boundDeal(t, client)
	first, last := milestones[0], milestones[1]

	client.ActingAs(developer).PostJSON(at(first, "submission"), nil).AssertStatus(409)
	added := addEvidence(client, developer, first).AssertCreated().AssertJSONPath("milestones.0.evidence.0.original_name", "permit.pdf").JSON[deals.DealView]()
	client.Get(localPath(t, added.Milestones[0].Evidence[0].URL)).AssertOK()

	// The owner sees nothing unfinished.
	client.ActingAs(owner).GetJSON(path).AssertOK().AssertJSONCount("milestones.0.evidence", 0)
	client.ActingAs(developer).PostJSON(at(first, "submission"), map[string]any{"note": "Permit is out."}).AssertOK().AssertJSONPath("milestones.0.status", "submitted")
	client.ActingAs(owner).GetJSON(path).AssertJSONCount("milestones.0.evidence", 1).AssertJSONPath("milestones.0.note", "Permit is out.")

	told, err := model.Query[models.Notification]().WhereEq("user_id", owner.ID).WhereEq("type", models.NotifyMilestoneSubmitted).First(client.Context())
	if err != nil || !strings.HasPrefix(told.Message, `"Approvals 100%" is ready for you to check on "`) {
		t.Errorf("message = %q (%v)", told.Message, err)
	}

	client.ActingAs(owner).PostJSON(at(first, "approval"), nil).AssertOK().AssertJSONPath("status", "construction")
	client.ActingAs(owner).PostJSON(at(first, "approval"), nil).AssertStatus(409)

	addEvidence(client, developer, last).AssertCreated()
	client.ActingAs(developer).PostJSON(at(last, "submission"), nil).AssertOK()
	client.ActingAs(owner).PostJSON(at(last, "approval"), nil).AssertOK().AssertJSONPath("status", "leasing").AssertJSONPath("property.status", "developed")
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": developer.ID, "type": models.NotifyBuildingReady})
	client.AssertDatabaseHas("activity_logs", map[string]any{"deal_id": last.DealID, "action": models.ActivityMilestoneApproved})
}

func TestTheOwnerSendsAMilestoneBack(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	path, milestones, owner, developer := boundDeal(t, client)
	first := milestones[0]
	addEvidence(client, developer, first).AssertCreated()
	client.ActingAs(owner).PostJSON(at(first, "return"), map[string]any{"note": "Too early."}).AssertStatus(409)
	client.ActingAs(developer).PostJSON(at(first, "submission"), nil).AssertOK()

	// What the owner is looking at can't change under them.
	evidence := client.ActingAs(owner).GetJSON(path).JSON[deals.DealView]().Milestones[0].Evidence[0]
	client.ActingAs(developer).DeleteJSON(at(first, "evidence/"+evidence.Key)).AssertStatus(409)
	addEvidence(client, developer, first).AssertStatus(409)

	client.ActingAs(owner).PostJSON(at(first, "return"), map[string]any{"note": ""}).AssertUnprocessable()
	client.ActingAs(owner).PostJSON(at(first, "return"), map[string]any{"note": "The stamp is missing."}).AssertOK()
	client.ActingAs(developer).GetJSON(path).AssertJSONPath("milestones.0.status", "pending").AssertJSONPath("milestones.0.return_note", "The stamp is missing.")
	client.AssertDatabaseHas("notifications", map[string]any{"user_id": developer.ID, "type": models.NotifyMilestoneReturned})

	client.ActingAs(developer).DeleteJSON(at(first, "evidence/"+evidence.Key)).AssertOK().AssertJSONCount("milestones.0.evidence", 0)
	client.Disk("local").AssertMissing(evidence.Path())
	addEvidence(client, developer, first).AssertCreated()
	client.ActingAs(developer).PostJSON(at(first, "submission"), nil).AssertOK().AssertJSONPath("milestones.0.return_note", nil)
}

func TestMilestonesGoInOrder(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, milestones, _, developer := boundDeal(t, client)

	addEvidence(client, developer, milestones[1]).AssertStatus(409)
	client.ActingAs(developer).PostJSON(at(milestones[1], "submission"), nil).AssertStatus(409)
}

func TestEachSideHasItsOwnPartInAMilestone(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	_, milestones, owner, developer := boundDeal(t, client)
	stranger := client.Create(factories.User)
	first := milestones[0]

	addEvidence(client, owner, first).AssertForbidden()
	client.ActingAs(owner).PostJSON(at(first, "submission"), nil).AssertForbidden()
	addEvidence(client, developer, first).AssertCreated()
	client.ActingAs(developer).PostJSON(at(first, "submission"), nil).AssertOK()
	client.ActingAs(developer).PostJSON(at(first, "approval"), nil).AssertForbidden()
	client.ActingAs(developer).PostJSON(at(first, "return"), map[string]any{"note": "x"}).AssertForbidden()
	client.ActingAs(&stranger).PostJSON(at(first, "approval"), nil).AssertNotFound()
}

func TestAQuietOwnerDoesNotStopTheBuild(t *testing.T) {
	client := tests.New(t, laraveltest.FakeDisk("local"))
	path, milestones, owner, developer := boundDeal(t, client)
	first := milestones[0]
	start := time.Now()
	told := func(user *models.User, kind string) int {
		t.Helper()
		count, err := model.Query[models.Notification]().WhereEq("user_id", user.ID).WhereEq("type", kind).Count(client.Context())
		if err != nil {
			t.Fatal(err)
		}
		return count
	}
	afterDays := func(days int) {
		t.Helper()
		client.TravelTo(start.AddDate(0, 0, days))
		for range 2 {
			if err := actions.FinishReviews(client.Context()); err != nil {
				t.Fatal(err)
			}
		}
	}
	addEvidence(client, developer, first).AssertCreated()
	client.ActingAs(developer).PostJSON(at(first, "submission"), nil).AssertOK()

	afterDays(3)
	if told(owner, models.NotifyMilestoneReminder) != 0 {
		t.Error("the owner was reminded too early")
	}
	afterDays(5)
	if told(owner, models.NotifyMilestoneReminder) != 1 {
		t.Error("the owner wasn't reminded once")
	}
	client.ActingAs(owner).GetJSON(path).AssertJSONPath("milestones.0.status", "submitted")

	// A return stops the clock, and the next submission starts it again.
	client.ActingAs(owner).PostJSON(at(first, "return"), map[string]any{"note": "Blurry."}).AssertOK()
	afterDays(10)
	client.ActingAs(developer).PostJSON(at(first, "submission"), nil).AssertOK()
	afterDays(16)
	client.ActingAs(owner).GetJSON(path).AssertJSONPath("milestones.0.status", "submitted")
	afterDays(18)
	client.ActingAs(owner).GetJSON(path).
		AssertJSONPath("milestones.0.status", "approved").
		AssertJSONPath("milestones.0.auto_approved", true).
		AssertJSONPath("status", "construction")
	if told(owner, models.NotifyMilestoneApproved) != 1 || told(developer, models.NotifyMilestoneApproved) != 1 {
		t.Error("each side should hear of it once")
	}
	client.AssertDatabaseHas("activity_logs", map[string]any{"action": models.ActivityMilestoneApproved, "actor_id": nil})
}
