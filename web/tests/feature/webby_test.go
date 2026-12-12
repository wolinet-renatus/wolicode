// Author: Renatus Bernardo, Wolinet AI
package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

func TestInstallerAndAuthFlow(t *testing.T) {
	client := tests.New(t)

	// Before installation, "/" redirects to "/install"
	client.Get("/").AssertRedirect("/install")

	// Complete installation
	client.PostJSON("/install/admin", map[string]any{
		"site_name": "Webby Go",
		"name":      "Admin",
		"email":     "admin@webby.local",
		"password":  "Admin@123456",
	}).AssertRedirect("/install/completed")

	// Register a new user
	client.PostJSON("/register", map[string]any{
		"name":     "Renatus Bernardo",
		"email":    "wolinetrn@gmail.com",
		"password": "Password123!",
	}).AssertRedirect("/projects")

	// Create a project with a long >2000 character prompt
	longPrompt := strings.Repeat("Build Wolinet AI showcase.", 120)
	client.PostJSON("/projects", map[string]any{
		"prompt": longPrompt,
	}).AssertOK().AssertInertia("Chat")

	p, err := model.Query[models.Project]().First(client.Context())
	if err != nil {
		t.Fatalf("expected created project in DB: %v", err)
	}
	if p.InitialPrompt == nil || len(*p.InitialPrompt) != len(longPrompt) {
		t.Fatalf("expected full prompt saved, got %v", p.InitialPrompt)
	}
}

func TestAdminWolinetProviderAndEnterpriseSubscription(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	_ = models.SetSetting(ctx, "installation_completed", true, "boolean", "system")

	adminUser := models.User{
		Name:   "Admin",
		Email:  "admin@webby.local",
		Role:   "admin",
		Status: "active",
	}
	if err := model.Create(ctx, &adminUser); err != nil {
		t.Fatal(err)
	}

	tester := models.User{
		Name:   "Renatus",
		Email:  "wolinetrn@gmail.com",
		Role:   "user",
		Status: "active",
	}
	if err := model.Create(ctx, &tester); err != nil {
		t.Fatal(err)
	}

	enterprise := models.Plan{
		Name:                "Enterprise",
		Slug:                "enterprise",
		Price:               99.99,
		MonthlyBuildCredits: -1,
		IsActive:            true,
	}
	if err := model.Create(ctx, &enterprise); err != nil {
		t.Fatal(err)
	}

	client = client.ActingAs(&adminUser)

	// Admin registers Wolinet AI provider
	client.WithoutRedirects().PostJSON("/admin/ai-providers", map[string]any{
		"name":       "wolinetai",
		"type":       "wolinet",
		"api_key":    "sk-test-wolinet",
		"is_default": true,
	}).AssertStatus(http.StatusFound)

	provider, err := model.Query[models.AiProvider]().Where("type", "=", "wolinet").First(ctx)
	if err != nil {
		t.Fatalf("expected wolinet provider in DB: %v", err)
	}
	if provider.BaseURL() != "https://lango.wolinet.com/v1" {
		t.Fatalf("expected lango base url, got %s", provider.BaseURL())
	}
	if provider.DefaultModel() != "Wolinet Max" {
		t.Fatalf("expected default model Wolinet Max, got %s", provider.DefaultModel())
	}

	// Admin creates Enterprise subscription for tester
	client.WithoutRedirects().PostJSON("/admin/subscriptions", map[string]any{
		"user_id": tester.ID,
		"plan_id": enterprise.ID,
		"status":  "active",
	}).AssertStatus(http.StatusFound)

	updatedTester, err := model.Query[models.User]().Where("id", "=", tester.ID).First(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if !updatedTester.HasUnlimitedCredits(ctx) {
		t.Fatalf("expected tester to have unlimited credits on Enterprise plan")
	}
}

func TestBuilderWebhookAndPaymentWebhook(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	_ = models.SetSetting(ctx, "installation_completed", true, "boolean", "system")

	user := models.User{
		Name:         "Tester",
		Email:        "tester@wolinet.com",
		Role:         "user",
		Status:       "active",
		BuildCredits: 10000,
	}
	if err := model.Create(ctx, &user); err != nil {
		t.Fatal(err)
	}

	proj := models.Project{
		ID:                  "11111111-1111-1111-1111-111111111111",
		UserID:              user.ID,
		Name:                "Wolinet Showcase",
		PublishedVisibility: "public",
		UsesSystemFirebase:  true,
	}
	if err := model.Create(ctx, &proj); err != nil {
		t.Fatal(err)
	}

	// Builder webhook deducts credits & marks project completed
	client.PostJSON("/api/builder/webhook", map[string]any{
		"event_id":          "evt-1",
		"type":              "complete",
		"workspace_id":      proj.ID,
		"session_id":        "sess-1",
		"status":            "completed",
		"model":             "Wolinet Max",
		"prompt_tokens":     300,
		"completion_tokens": 200,
		"total_tokens":      500,
	}).AssertOK()

	updatedUser, _ := model.Query[models.User]().Where("id", "=", user.ID).First(ctx)
	if updatedUser.BuildCredits != 9500 {
		t.Fatalf("expected 9500 credits remaining, got %d", updatedUser.BuildCredits)
	}

	// Payment webhook records transaction
	client.PostJSON("/webhooks/payment/stripe", map[string]any{
		"transaction_id": "tx_123",
		"user_id":        user.ID,
		"amount":         99.99,
		"currency":       "USD",
		"status":         "completed",
	}).AssertOK()

	tx, err := model.Query[models.Transaction]().Where("transaction_id", "=", "tx_123").First(ctx)
	if err != nil || tx.Amount != 99.99 {
		t.Fatalf("expected recorded transaction tx_123, got %v err=%v", tx, err)
	}

	// Chat message appends to project conversation history
	client = client.ActingAs(&user)
	client.PostJSON("/project/"+proj.ID+"/chat", map[string]any{
		"message": "Add a dark mode pricing table for Wolinet Max.",
	}).AssertOK()

	updatedProj, _ := model.Query[models.Project]().Where("id", "=", proj.ID).First(ctx)
	if updatedProj.ConversationHistory == nil || !strings.Contains(*updatedProj.ConversationHistory, "Wolinet Max") {
		t.Fatalf("expected chat message saved in conversation_history")
	}
}

func TestAllSidebarRoutesReturn200(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	_ = models.SetSetting(ctx, "installation_completed", true, "boolean", "system")

	adminUser := models.User{
		Name:   "Admin",
		Email:  "admin@webby.local",
		Role:   "admin",
		Status: "active",
	}
	if err := model.Create(ctx, &adminUser); err != nil {
		t.Fatal(err)
	}

	client = client.ActingAs(&adminUser)
	routes := []string{
		"/create",
		"/projects",
		"/file-manager",
		"/database",
		"/billing",
		"/billing/plans",
		"/profile",
		"/api/notifications",
		"/admin/overview",
		"/admin/users",
		"/admin/subscriptions",
		"/admin/transactions",
		"/admin/referrals",
		"/admin/plans",
		"/admin/ai-builders",
		"/admin/ai-providers",
		"/admin/ai-templates",
		"/admin/landing-builder",
		"/admin/plugins",
		"/admin/languages",
		"/admin/cronjobs",
		"/admin/settings",
	}
	for _, path := range routes {
		client.Get(path).AssertOK()
	}
}
