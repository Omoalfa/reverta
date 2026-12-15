package propertyproposals

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/proposals"
	"app/models"
	"app/policies"
)

// Index gives the owner every open proposal on their property to compare, and the accepted one once there is a
// deal. They come oldest first, so each
// keeps its place as others arrive.
func Index(r *web.Request) *web.Response {
	property, err := model.FromRoute[models.Property](r, "property")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, policies.CompareProposals(&property)); err != nil {
		return web.Fail(err)
	}

	found, err := model.Query[models.Proposal]().
		WhereEq("property_id", property.ID).
		WhereIn("status", append([]models.ProposalStatus{models.ProposalAccepted}, models.OpenProposalStatuses...)).
		With("developer").
		OrderBy("created_at").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	views := make([]proposals.ProposalView, len(found))
	for i, proposal := range found {
		views[i] = proposals.WithDeveloper(proposal)
	}

	return web.JSON(map[string]any{"data": views})
}
