// Author: Renatus Bernardo, Wolinet AI
package feature_test

import (
	"testing"

	"app/models"
	"app/tests"
)

func TestTheWelcomePageRenders(t *testing.T) {
	client := tests.New(t)
	_ = models.SetSetting(client.Context(), "installation_completed", true, "boolean", "system")

	client.Get("/").AssertOK().AssertInertia("Landing")
}
