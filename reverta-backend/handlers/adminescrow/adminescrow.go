package adminescrow

import (
	"context"
	"time"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/handlers/properties"
	"app/handlers/wallets"
	"app/models"
	"app/services"
)

// DealMoney is a payment or a hold with the deal it belongs to.
type DealMoney struct {
	DealID     int64      `json:"deal_id"`
	PropertyID int64      `json:"property_id"`
	Property   string     `json:"property"`
	Owner      string     `json:"owner"`
	Developer  string     `json:"developer"`
	AmountKobo int64      `json:"amount_kobo"`
	HoldID     int64      `json:"hold_id"`
	IsDisputed bool       `json:"is_disputed"`
	HoldStatus string     `json:"hold_status"`
	HeldUntil  *time.Time `json:"held_until"`
}

type Dispute struct {
	DealMoney
	PaymentID  int64      `json:"payment_id"`
	Gateway    string     `json:"gateway"`
	Reference  string     `json:"reference"`
	DisputedAt *time.Time `json:"disputed_at"`
	// ResolvedAt is when the bank decided. Nil while it's still deciding.
	ResolvedAt *time.Time `json:"resolved_at"`
}

// CopyReport is a signed copy that the developer says is wrong.
type CopyReport struct {
	DealID     int64                 `json:"deal_id"`
	PropertyID int64                 `json:"property_id"`
	Property   string                `json:"property"`
	Owner      string                `json:"owner"`
	Developer  string                `json:"developer"`
	Problem    *string               `json:"problem"`
	ReportedAt *time.Time            `json:"reported_at"`
	Files      []properties.FileLink `json:"files"`
}

// Index shows the money Reverta holds: whether the books balance, what needs an admin, what each deal has in escrow, and every movement.
func Index(r *web.Request) *web.Response {
	books, err := models.TakeBooks(r)
	if err != nil {
		return web.Fail(err)
	}

	disputed, err := model.Query[models.Payment]().With("escrow_hold").
		WhereNotNull("disputed_at").WhereNull("dispute_closed_at").OrderBy("disputed_at").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	held, err := model.Query[models.EscrowHold]().WhereEq("status", models.EscrowHeld).OrderBy("held_until").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	reports, err := copyReports(r)
	if err != nil {
		return web.Fail(err)
	}

	ids := []int64{}
	for _, payment := range disputed {
		ids = append(ids, payment.EscrowHold.SubjectID)
	}
	for _, hold := range held {
		ids = append(ids, hold.SubjectID)
	}
	deals, err := dealsByID(r, ids)
	if err != nil {
		return web.Fail(err)
	}

	disputes := make([]Dispute, len(disputed))
	for i, payment := range disputed {
		disputes[i] = Dispute{
			DealMoney: moneyOf(deals, *payment.EscrowHold), PaymentID: payment.ID, Gateway: payment.Gateway, Reference: payment.Reference,
			DisputedAt: payment.DisputedAt, ResolvedAt: payment.DisputeResolvedAt,
		}
	}
	holds := make([]DealMoney, len(held))
	for i, hold := range held {
		holds[i] = moneyOf(deals, hold)
	}

	wallet, err := models.RevertaWallet(r, models.EscrowWallet)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := wallets.Entries(r, wallet, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Admin/Escrow", inertia.Props{"books": books, "escrow_days": services.From(r).EscrowDays, "copy_reports": reports, "disputes": disputes, "holds": holds, "entries": entries})
}

func copyReports(r *web.Request) ([]CopyReport, error) {
	agreements, err := models.ReportedCopies().With("deal.property", "deal.owner", "deal.developer").OrderBy("copy_reported_at").Get(r)
	reports := make([]CopyReport, len(agreements))
	for i, agreement := range agreements {
		deal := agreement.Deal
		files, err := properties.DocumentLinks(r, deal.Documents.V)
		if err != nil {
			return nil, err
		}
		reports[i] = CopyReport{
			DealID: deal.ID, PropertyID: deal.PropertyID, Property: deal.Property.Title, Owner: deal.Owner.Name, Developer: deal.Developer.Name,
			Problem: agreement.CopyProblem, ReportedAt: agreement.CopyReportedAt, Files: files,
		}
	}

	return reports, err
}

func dealsByID(ctx context.Context, ids []int64) (map[int64]models.Deal, error) {
	deals, err := model.Query[models.Deal]().With("property", "owner", "developer").WhereIn("id", ids).Get(ctx)
	byID := make(map[int64]models.Deal, len(deals))
	for _, deal := range deals {
		byID[deal.ID] = deal
	}

	return byID, err
}

func moneyOf(deals map[int64]models.Deal, hold models.EscrowHold) DealMoney {
	deal := deals[hold.SubjectID]

	return DealMoney{
		DealID: deal.ID, PropertyID: deal.PropertyID, Property: deal.Property.Title, Owner: deal.Owner.Name, Developer: deal.Developer.Name,
		AmountKobo: hold.AmountKobo, HoldID: hold.ID, HoldStatus: string(hold.Status), IsDisputed: hold.DisputedAt != nil, HeldUntil: hold.HeldUntil,
	}
}
