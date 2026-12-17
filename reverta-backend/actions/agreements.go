package actions

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrAgreementMovedOn   = errors.New("the agreement has a newer version")
	ErrAgreementUnchanged = errors.New("the revision changes nothing")
	ErrNoCommencementDate = errors.New("the agreement has no commencement date yet")
	ErrCommencementPassed = errors.New("the agreement's commencement date isn't in the future")
)

// defaultMilestones are the stages of every build, in order.
var defaultMilestones = []string{"Approvals obtained", "Foundation", "Structure", "Finishing", "Ready for leasing"}

// draftAgreement is Reverta's neutral starting point for the two sides, filled in from the accepted proposal.
func draftAgreement(ctx context.Context, deal models.Deal, property models.Property, proposal models.Proposal) models.Agreement {
	// Spread evenly and rounded up, so the last falls when construction should finish.
	stages := int64(len(defaultMilestones))
	milestones := make([]models.PlannedMilestone, stages)
	for i, name := range defaultMilestones {
		milestones[i] = models.PlannedMilestone{Name: name, Month: (proposal.ConstructionMonths*int64(i+1) + stages - 1) / stages}
	}

	terms := models.AgreementTerms{
		Milestones:       db.NewJSON(milestones),
		Responsibilities: db.NewJSON(defaultResponsibilities(property)),
	}
	agreement := models.Agreement{DealID: deal.ID, AgreementTerms: terms, Version: 1}
	agreement.Record(date.Now(ctx), models.AgreementEvent{Type: models.AgreementEventDrafted, Terms: &terms})

	return agreement
}

// defaultResponsibilities give the developer every cost and task of the development, as the agreement's own clauses do. The
// owner's only one is to have the property free in time.
func defaultResponsibilities(property models.Property) []models.Responsibility {
	tasks := []string{
		"Pay all costs of the development, including labour, materials, professional fees and supervision",
		"Obtain and pay for all building approvals and permits",
	}
	if property.DevelopmentType == models.Rebuild {
		tasks = append(tasks, "Demolish the existing building and clear the site")
	}
	tasks = append(tasks,
		"Put right any defects found when the finished building is inspected",
		"Pay all taxes, levies and charges on the construction, letting and running of the building",
		"Repair and maintain the building and its common areas throughout the lease",
	)

	responsibilities := make([]models.Responsibility, len(tasks))
	for i, task := range tasks {
		responsibilities[i] = models.Responsibility{Task: task, Party: models.PartyDeveloper}
	}
	if property.SiteCondition == models.ExistingBuilding {
		responsibilities = append(responsibilities, models.Responsibility{
			Task: "Make sure no tenancy, with its notice period, runs past the commencement date", Party: models.PartyOwner,
		})
	}

	return responsibilities
}

// ReviseAgreement puts forward a new version of the agreement. Its author agrees to it by sending it, and the other
// side has to agree again. version is the one the author was editing. Nothing changes while a signed copy is on file.
func ReviseAgreement(ctx context.Context, deal models.Deal, actorID, version int64, terms models.AgreementTerms, note string) (models.Agreement, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Agreement, error) {
		deal, agreement, err := lockAgreement(ctx, deal.ID, version)
		if err != nil {
			return agreement, err
		}
		if len(deal.Documents.V) > 0 {
			return agreement, ErrSignedCopyOnFile
		}
		if agreement.AgreementTerms.Equal(terms) {
			return agreement, ErrAgreementUnchanged
		}

		now := date.Now(ctx)
		agreement.AgreementTerms = terms
		agreement.Version++
		agreement.OwnerAgreedAt, agreement.DeveloperAgreedAt = nil, nil
		*agreedAt(&agreement, deal, actorID) = &now
		agreement.Record(now, models.AgreementEvent{Type: models.AgreementEventRevised, By: &actorID, Terms: &terms, Note: note})
		if err := model.Save(ctx, &agreement); err != nil {
			return agreement, err
		}

		return agreement, tellOtherSide(ctx, deal, actorID, models.NotifyAgreementRevised, "There's a new version of the agreement on %q.")
	})
}

// ApproveAgreement records that one side agrees to the version they read.
func ApproveAgreement(ctx context.Context, deal models.Deal, actorID, version int64) (models.Agreement, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (models.Agreement, error) {
		deal, agreement, err := lockAgreement(ctx, deal.ID, version)
		if err != nil {
			return agreement, err
		}
		if agreement.CommencementDate == nil {
			return agreement, ErrNoCommencementDate
		}
		if !agreement.CommencementDate.After(date.Today(ctx)) {
			return agreement, ErrCommencementPassed
		}

		agreed := agreedAt(&agreement, deal, actorID)
		if *agreed != nil {
			return agreement, nil
		}

		now := date.Now(ctx)
		*agreed = &now
		agreement.Record(now, models.AgreementEvent{Type: models.AgreementEventAgreed, By: &actorID})
		if err := model.Save(ctx, &agreement); err != nil {
			return agreement, err
		}

		return agreement, tellOtherSide(ctx, deal, actorID, models.NotifyAgreementAgreed, "The other side agreed to your version of the agreement on %q.")
	})
}

// agreedAt is where an agreement keeps when one side of the deal agreed to it.
func agreedAt(agreement *models.Agreement, deal models.Deal, actorID int64) **time.Time {
	if actorID == deal.OwnerID {
		return &agreement.OwnerAgreedAt
	}

	return &agreement.DeveloperAgreedAt
}

// lockAgreement locks the agreement for someone who read this version of it.
func lockAgreement(ctx context.Context, dealID, version int64) (models.Deal, models.Agreement, error) {
	deal, agreement, err := lockTalks(ctx, dealID)
	if err == nil && agreement.Version != version {
		err = ErrAgreementMovedOn
	}

	return deal, agreement, err
}

// lockTalks locks the deal before its agreement, so the talks can't end halfway through a change.
func lockTalks(ctx context.Context, dealID int64) (models.Deal, models.Agreement, error) {
	deal, err := model.Query[models.Deal]().LockForUpdate().Find(ctx, dealID)
	if err != nil {
		return deal, models.Agreement{}, err
	}
	if deal.Status != models.DealAgreement {
		return deal, models.Agreement{}, ErrTalksOver
	}

	agreement, err := model.Query[models.Agreement]().WhereEq("deal_id", deal.ID).LockForUpdate().First(ctx)

	return deal, agreement, err
}

func tellOtherSide(ctx context.Context, deal models.Deal, actorID int64, kind, message string) error {
	other := deal.OwnerID
	if actorID == deal.OwnerID {
		other = deal.DeveloperID
	}

	return tellSide(ctx, deal, other, kind, message, dealLink(deal))
}

// tellSide notifies one side of a deal. message has a place for the property's title.
func tellSide(ctx context.Context, deal models.Deal, userID int64, kind, message, link string) error {
	property, err := model.Find[models.Property](ctx, deal.PropertyID)
	if err != nil {
		return err
	}

	return model.Create(ctx, &models.Notification{UserID: userID, Type: kind, Message: fmt.Sprintf(message, property.Title), Link: &link})
}

func dealLink(deal models.Deal) string { return fmt.Sprintf("/deals/%d", deal.ID) }
