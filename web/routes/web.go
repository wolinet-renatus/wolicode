// Author: Renatus Bernardo, Wolinet AI
package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/admin"
	authhandlers "app/handlers/auth"
	"app/handlers/builderproxy"
	"app/handlers/chat"
	"app/handlers/cronjobs"
	"app/handlers/domains"
	"app/handlers/files"
	"app/handlers/gdpr"
	"app/handlers/install"
	"app/handlers/landing"
	"app/handlers/notifications"
	"app/handlers/plans"
	"app/handlers/plugins"
	"app/handlers/profile"
	"app/handlers/projects"
	"app/handlers/referrals"
	"app/handlers/subscriptions"
	"app/handlers/templates"
	"app/handlers/webhooks"
	"app/handlers/wolinet"
	mw "app/support/middleware"
)

func Web(route *routing.Router, cfg *config.Config) {
	// Installer routes
	route.Middleware(mw.NotInstalled{}).Prefix("install").Group(func(route *routing.Router) {
		route.Get("/", install.Welcome).Name("install")
		route.Get("/requirements", install.Requirements).Name("install.requirements")
		route.Get("/permissions", install.Permissions).Name("install.permissions")
		route.Get("/database", install.Database).Name("install.database")
		route.Post("/database", install.StoreDatabase).Name("install.database.store")
		route.Get("/admin", install.Admin).Name("install.admin")
		route.Post("/admin", install.StoreAdmin).Name("install.admin.store")
		route.Get("/completed", install.Completed).Name("install.completed")
	})

	// Application routes (require installation)
	route.Middleware(mw.Installed{}, mw.SetLocale{}).Group(func(route *routing.Router) {
		route.Get("/", landing.ShowPublic).Name("home")
		route.Get("/plans", plans.Index).Name("plans")
		route.Post("/cookie-consent", gdpr.CookieConsent).Name("cookie-consent.store")
		route.Post("/locale", gdpr.UpdateLocale).Name("locale.update")
		route.Get("/landing/ai-content", projects.CreateAiContent).Name("landing.ai-content")
		route.Get("/privacy", gdpr.Privacy).Name("privacy")
		route.Get("/terms", gdpr.Terms).Name("terms")
		route.Get("/cookies", gdpr.Cookies).Name("cookies")
		route.Get("/data-export/download/{token}", gdpr.DownloadExport).Name("data-export.download")
		route.Get("/account/cancel-deletion/{token}", gdpr.CancelDeletion).Name("account.cancel-deletion")
		route.Get("/app/{project}", files.ServeApp).Name("app.serve.root")
		route.Get("/app/{project}/{path...}", files.ServeApp).Name("app.serve")
		route.Get("/payment-gateways/callback", subscriptions.PaymentCallback).Name("payment-gateways.callback")
		route.Post("/payment-gateways/{gateway}/webhook", webhooks.PaymentWebhook).Name("payment-gateways.webhook")

		// Guest routes
		route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
			route.Get("/login", authhandlers.ShowLogin).Name("login")
			route.Post("/login", authhandlers.Login)
			route.Get("/register", authhandlers.ShowRegister).Name("register")
			route.Post("/register", authhandlers.Register)
			route.Get("/forgot-password", authhandlers.ShowForgotPassword).Name("password.request")
			route.Post("/forgot-password", authhandlers.SendResetLink).Name("password.email")
			route.Get("/reset-password/{token}", authhandlers.ShowResetPassword).Name("password.reset")
			route.Post("/reset-password", authhandlers.ResetPassword).Name("password.store")
			route.Post("/auth/wolinex", builderproxy.WolinexSSO).Name("auth.wolinex")
		})

		// Authenticated routes
		route.Middleware(auth.Authenticate{}, mw.ActiveUser{}).Group(func(route *routing.Router) {
			route.Post("/logout", authhandlers.Logout).Name("logout")
			route.Get("/confirm-password", authhandlers.ShowConfirmPassword).Name("password.confirm")
			route.Post("/confirm-password", authhandlers.ConfirmPassword)
			route.Get("/verify-email", authhandlers.ShowVerifyEmail).Name("verification.notice")
			route.Post("/email/verification-notification", authhandlers.SendVerification).Name("verification.send")
			route.Put("/password", authhandlers.UpdatePassword).Name("password.update")

			// Profile & AI Settings
			route.Get("/profile", profile.Edit).Name("profile.edit")
			route.Patch("/profile", profile.Update).Name("profile.update")
			route.Put("/profile/ai-settings", profile.UpdateAiSettings).Name("profile.ai-settings.update")
			route.Post("/profile/ai-settings/test", profile.TestAiKey).Name("profile.ai-settings.test")
			route.Post("/profile/ai-settings/remove-key", profile.RemoveAiKey).Name("profile.ai-settings.remove-key")
			route.Put("/profile/sound-settings", profile.UpdateSoundSettings).Name("profile.sound-settings.update")
			route.Post("/profile/consents", gdpr.UpdateConsents).Name("profile.consents")

			// Billing & Subscriptions
			route.Get("/billing", subscriptions.Index).Name("billing")
			route.Get("/billing/plans", plans.Index).Name("billing.plans")
			route.Get("/billing/usage", subscriptions.Usage).Name("billing.usage")
			route.Get("/billing/usage/stats", subscriptions.UsageStats).Name("billing.usage.stats")
			route.Post("/billing/subscriptions", subscriptions.Store).Name("billing.subscribe")
			route.Post("/billing/cancel", subscriptions.Cancel).Name("billing.cancel")
			route.Get("/billing/invoice/{transaction}", subscriptions.Invoice).Name("billing.invoice")
			route.Get("/payment/gateways", subscriptions.PaymentGateways).Name("payment.gateways")
			route.Post("/payment/initiate", subscriptions.PaymentInitiate).Name("payment.initiate")
			route.Get("/billing/referral", referrals.Index).Name("billing.referral")
			route.Get("/billing/referrals", referrals.Index).Name("billing.referrals")
			route.Post("/billing/referrals/code", referrals.StoreCode).Name("billing.referrals.code")
			route.Post("/referral/generate-code", referrals.StoreCode).Name("referral.generate-code")
			route.Get("/referral/share-data", admin.ReferralShareData).Name("referral.share-data")
			route.Get("/firebase/collections", admin.FirebaseCollections).Name("firebase.collections")
			route.Post("/impersonate/stop", admin.ImpersonateStop).Name("impersonate.stop")
			route.Post("/account/request-deletion", gdpr.RequestDeletion).Name("account.request-deletion")
			route.Post("/user/data-export", gdpr.RequestExport).Name("data-export.request")

			// Notifications & GDPR
			route.Get("/api/notifications", notifications.Index).Name("api.notifications.index")
			route.Post("/api/notifications/{notification}/read", notifications.MarkRead).Name("api.notifications.read")
			route.Post("/api/notifications/read-all", notifications.MarkAllRead).Name("api.notifications.read-all")
			route.Post("/gdpr/export", gdpr.RequestExport).Name("gdpr.export")
			route.Post("/gdpr/delete", gdpr.RequestDeletion).Name("gdpr.delete")

			// Unified Wolinet AI (Lango + Wolinex) API Proxy
			route.Prefix("api/wolinet").Group(func(route *routing.Router) {
				route.Get("/health", wolinet.Health).Name("api.wolinet.health")
				route.Get("/models", wolinet.Models).Name("api.wolinet.models")
				route.Post("/chat", wolinet.Chat).Name("api.wolinet.chat")
				route.Post("/embeddings", wolinet.Embeddings).Name("api.wolinet.embeddings")
				route.Post("/rerank", wolinet.Rerank).Name("api.wolinet.rerank")
				route.Post("/images", wolinet.Images).Name("api.wolinet.images")
				route.Post("/speech", wolinet.Speech).Name("api.wolinet.speech")
				route.Post("/browser/search", wolinet.BrowserSearch).Name("api.wolinet.browser.search")
				route.Post("/browser/fetch", wolinet.BrowserFetch).Name("api.wolinet.browser.fetch")
				route.Post("/browser/screenshot", wolinet.BrowserScreenshot).Name("api.wolinet.browser.screenshot")
				route.Post("/keys/generate", wolinet.GenerateKey).Name("api.wolinet.keys.generate")
				route.Post("/keys/update", wolinet.UpdateKey).Name("api.wolinet.keys.update")
				route.Post("/keys/delete", wolinet.DeleteKey).Name("api.wolinet.keys.delete")
				route.Get("/usage/daily", wolinet.DailyActivity).Name("api.wolinet.usage.daily")
				route.Get("/usage/spend", wolinet.SpendLogs).Name("api.wolinet.usage.spend")
				route.Get("/skills", wolinet.ListSkills).Name("api.wolinet.skills")
				route.Get("/skills/{id}", wolinet.GetSkill).Name("api.wolinet.skills.show")
				route.Get("/mcp/status", wolinet.MCPStatus).Name("api.wolinet.mcp.status")
				route.Post("/mcp/rpc", wolinet.MCPSovereign).Name("api.wolinet.mcp.rpc")
				route.Get("/knowledge", wolinet.ListKnowledge).Name("api.wolinet.knowledge")
				route.Post("/rag/ingest", wolinet.RAGIngest).Name("api.wolinet.rag.ingest")
				route.Post("/rag/query", wolinet.RAGQuery).Name("api.wolinet.rag.query")
				route.Get("/memories", wolinet.MemoriesList).Name("api.wolinet.memories")
				route.Post("/memories/add", wolinet.MemoriesAdd).Name("api.wolinet.memories.add")
				route.Post("/memories/query", wolinet.MemoriesQuery).Name("api.wolinet.memories.query")
				route.Get("/automations", wolinet.ListAutomations).Name("api.wolinet.automations")
				route.Post("/automations/{id}/run", wolinet.RunAutomation).Name("api.wolinet.automations.run")
			})

			// Projects & Builder
			route.Get("/create", projects.Create).Name("create")
			route.Get("/create/ai-content", projects.CreateAiContent).Name("create.ai-content")
			route.Get("/file-manager", files.FileManagerIndex).Name("file-manager.index")
			route.Get("/database", files.DatabaseIndex).Name("database.index")
			route.Get("/projects", projects.Index).Name("projects")
			route.Get("/projects/trash", projects.Index).Name("projects.trash")
			route.Post("/projects", projects.Store).Name("projects.store")
			route.Delete("/projects/{project}", projects.Destroy).Name("projects.destroy")
			route.Post("/projects/{project}/toggle-star", projects.ToggleStar).Name("projects.toggle-star")
			route.Post("/projects/{project}/duplicate", projects.Duplicate).Name("projects.duplicate")
			route.Post("/projects/{project}/restore", projects.Restore).Name("projects.restore")
			route.Delete("/projects/{project}/force-delete", projects.Destroy).Name("projects.force-delete")
			route.Get("/project/{project}", projects.Show).Name("project.show")
			route.Patch("/project/{project}", projects.Update).Name("project.update")
			route.Delete("/project/{project}", projects.Destroy).Name("project.destroy")
			route.Get("/preview/{project}/exists", projects.PreviewExists).Name("preview.exists")
			route.Get("/preview/{project}", files.ServePreview).Name("preview.serve.root")
			route.Get("/preview/{project}/{path...}", files.ServePreview).Name("preview.serve")

			// Builder Proxy, Chat, Files & Domains
			route.Get("/builder/available", builderproxy.Available).Name("builder.available")
			route.Get("/builder/projects/{project}/health", builderproxy.Health).Name("builder.health")
			route.Get("/builder/projects/{project}/status", builderproxy.Status).Name("builder.status")
			route.Post("/builder/projects/{project}/start", builderproxy.StartSession).Name("builder.start")
			route.Post("/builder/projects/{project}/chat", builderproxy.ChatProxy).Name("builder.chat")
			route.Post("/builder/projects/{project}/complete", builderproxy.Complete).Name("builder.complete")
			route.Post("/builder/projects/{project}/cancel", builderproxy.Cancel).Name("builder.cancel")
			route.Post("/builder/projects/{project}/build", builderproxy.Build).Name("builder.build")
			route.Post("/builder/projects/{project}/undo", builderproxy.Undo).Name("builder.undo")
			route.Post("/builder/projects/{project}/redo", builderproxy.Redo).Name("builder.redo")
			route.Post("/builder/projects/{project}/recover", builderproxy.Recover).Name("builder.recover")
			route.Get("/builder/projects/{project}/revisions", builderproxy.Revisions).Name("builder.revisions")
			route.Get("/builder/projects/{project}/suggestions", projects.Suggestions).Name("builder.suggestions")
			route.Get("/builder/projects/{project}/files", builderproxy.WorkspaceFiles).Name("builder.files")
			route.Get("/builder/projects/{project}/file", builderproxy.GetFile).Name("builder.file")
			route.Put("/builder/projects/{project}/file", builderproxy.UpdateFile).Name("builder.file.update")
			route.Post("/project/{project}/chat", chat.Send).Name("project.chat")
			route.Get("/project/{project}/suggestions", projects.Suggestions).Name("project.suggestions")
			route.Put("/project/{project}/theme", projects.UpdateTheme).Name("project.theme")
			route.Get("/project/{project}/settings", projects.Settings).Name("project.settings")
			route.Get("/project/{project}/files", files.Index).Name("project.files")
			route.Post("/project/{project}/files", files.Store).Name("project.files.store")
			route.Get("/project/{project}/files/{file}", files.Show).Name("project.file.serve")
			route.Delete("/project/{project}/files/{file}", files.Destroy).Name("project.files.destroy")
			route.Get("/project/{project}/files-usage", files.Usage).Name("project.files.usage")
			route.Post("/project/{project}/subdomain", domains.SetSubdomain).Name("project.subdomain")
			route.Post("/project/{project}/custom-domain", domains.VerifyCustomDomain).Name("project.custom-domain")
			route.Post("/project/{project}/domain", domains.VerifyCustomDomain).Name("project.domain.store")
			route.Delete("/project/{project}/domain", domains.DeleteDomain).Name("project.domain.destroy")
			route.Get("/project/{project}/domain/instructions", domains.DomainInstructions).Name("project.domain.instructions")
			route.Post("/project/{project}/domain/verify", domains.VerifyCustomDomain).Name("project.domain.verify")
			route.Post("/project/{project}/domain/retry-ssl", domains.VerifyCustomDomain).Name("project.domain.retry-ssl")
			route.Post("/project/{project}/api-token", domains.CreateAPIToken)
			route.Delete("/project/{project}/api-token", domains.DeleteAPIToken)
			route.Post("/project/{project}/api-token/regenerate", domains.CreateAPIToken)
			route.Post("/project/{project}/publish", domains.Publish)
			route.Post("/project/{project}/unpublish", domains.Unpublish)
			route.Post("/project/{project}/thumbnail", domains.UpdateGeneralSettings)
			route.Put("/project/{project}/settings/general", domains.UpdateGeneralSettings)
			route.Put("/project/{project}/settings/knowledge", domains.UpdateKnowledgeSettings)
			route.Post("/project/{project}/settings/share-image", domains.UpdateGeneralSettings)
			route.Delete("/project/{project}/settings/share-image", domains.UpdateGeneralSettings)
			route.Get("/project/{project}/firebase/config", domains.FirebaseConfig).Name("project.firebase.config")
			route.Put("/project/{project}/firebase/config", domains.UpdateFirebaseConfig).Name("project.firebase.config.update")
			route.Delete("/project/{project}/firebase/config", domains.ResetFirebaseConfig).Name("project.firebase.config.reset")
			route.Get("/project/{project}/firebase/rules", domains.FirebaseConfig).Name("project.firebase.rules")
			route.Post("/project/{project}/firebase/test", domains.FirebaseConfig).Name("project.firebase.test")
			route.Get("/project/{project}/firebase/admin-sdk", domains.FirebaseConfig).Name("project.firebase.admin-sdk.status")
			route.Post("/project/{project}/firebase/admin-sdk", domains.UpdateFirebaseConfig).Name("project.firebase.admin-sdk.upload")
			route.Delete("/project/{project}/firebase/admin-sdk", domains.ResetFirebaseConfig).Name("project.firebase.admin-sdk.delete")
			route.Post("/project/{project}/firebase/admin-sdk/test", domains.FirebaseConfig).Name("project.firebase.admin-sdk.test")
			route.Post("/api/subdomain/check-availability", domains.CheckSubdomainAvailability)
			route.Post("/api/domain/check-availability", domains.CheckDomainAvailability)

			// Admin routes
			route.Middleware(mw.Admin{}).Prefix("admin").Group(func(route *routing.Router) {
				route.Get("/", admin.Dashboard).Name("admin")
				route.Get("/overview", admin.Dashboard).Name("admin.overview")
				route.Post("/refresh-stats", admin.RefreshStats).Name("admin.refresh-stats")
				route.Get("/users", admin.UsersIndex).Name("admin.users")
				route.Get("/users/search", admin.UsersSearch).Name("admin.users.search")
				route.Post("/users", admin.UsersStore).Name("admin.users.store")
				route.Put("/users/{user}", admin.UsersUpdate).Name("admin.users.update")
				route.Delete("/users/{user}", admin.UsersDestroy).Name("admin.users.destroy")
				route.Post("/users/{user}/impersonate", admin.UsersImpersonate).Name("admin.users.impersonate")
				route.Get("/plans", admin.PlansIndex).Name("admin.plans")
				route.Post("/plans", admin.PlansStore).Name("admin.plans.store")
				route.Post("/plans/reorder", admin.PlansReorder).Name("admin.plans.reorder")
				route.Get("/plans/create", admin.PlansCreate).Name("admin.plans.create")
				route.Get("/plans/{plan}/edit", admin.PlansEdit).Name("admin.plans.edit")
				route.Put("/plans/{plan}", admin.PlansUpdate).Name("admin.plans.update")
				route.Delete("/plans/{plan}", admin.PlansDestroy).Name("admin.plans.destroy")
				route.Post("/plans/{plan}/toggle-status", admin.PlansToggleStatus).Name("admin.plans.toggle-status")
				route.Get("/subscriptions", admin.SubscriptionsIndex).Name("admin.subscriptions")
				route.Get("/subscriptions/{subscription}", admin.SubscriptionShow).Name("admin.subscriptions.show")
				route.Post("/subscriptions", admin.SubscriptionsStore).Name("admin.subscriptions.store")
				route.Post("/subscriptions/{subscription}/approve", admin.SubscriptionsApprove).Name("admin.subscriptions.approve")
				route.Post("/subscriptions/{subscription}/cancel", admin.SubscriptionsCancel).Name("admin.subscriptions.cancel")
				route.Post("/subscriptions/{subscription}/extend", admin.SubscriptionsExtend).Name("admin.subscriptions.extend")
				route.Get("/transactions", admin.TransactionsIndex).Name("admin.transactions")
				route.Get("/transactions/{transaction}", admin.TransactionShow).Name("admin.transactions.show")
				route.Post("/transactions/{transaction}/approve", admin.TransactionsApprove).Name("admin.transactions.approve")
				route.Post("/transactions/{transaction}/reject", admin.TransactionsReject).Name("admin.transactions.reject")
				route.Post("/transactions/{transaction}/refund", admin.TransactionsRefund).Name("admin.transactions.refund")
				route.Get("/referrals", admin.ReferralsIndex).Name("admin.referrals")
				route.Get("/ai-providers", admin.AiProvidersIndex).Name("admin.ai-providers")
				route.Post("/ai-providers", admin.AiProvidersStore).Name("admin.ai-providers.store")
				route.Put("/ai-providers/{aiProvider}", admin.AiProvidersUpdate).Name("admin.ai-providers.update")
				route.Delete("/ai-providers/{aiProvider}", admin.AiProvidersDestroy).Name("admin.ai-providers.destroy")
				route.Post("/ai-providers/{aiProvider}/test", admin.AiProvidersTest).Name("admin.ai-providers.test")
				route.Get("/builders", admin.BuildersIndex).Name("admin.builders")
				route.Get("/ai-builders", admin.BuildersIndex).Name("admin.ai-builders")
				route.Post("/ai-builders", admin.BuildersStore).Name("admin.ai-builders.store")
				route.Get("/ai-builders/{builder}/details", admin.BuildersDetails).Name("admin.ai-builders.details")
				route.Put("/ai-builders/{builder}", admin.BuildersUpdate).Name("admin.ai-builders.update")
				route.Delete("/ai-builders/{builder}", admin.BuildersDestroy).Name("admin.ai-builders.destroy")
				route.Post("/ai-builders/generate-key", admin.BuildersGenerateKey).Name("admin.ai-builders.generate-key")
				route.Get("/settings", admin.SettingsIndex).Name("admin.settings")
				route.Get("/settings/default-prompts", admin.DefaultPrompts).Name("admin.settings.default-prompts")
				route.Get("/settings/currency-compatibility/{currency}", admin.CurrencyCompatibility).Name("admin.settings.currency-compatibility")
				route.Post("/settings/branding", admin.SettingsBranding).Name("admin.settings.branding")
				route.Delete("/settings/branding", admin.SettingsBranding).Name("admin.settings.branding.delete")
				route.Post("/settings/broadcast/test", admin.SettingsTestOK).Name("admin.settings.broadcast.test")
				route.Post("/settings/email/test", admin.SettingsTestOK).Name("admin.settings.email.test")
				route.Post("/settings/firebase/test", admin.SettingsTestOK).Name("admin.settings.firebase.test")
				route.Post("/settings/firebase-admin", admin.SettingsBranding).Name("admin.settings.firebase-admin.upload")
				route.Delete("/settings/firebase-admin", admin.SettingsBranding).Name("admin.settings.firebase-admin.delete")
				route.Post("/settings/firebase-admin/test", admin.SettingsTestOK).Name("admin.settings.firebase-admin.test")
				route.Put("/settings/{group}", admin.UpdateSettings).Name("admin.settings.update")
				route.Get("/cronjobs", cronjobs.Index).Name("admin.cronjobs")
				route.Get("/cronjobs/logs", cronjobs.Logs).Name("admin.cronjobs.logs")
				route.Post("/cronjobs/trigger", cronjobs.Trigger).Name("admin.cronjobs.trigger")
				route.Get("/landing", landing.Index).Name("admin.landing")
				route.Get("/landing-builder", landing.Index).Name("admin.landing-builder")
				route.Get("/landing-builder/preview", landing.Preview).Name("admin.landing-builder.preview")
				route.Post("/landing-builder/media", landing.UpdateItems).Name("admin.landing-builder.media.upload")
				route.Delete("/landing-builder/media", landing.UpdateItems).Name("admin.landing-builder.media.delete")
				route.Post("/landing-builder/reorder", landing.Reorder).Name("admin.landing-builder.reorder")
				route.Put("/landing-builder/sections/{section}", landing.UpdateSection).Name("admin.landing-builder.section.update")
				route.Put("/landing-builder/sections/{section}/content", landing.UpdateContent).Name("admin.landing-builder.section.content")
				route.Put("/landing-builder/sections/{section}/items", landing.UpdateItems).Name("admin.landing-builder.section.items")
				route.Post("/landing/sections/{section}/toggle", landing.ToggleSection).Name("admin.landing.toggle")
				route.Get("/templates", templates.Index).Name("admin.templates")
				route.Get("/ai-templates", templates.Index).Name("admin.ai-templates")
				route.Post("/ai-templates", templates.Store).Name("admin.ai-templates.store")
				route.Put("/ai-templates/{template}", templates.Update).Name("admin.ai-templates.update")
				route.Delete("/ai-templates/{template}", templates.Destroy).Name("admin.ai-templates.destroy")
				route.Get("/languages", admin.LanguagesIndex).Name("admin.languages")
				route.Post("/languages", admin.LanguagesStore).Name("admin.languages.store")
				route.Put("/languages/{language}", admin.LanguagesUpdate).Name("admin.languages.update")
				route.Delete("/languages/{language}", admin.LanguagesDestroy).Name("admin.languages.destroy")
				route.Post("/languages/{language}/set-default", admin.LanguagesSetDefault).Name("admin.languages.set-default")
				route.Post("/languages/{language}/toggle-status", admin.LanguagesToggleStatus).Name("admin.languages.toggle-status")
				route.Get("/plugins", plugins.Index).Name("admin.plugins")
				route.Post("/plugins/upload", admin.PluginsAction).Name("admin.plugins.upload")
				route.Post("/plugins/{slug}/toggle", plugins.Toggle).Name("admin.plugins.toggle")
				route.Post("/plugins/{slug}/configure", admin.PluginsAction).Name("admin.plugins.configure")
				route.Post("/plugins/{slug}/install", admin.PluginsAction).Name("admin.plugins.install")
				route.Delete("/plugins/{slug}", admin.PluginsAction).Name("admin.plugins.uninstall")
			})
		})
		route.Get("/upgrade", install.UpgradeIndex).Name("upgrade")
		route.Post("/upgrade", admin.UpgradeRun).Name("upgrade.run")
		route.Get("/upgrade/completed", install.UpgradeCompleted).Name("upgrade.completed")
	})

	route.Post("/webhooks/payment/{gateway}", webhooks.PaymentWebhook).Name("webhooks.payment")

	route.Fallback(func(*web.Request) *web.Response {
		return inertia.Render("Error", inertia.Props{"status": http.StatusNotFound}).WithStatus(http.StatusNotFound)
	})
}
