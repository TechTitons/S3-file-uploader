package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/TechTitons/S3-file-uploader/internal/model"
	"github.com/TechTitons/S3-file-uploader/internal/service"
)

type UploadHandler struct {
	s3Service *service.S3Service
}

func NewUploadHandler(s3Service *service.S3Service) *UploadHandler {
	return &UploadHandler{
		s3Service: s3Service,
	}
}

func (h *UploadHandler) GenerateUploadURL(w http.ResponseWriter, r *http.Request) {

	var req model.UploadRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	req.FileName = strings.TrimSpace(req.FileName)
	req.ContentType = strings.TrimSpace(req.ContentType)

	if req.FileName == "" {
		http.Error(w, "file_name is required", http.StatusBadRequest)
		return
	}

	if req.ContentType == "" {
		http.Error(w, "content_type is required", http.StatusBadRequest)
		return
	}

	uploadURL, key, err := h.s3Service.GenerateUploadURL(
		context.Background(),
		req.FileName,
		req.ContentType,
	)

	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	response := model.UploadURLResponse{
		Key:       key,
		UploadURL: uploadURL,
	}

	w.Header().Set("Content-Type", "application/json")

	w.WriteHeader(http.StatusOK)

	json.NewEncoder(w).Encode(response)
}