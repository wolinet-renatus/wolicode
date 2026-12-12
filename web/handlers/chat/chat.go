// Author: Renatus Bernardo, Wolinet AI
package chat

import (
	"encoding/json"
	"net/http"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type SendMessageForm struct {
	Message string `json:"message"`
}

func (f *SendMessageForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Message, rule.Required, rule.Max(50000)),
	)
}

func Send(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	p, err := model.Query[models.Project]().
		Where("id", "=", r.PathValue("project")).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}

	input, err := r.Validate[SendMessageForm]()
	if err != nil {
		return web.Fail(err)
	}

	var history []map[string]any
	if p.ConversationHistory != nil && *p.ConversationHistory != "" {
		_ = json.Unmarshal([]byte(*p.ConversationHistory), &history)
	}
	history = append(history, map[string]any{
		"role":      "user",
		"content":   input.Message,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
	encoded, _ := json.Marshal(history)
	raw := string(encoded)
	p.ConversationHistory = &raw
	if err := model.Save(r, &p); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"ok":      true,
		"history": history,
	})
}
