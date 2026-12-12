// Author: Renatus Bernardo, Wolinet AI
package routes

import (
	"strconv"

	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/models"
)

func Channels(channel *routing.Channels) {
	channel.Private("App.Models.User.{id}", func(r *web.Request, user *models.User) (bool, error) {
		return user != nil && strconv.FormatInt(user.ID, 10) == r.PathValue("id"), nil
	})

	channel.Private("session.{sessionId}", func(r *web.Request, user *models.User) (bool, error) {
		if user == nil {
			return false, nil
		}
		_, err := model.Query[models.Project]().
			Where("build_session_id", "=", r.PathValue("sessionId")).
			Where("user_id", "=", user.ID).
			First(r)
		return err == nil, nil
	})
}
