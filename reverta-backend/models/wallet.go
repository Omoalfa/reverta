package models

import (
	"context"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/model"
)

// EscrowWallet is the name of Reverta's own wallet. Its balance is all the money held in escrow, for every deal.
const EscrowWallet = "escrow"

// Wallet belongs to a user, or to Reverta, which names its own instead.
type Wallet struct {
	ID        int64     `json:"id"`
	UserID    *int64    `json:"user_id"`
	Name      *string   `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type WalletEntryType string

const (
	WalletDeposit WalletEntryType = "deposit" // a payment went into escrow
	WalletRefund  WalletEntryType = "refund"  // out of escrow, back to the developer
	WalletRelease WalletEntryType = "release" // out of escrow, to the owner
	// WalletUnused is a payment its deal no longer needed, kept for whoever paid it.
	WalletUnused WalletEntryType = "unused_payment"
	// WalletReversed is a payment the payer's bank took back after a dispute.
	WalletReversed WalletEntryType = "reversed"
)

// WalletEntry is money in, or out when the amount is negative. Entries are append-only: a database trigger rejects every update and
// delete, and a balance is always their sum.
type WalletEntry struct {
	ID         int64           `json:"id"`
	WalletID   int64           `json:"wallet_id"`
	Type       WalletEntryType `json:"type"`
	AmountKobo int64           `json:"amount_kobo"`
	// PaymentID is set where money from outside first lands. Between wallets, it's the hold that says why.
	PaymentID    *int64    `json:"payment_id"`
	EscrowHoldID *int64    `json:"escrow_hold_id"`
	CreatedAt    time.Time `json:"created_at"`

	Payment    *Payment    `json:"payment,omitzero" model:"belongs_to"`
	EscrowHold *EscrowHold `json:"escrow_hold,omitzero" model:"belongs_to"`
}

func WalletOf(ctx context.Context, userID int64) (Wallet, error) {
	wallet, _, err := model.FirstOrCreate[Wallet](ctx, db.Values{"user_id": userID}, nil)
	return wallet, err
}

func RevertaWallet(ctx context.Context, name string) (Wallet, error) {
	wallet, _, err := model.FirstOrCreate[Wallet](ctx, db.Values{"name": name}, nil)
	return wallet, err
}

func (w Wallet) BalanceKobo(ctx context.Context) (int64, error) {
	return model.Query[WalletEntry]().WhereEq("wallet_id", w.ID).Sum[int64](ctx, "amount_kobo")
}

// Books are the sums that have to agree: everything received is either in escrow or in users' wallets.
type Books struct {
	InEscrowKobo int64 `json:"in_escrow_kobo"`
	InUsersKobo  int64 `json:"in_users_kobo"`
	ReceivedKobo int64 `json:"received_kobo"`
	// HeldKobo adds up the holds themselves, to check the escrow wallet against.
	HeldKobo int64 `json:"held_kobo"`
	Balanced bool  `json:"balanced"`
}

func TakeBooks(ctx context.Context) (Books, error) {
	books, err := db.SelectOne[Books](ctx, `select
		coalesce((select sum(amount_kobo) from wallet_entries e join wallets w on w.id = e.wallet_id where w.name = ?), 0)::bigint as in_escrow_kobo,
		coalesce((select sum(amount_kobo) from wallet_entries e join wallets w on w.id = e.wallet_id where w.user_id is not null), 0)::bigint as in_users_kobo,
		coalesce((select sum(amount_kobo) from payments where status = ?), 0)::bigint as received_kobo,
		coalesce((select sum(amount_kobo) from escrow_holds where status = ?), 0)::bigint as held_kobo`,
		EscrowWallet, PaymentPaid, EscrowHeld)
	books.Balanced = books.InEscrowKobo+books.InUsersKobo == books.ReceivedKobo && books.InEscrowKobo == books.HeldKobo

	return books, err
}
