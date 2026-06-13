package routes

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"url-shortner/controllers"
	"url-shortner/middleware"
)

func SetupRoutes(
	controller *controllers.URLController,
) *chi.Mux {

	r := chi.NewRouter()

	r.Use(middleware.Logger)

	fileServer := http.FileServer(
		http.Dir("./web"),
	)

	r.Handle(
		"/static/*",
		http.StripPrefix(
			"/static/",
			fileServer,
		),
	)

	r.Get(
		"/",
		func(
			w http.ResponseWriter,
			r *http.Request,
		) {

			http.ServeFile(
				w,
				r,
				"./web/index.html",
			)
		},
	)

	r.Post(
		"/api/v1/shorten",
		controller.CreateURL,
	)

	r.Get(
		"/api/v1/urls",
		controller.GetRecentURLs,
	)

	r.Get(
		"/{code}",
		controller.RedirectURL,
	)

	return r
}
