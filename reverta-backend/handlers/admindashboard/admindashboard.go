package admindashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	awaitingReview, err := model.Query[models.Property]().WhereEq("title_status", models.TitlePending).Count(r)
	if err != nil {
		return web.Fail(err)
	}
	liveDeals, err := model.Query[models.Deal]().
		WhereIn("status", []models.DealStatus{models.DealActive, models.DealConstruction, models.DealLeasing}).
		Count(r)
	if err != nil {
		return web.Fail(err)
	}
	awaitingDeposit, err := model.Query[models.EscrowHold]().WhereEq("status", models.EscrowAwaitingDeposit).Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"stats": map[string]int{
			"awaiting_review":  awaitingReview,
			"live_deals":       liveDeals,
			"awaiting_deposit": awaitingDeposit,
		},
	})
}
