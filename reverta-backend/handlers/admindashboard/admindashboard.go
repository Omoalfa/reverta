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
	books, err := models.TakeBooks(r)
	if err != nil {
		return web.Fail(err)
	}
	disputes, err := model.Query[models.Payment]().WhereNotNull("disputed_at").WhereNull("dispute_closed_at").Count(r)
	if err != nil {
		return web.Fail(err)
	}

	reports, err := models.ReportedCopies().Count(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Dashboard", inertia.Props{
		"stats": map[string]any{
			"awaiting_review": awaitingReview,
			"live_deals":      liveDeals,
			"in_escrow_kobo":  books.InEscrowKobo,
			"disputes":        disputes,
			"copy_reports":    reports,
		},
	})
}
