package feature_test

import (
	"testing"

	"app/tests"
)

func TestLandingPageLinksToThePortal(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Landing").AssertProp("portalUrl", "http://localhost:5174")
}
