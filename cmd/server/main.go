package main

import (
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"

	"github.com/TechTitons/S3-file-uploader/internal/config"
	"github.com/TechTitons/S3-file-uploader/internal/handler"
	"github.com/TechTitons/S3-file-uploader/internal/routes"
	"github.com/TechTitons/S3-file-uploader/internal/service"
)

func main() {
	err := godotenv.Load()
	if err != nil {
		log.Println(".env file not found")
	}

	cfg := config.LoadAWSConfig()
	s3Service := service.NewS3Service(cfg)
	uploadHandler := handler.NewUploadHandler(s3Service)
	downloadHandler := handler.NewDownloadHandler(s3Service)

	r := chi.NewRouter()
	routes.RegisterRoutes(r, uploadHandler, downloadHandler)

	log.Println("Server started on :8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
