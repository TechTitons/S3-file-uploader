package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/TechTitons/S3-file-uploader/internal/model"
	"github.com/TechTitons/S3-file-uploader/internal/service"
)

type DownloadHandler struct {
	s3Service *service.S3Service
}

func NewDownloadHandler(s3Service *service.S3Service) *DownloadHandler {
	return &DownloadHandler{
		s3Service: s3Service,
	}
}

func (h *DownloadHandler) GenerateDownloadURL(w http.ResponseWriter, r *http.Request) {

	key := strings.TrimSpace(r.URL.Query().Get("key"))

	if key == "" {
		http.Error(w, "key query parameter is required", http.StatusBadRequest)
		return
	}

	downloadURL, err := h.s3Service.GenerateDownloadURL(
		context.Background(),
		key,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := model.DownloadURLResponse{
		DownloadURL: downloadURL,
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response)
}