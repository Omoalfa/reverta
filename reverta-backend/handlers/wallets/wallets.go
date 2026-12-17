package wallets

import (
	"context"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/pagination"
	"go.laravel.com/web"

	"app/models"
)

// EntryView is money in or out, with the deal it came from.
type EntryView struct {
	ID         int64                  `json:"id"`
	Type       models.WalletEntryType `json:"type"`
	AmountKobo int64                  `json:"amount_kobo"`
	DealID     int64                  `json:"deal_id"`
	Property   string                 `json:"property"`
	CreatedAt  time.Time              `json:"created_at"`
}

type WalletView struct {
	BalanceKobo int64                            `json:"balance_kobo"`
	Entries     *pagination.Paginator[EntryView] `json:"entries"`
}

// Show gives the caller their own balance and what made it, newest first.
func Show(r *web.Request) *web.Response {
	wallet, err := models.WalletOf(r, models.CurrentUser(r).ID)
	if err != nil {
		return web.Fail(err)
	}
	balance, err := wallet.BalanceKobo(r)
	if err != nil {
		return web.Fail(err)
	}
	entries, err := Entries(r, wallet, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(WalletView{BalanceKobo: balance, Entries: entries})
}

func Entries(ctx context.Context, wallet models.Wallet, page pagination.Page) (*pagination.Paginator[EntryView], error) {
	entries, err := model.Query[models.WalletEntry]().
		With("escrow_hold", "payment.escrow_hold").
		WhereEq("wallet_id", wallet.ID).
		OrderByDesc("id").
		Paginate(ctx, page)
	if err != nil {
		return nil, err
	}

	ids := []int64{}
	for _, entry := range entries.Items() {
		ids = append(ids, dealID(entry))
	}
	deals, err := model.Query[models.Deal]().With("property").WhereIn("id", ids).Get(ctx)
	if err != nil {
		return nil, err
	}
	titles := map[int64]string{}
	for _, deal := range deals {
		titles[deal.ID] = deal.Property.Title
	}

	return entries.Map(func(entry models.WalletEntry) EntryView {
		return EntryView{
			ID: entry.ID, Type: entry.Type, AmountKobo: entry.AmountKobo,
			DealID: dealID(entry), Property: titles[dealID(entry)], CreatedAt: entry.CreatedAt,
		}
	}), nil
}

// dealID follows an entry to its deal, through the hold it moved or the payment it came from.
func dealID(entry models.WalletEntry) int64 {
	if entry.EscrowHold != nil {
		return entry.EscrowHold.SubjectID
	}

	return entry.Payment.EscrowHold.SubjectID
}
