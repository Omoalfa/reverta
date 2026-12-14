package apitokens

import (
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

// User is the request guard for the portal API: it finds the live token named by the Bearer header and
// returns its user.
func User(r *web.Request) (*models.User, error) {
	plain := r.BearerToken()
	if plain == "" {
		return nil, nil
	}
	now := date.Now(r)

	token, err := model.Query[models.APIToken]().
		With("user").
		Where("token_hash", "=", actions.HashToken(plain)).
		Where("expires_at", ">", now).
		First(r)
	if found, err := auth.Found(&token, err); found == nil {
		return nil, err
	}

	// Writing on every request would cost a query per call; an hour's precision is plenty for a 30-day expiry.
	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) > time.Hour {
		err := model.Update(r, &token, db.Values{"last_used_at": now, "expires_at": now.Add(actions.TokenLifetime)})
		if err != nil {
			return nil, err
		}
	}

	return token.User, nil
}
