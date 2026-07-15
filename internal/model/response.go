package model

type UploadURLResponse struct {
	Key       string `json:"key"`
	UploadURL string `json:"upload_url"`
}

type DownloadURLResponse struct {
	DownloadURL string `json:"download_url"`
}