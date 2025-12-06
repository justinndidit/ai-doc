package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

func SetupRoutes(handler *Handler) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello from Chi"))
	})
	r.Route("/documents", func(r chi.Router) {
		r.Post("/upload", handler.UploadDocument)
		r.Get("/{id}", handler.GetDocument)
		r.Post("/{id}/analyze", handler.AnalyzeDocument)
	})

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"message": "all good",
			"service": "healthy",
		})
	})

	return r
}
