package plans

import (
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// Index lists the purchasable plans in display order.
func Index(r *web.Request) *web.Response {
	list, err := model.Query[models.Plan]().
		WhereEq("is_active", true).
		OrderBy("sort_order").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(list)
}
