package routes

import (
	"github.com/go-chi/chi/v5"

	"github.com/TechTitons/S3-file-uploader/internal/handler"
)

func RegisterRoutes(r *chi.Mux, uploadHandler *handler.UploadHandler, downloadHandler *handler.DownloadHandler) {
	r.Post("/presigned-upload-url", uploadHandler.GenerateUploadURL)
	r.Get("/presigned-download-url", downloadHandler.GenerateDownloadURL)
}
