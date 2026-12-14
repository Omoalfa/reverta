package factories

import (
	"crypto/sha256"
	"encoding/hex"
	"time"

	"go.laravel.com/factory"

	"app/models"
)

var APIToken = factory.New(func(fake *factory.Faker) models.APIToken {
	sum := sha256.Sum256([]byte(fake.ULID()))

	return models.APIToken{
		TokenHash: hex.EncodeToString(sum[:]),
		Name:      pick(fake, []string{"Chrome on Windows", "Safari on iPhone", "Firefox on Linux"}),
		ExpiresAt: time.Now().Add(30 * 24 * time.Hour),
	}
}).For("user", User)

func Expired(_ *factory.Faker, token *models.APIToken) {
	token.ExpiresAt = time.Now().Add(-time.Hour)
}

var Notification = factory.New(func(fake *factory.Faker) models.Notification {
	return models.Notification{
		Type:    "proposal_received",
		Message: fake.Sentence(),
	}
}).For("user", User)

func Read(fake *factory.Faker, n *models.Notification) {
	n.ReadAt = new(fake.Past(24 * time.Hour))
}
