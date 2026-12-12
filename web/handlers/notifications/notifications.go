// Author: Renatus Bernardo, Wolinet AI
package notifications

import (
	"net/http"
	"strconv"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	items, err := model.Query[models.UserNotification]().
		Where("user_id", "=", user.ID).
		OrderByDesc("id").
		Limit(30).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}
	if items == nil {
		items = []models.UserNotification{}
	}
	unreadCount, _ := model.Query[models.UserNotification]().
		Where("user_id", "=", user.ID).
		WhereNull("read_at").
		Count(r)
	return web.JSON(map[string]any{
		"notifications": items,
		"unread_count":  unreadCount,
	})
}

func MarkRead(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	id, err := strconv.ParseInt(r.PathValue("notification"), 10, 64)
	if err != nil {
		return web.Abort(http.StatusBadRequest)
	}
	n, err := model.Query[models.UserNotification]().
		Where("id", "=", id).
		Where("user_id", "=", user.ID).
		First(r)
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	now := time.Now().UTC()
	n.ReadAt = &now
	_ = model.Save(r, &n)
	return web.JSON(map[string]any{"ok": true})
}

func MarkAllRead(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	items, _ := model.Query[models.UserNotification]().
		Where("user_id", "=", user.ID).
		WhereNull("read_at").
		Get(r)
	now := time.Now().UTC()
	for i := range items {
		items[i].ReadAt = &now
		_ = model.Save(r, &items[i])
	}
	return web.JSON(map[string]any{"ok": true, "unread_count": 0})
}
