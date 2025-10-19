package api

import (
	"anagrams/internal/service"
	"anagrams/pkg/cache"
	"anagrams/pkg/storage"
	"anagrams/utils/logger"

	"github.com/go-chi/chi/middleware"
	"github.com/go-chi/chi/v5"
)

func InitRoutes() *chi.Mux {
	repo := storage.NewStorage()
	cache := cache.NewCache()
	anagramsSrv := service.NewAnagramsService(repo, cache)
	srv := NewService(anagramsSrv)

	r := chi.NewRouter()
	r.Use(middleware.RequestID)
	r.Use(middleware.Recoverer)
	r.Use(logger.Logger)

	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/health", srv.Health)
		r.Route("/anagrams", func(r chi.Router) {
			r.Post("/group", srv.GroupAnagrams)
			r.Get("/groups/{id}", srv.Group)
			r.Get("/stats", srv.Stats)
			r.Delete("/cache", srv.ClearCache)
			r.Post("/upload", srv.UploadFile)
		})
	})

	return r
}
