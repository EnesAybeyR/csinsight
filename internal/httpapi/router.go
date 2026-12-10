package httpapi

import (
	"github.com/EnesAybeyR/csinsight/internal/handlers"
	"github.com/go-chi/chi/v5"
)

func GetRouter() *chi.Mux {
	r := chi.NewRouter()
	r.Get("/healthz", handlers.BlaHandler)

	return r
}
