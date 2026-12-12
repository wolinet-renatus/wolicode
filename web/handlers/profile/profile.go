// Author: Renatus Bernardo, Wolinet AI
package profile

import (
	"go.laravel.com/crypt"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type UpdateProfileForm struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

func (f *UpdateProfileForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email),
	)
}

type UpdateAiSettingsForm struct {
	PreferredProvider string  `json:"preferred_provider"`
	PreferredModel    *string `json:"preferred_model"`
	OpenaiAPIKey      *string `json:"openai_api_key"`
	AnthropicAPIKey   *string `json:"anthropic_api_key"`
	GrokAPIKey        *string `json:"grok_api_key"`
	DeepseekAPIKey    *string `json:"deepseek_api_key"`
	ZhipuAPIKey       *string `json:"zhipu_api_key"`
	WolinetAPIKey     *string `json:"wolinet_api_key"`
}

func (f *UpdateAiSettingsForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.PreferredProvider, rule.Required),
	)
}

type TestAiKeyForm struct {
	Provider string `json:"provider"`
	APIKey   string `json:"api_key"`
}

func (f *TestAiKeyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Provider, rule.Required),
		rule.Field(&f.APIKey, rule.Required),
	)
}

func Edit(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	aiSettings, err := model.Query[models.UserAiSettings]().Where("user_id", "=", user.ID).First(r)
	var aiSettingsProp any
	soundSettings := map[string]any{
		"enabled": false,
		"style":   "minimal",
		"volume":  50,
	}
	var isUsingOwnKey bool
	if err == nil {
		soundSettings = map[string]any{
			"enabled": aiSettings.SoundsEnabled,
			"style":   aiSettings.SoundStyle,
			"volume":  aiSettings.SoundVolume,
		}
		isUsingOwnKey = aiSettings.PreferredProvider != "" && aiSettings.PreferredProvider != "system" && aiSettings.HasAPIKeyFor(aiSettings.PreferredProvider)
		aiSettingsProp = map[string]any{
			"preferred_provider": aiSettings.PreferredProvider,
			"preferred_model":    aiSettings.PreferredModel,
			"has_wolinet_key":    aiSettings.HasAPIKeyFor(models.TypeWolinet),
			"wolinet_key_masked": aiSettings.MaskedAPIKeyFor(models.TypeWolinet),
		}
	}
	return inertia.Render("Profile/Edit", inertia.Props{
		"user":                   user,
		"mustVerifyEmail":        false,
		"aiSettings":             aiSettingsProp,
		"canUseOwnKey":           true,
		"isUsingOwnKey":          isUsingOwnKey,
		"providerTypes":          models.ProviderTypes,
		"defaultModels":          models.DefaultModels,
		"modelPricing":           map[string]any{},
		"soundSettings":          soundSettings,
		"soundStyles":            []string{"minimal", "playful", "retro", "sci-fi"},
		"consents":               map[string]bool{"analytics": false, "marketing": false},
		"dataExportEnabled":      true,
		"accountDeletionEnabled": true,
		"isSuperAdmin":           user.IsAdmin(),
	})
}

func Update(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	input, err := r.Validate[UpdateProfileForm]()
	if err != nil {
		return web.Fail(err)
	}
	user.Name = input.Name
	user.Email = input.Email
	if err := model.Save(r, user); err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "profile-updated")
}

func UpdateAiSettings(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	input, err := r.Validate[UpdateAiSettingsForm]()
	if err != nil {
		return web.Fail(err)
	}

	settings, err := model.Query[models.UserAiSettings]().Where("user_id", "=", user.ID).First(r)
	isNew := err != nil
	if isNew {
		settings = models.UserAiSettings{UserID: user.ID}
	}

	settings.PreferredProvider = input.PreferredProvider
	settings.PreferredModel = input.PreferredModel
	if input.WolinetAPIKey != nil && *input.WolinetAPIKey != "" {
		settings.WolinetAPIKey = &crypt.Encrypted[string]{Value: *input.WolinetAPIKey}
	}

	if isNew {
		err = model.Create(r, &settings)
	} else {
		err = model.Save(r, &settings)
	}
	if err != nil {
		return web.Fail(err)
	}
	return web.Back().With("status", "ai-settings-updated")
}

func TestAiKey(r *web.Request) *web.Response {
	input, err := r.Validate[TestAiKeyForm]()
	if err != nil {
		return web.Fail(err)
	}

	list, err := services.From(r).Lango.Models(r, input.APIKey)
	if err != nil {
		return web.JSON(map[string]any{"success": false, "message": err.Error()})
	}
	return web.JSON(map[string]any{"success": true, "message": "Connection successful", "models": list})
}

func UpdateSoundSettings(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	input, err := r.Bind[struct {
		SoundsEnabled bool   `json:"sounds_enabled"`
		SoundStyle    string `json:"sound_style"`
		SoundVolume   int64  `json:"sound_volume"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := model.Query[models.UserAiSettings]().Where("user_id", "=", user.ID).First(r)
	isNew := err != nil
	if isNew {
		settings = models.UserAiSettings{UserID: user.ID, PreferredProvider: "system"}
	}
	settings.SoundsEnabled = input.SoundsEnabled
	if input.SoundStyle != "" {
		settings.SoundStyle = input.SoundStyle
	}
	settings.SoundVolume = input.SoundVolume
	if isNew {
		_ = model.Create(r, &settings)
	} else {
		_ = model.Save(r, &settings)
	}
	return web.Back().With("status", "sound-settings-updated")
}

func RemoveAiKey(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	input, err := r.Bind[struct {
		Provider string `json:"provider"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	settings, err := model.Query[models.UserAiSettings]().Where("user_id", "=", user.ID).First(r)
	if err == nil {
		if input.Provider == models.TypeWolinet || input.Provider == "" {
			settings.WolinetAPIKey = nil
		}
		_ = model.Save(r, &settings)
	}
	return web.Back().With("status", "api-key-removed")
}
