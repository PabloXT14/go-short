package api

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func NewHandler() http.Handler {
	r := chi.NewMux()

	// MIDDLEWARES
	r.Use(middleware.Recoverer)
	r.Use(middleware.RequestID)
	r.Use(middleware.Logger)

	// ROUTES
	r.Post("/api/shorten", handlePost)
	r.Get("/{code}", handleGet)

	return r
}

type PostBody struct {
	Url string `json:"url"`
}

type Response struct {
	Error string `json:"error,omitempty"`
	Data  any    `json:"data,omitempty"`
}

func handlePost(w http.ResponseWriter, r *http.Request) {

}

func handleGet(w http.ResponseWriter, r *http.Request) {

}
