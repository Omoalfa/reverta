package actions

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// TokenLifetime is how long a portal token lasts without use. Each use pushes the expiry out again.
const TokenLifetime = 30 * 24 * time.Hour

// IssueToken stores a new token for the user's device and returns the plain token. It is never stored,
// so this is the only time it can be read.
func IssueToken(ctx context.Context, user *models.User, device string) (string, error) {
	plain := "rv_" + str.Random(40)
	token := models.APIToken{
		UserID:    user.ID,
		TokenHash: HashToken(plain),
		Name:      device,
		ExpiresAt: date.Now(ctx).Add(TokenLifetime),
	}

	if err := model.Create(ctx, &token); err != nil {
		return "", err
	}

	return plain, nil
}

func RevokeToken(ctx context.Context, plain string) error {
	_, err := model.Query[models.APIToken]().Where("token_hash", "=", HashToken(plain)).Delete(ctx)

	return err
}

// DeviceName labels a token in the user's device list, falling back when the client didn't name itself.
func DeviceName(name string) string {
	if name == "" {
		return "Reverta portal"
	}

	return name
}

func HashToken(plain string) string {
	sum := sha256.Sum256([]byte(plain))

	return hex.EncodeToString(sum[:])
}
