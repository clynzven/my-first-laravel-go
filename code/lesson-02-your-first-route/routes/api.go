package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/greetings"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Get("/hello", func(*web.Request) *web.Response {
		return web.Text("Hello World")
	})

	route.Prefix("/greet").Group(func(route *routing.Router) {
		route.Get("/{name}", greetings.Show)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
