package agreements

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/deals"
	"app/models"
)

// AgreementForm is a new version of the agreement. Version is the one it was edited from.
type AgreementForm struct {
	Version          int64            `json:"version"`
	CommencementDate *date.Date       `json:"commencement_date"`
	Milestones       []Milestone      `json:"milestones"`
	Responsibilities []Responsibility `json:"responsibilities"`
	Note             string           `json:"note"`

	// constructionMonths comes from the accepted proposal, and the milestones have to fit it.
	constructionMonths int64
}

func (f *AgreementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Version, rule.Required),
		rule.Field(&f.CommencementDate, rule.Required, rule.AfterToday),
		rule.Field(&f.Milestones, rule.Required, rule.Max(20), rule.Func(inOrder), endingIn(f.constructionMonths)),
		rule.Field(&f.Responsibilities, rule.Required, rule.Max(30)),
		rule.Field(&f.Note, rule.Max(1000)),
	)
}

func (f *AgreementForm) terms() models.AgreementTerms {
	milestones := make([]models.PlannedMilestone, len(f.Milestones))
	for i, milestone := range f.Milestones {
		milestones[i] = models.PlannedMilestone(milestone)
	}
	responsibilities := make([]models.Responsibility, len(f.Responsibilities))
	for i, responsibility := range f.Responsibilities {
		responsibilities[i] = models.Responsibility(responsibility)
	}

	return models.AgreementTerms{
		CommencementDate: f.CommencementDate,
		Milestones:       db.NewJSON(milestones),
		Responsibilities: db.NewJSON(responsibilities),
	}
}

type Milestone struct {
	Name  string `json:"name"`
	Month int64  `json:"month"`
}

func (m *Milestone) Rules() validation.Rules {
	return validation.For(m,
		rule.Field(&m.Name, rule.Required, rule.Max(100)),
		rule.Field(&m.Month, rule.Required, rule.Min(1)),
	)
}

type Responsibility struct {
	Task  string       `json:"task"`
	Party models.Party `json:"party"`
}

func (p *Responsibility) Rules() validation.Rules {
	return validation.For(p,
		rule.Field(&p.Task, rule.Required, rule.Max(255)),
		rule.Field(&p.Party, rule.Required, rule.In(models.PartyOwner, models.PartyDeveloper, models.PartyBoth)),
	)
}

func inOrder(_ context.Context, field validation.Field) error {
	milestones, _ := field.Value.([]Milestone)
	for i := 1; i < len(milestones); i++ {
		if milestones[i].Month < milestones[i-1].Month {
			return field.Fail("Put the milestones in the order they fall due.")
		}
	}

	return nil
}

// endingIn holds the last milestone to the construction time the owner accepted.
func endingIn(months int64) rule.Func {
	return func(_ context.Context, field validation.Field) error {
		milestones, _ := field.Value.([]Milestone)
		if len(milestones) > 0 && milestones[len(milestones)-1].Month != months {
			return field.Fail(fmt.Sprintf("The last milestone has to fall in month %d, when construction is due to finish.", months))
		}

		return nil
	}
}

// Update puts a new version of the agreement to the other side.
func Update(r *web.Request) *web.Response {
	deal, err := deals.FromRoute(r)
	if err != nil {
		return web.Fail(err)
	}
	proposal, err := model.Find[models.Proposal](r, deal.ProposalID)
	if err != nil {
		return web.Fail(err)
	}

	form := AgreementForm{constructionMonths: proposal.ConstructionMonths}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	agreement, err := actions.ReviseAgreement(r, deal, models.CurrentUser(r).ID, form.Version, form.terms(), strings.TrimSpace(form.Note))
	if err != nil {
		return web.Fail(deals.Conflict(err))
	}

	return web.JSON(agreement)
}
