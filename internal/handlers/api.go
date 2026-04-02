package handlers

import (
	"github.com/Omar-Brika/GoAPI/internal/middleware"
	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

func Handlers(r *chi.Mux) {
	//Global middlewares
	r.Use(chimiddleware.StripSlashes)

	r.Route("/account", func(router chi.Router) {
		// Middlewares for account routes
		router.Use(middleware.Authorization)

		router.Get("/coins", GetCoinsBalance)
	})
}
