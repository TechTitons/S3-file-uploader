package model

type UploadRequest struct {
	FileName    string `json:"file_name"`
	ContentType string `json:"content_type"`
}
