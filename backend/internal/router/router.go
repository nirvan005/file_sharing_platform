package router

import (
	"log/slog"
	"net/http"

	"file_sharing_platform/internal/config"
	"file_sharing_platform/internal/handler"
	"file_sharing_platform/internal/middleware"

	"github.com/go-chi/chi/v5"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
)

func NewRouter(cfg *config.Config, logger *slog.Logger, authHandler *handler.AuthHandler, fileHandler *handler.FileHandler, systemHandler *handler.SystemHandler) http.Handler {
	r := chi.NewRouter()

	// Base middleware
	r.Use(chiMiddleware.Recoverer)
	r.Use(middleware.RequestLogger(logger))

	// Health & System endpoints
	r.Get("/api/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok"}`))
	})
	r.Get("/api/system/status", systemHandler.GetStatus)

	// Public Auth endpoints
	r.Route("/api/auth", func(r chi.Router) {
		r.Post("/register", authHandler.Register)
		r.Post("/login", authHandler.Login)
		r.Post("/logout", authHandler.Logout)
	})

	// Protected routes
	r.Group(func(r chi.Router) {
		r.Use(middleware.Auth(cfg))
		
		r.Get("/api/me", func(w http.ResponseWriter, req *http.Request) {
			userID, _ := req.Context().Value(middleware.UserIDKey).(string)
			email, _ := req.Context().Value(middleware.EmailKey).(string)
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"id":"` + userID + `","email":"` + email + `"}`))
		})

		r.Route("/api/files", func(r chi.Router) {
			r.Get("/", fileHandler.ListFiles)
			r.Get("/shared", fileHandler.ListSharedFiles)
			r.Delete("/{id}", fileHandler.DeleteFile)
			r.Post("/{id}/share", fileHandler.ShareFile)
			r.Patch("/{id}/rename", fileHandler.RenameFile)
			
			// Upload endpoints
			r.Post("/upload/init", fileHandler.InitUpload)
			r.Post("/upload/{id}/chunk", fileHandler.UploadChunk)
			r.Post("/upload/{id}/complete", fileHandler.CompleteUpload)
			
			// Download
			r.Get("/{id}/download", fileHandler.DownloadFile)
		})
	})

	return r
}
