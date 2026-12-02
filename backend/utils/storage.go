package utils

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	vercelBlobAPIBase = "https://blob.vercel-storage.com"
	blobHTTPClient    = &http.Client{Timeout: 30 * time.Second}
)

type vercelBlobPutResponse struct {
	URL string `json:"url"`
}

// UseVercelBlob reports whether Vercel Blob storage is configured via environment variable.
func UseVercelBlob() bool {
	return strings.TrimSpace(os.Getenv("BLOB_READ_WRITE_TOKEN")) != ""
}

// UploadImage stores an image in the specified folder either in Vercel Blob
// (when BLOB_READ_WRITE_TOKEN is configured) or on local disk under ./uploads/<folder>.
func UploadImage(ctx context.Context, folder, filename, contentType string, data []byte) (string, error) {
	cleanFolder := strings.Trim(folder, "/")
	if cleanFolder == "" {
		cleanFolder = "misc"
	}

	token := strings.TrimSpace(os.Getenv("BLOB_READ_WRITE_TOKEN"))
	if token != "" {
		return uploadToVercelBlob(ctx, token, cleanFolder+"/"+filename, contentType, data)
	}
	return saveToLocalDisk(cleanFolder, filename, data)
}

// DeleteImage removes a previously stored image (best-effort).
func DeleteImage(ctx context.Context, imageURL string) {
	if imageURL == "" {
		return
	}

	token := strings.TrimSpace(os.Getenv("BLOB_READ_WRITE_TOKEN"))
	if token != "" && (strings.HasPrefix(imageURL, "http://") || strings.HasPrefix(imageURL, "https://")) {
		_ = deleteFromVercelBlob(ctx, token, imageURL)
		return
	}

	if strings.HasPrefix(imageURL, "/uploads/") {
		oldPath := "." + imageURL
		_ = os.Remove(oldPath)
	}
}

// UploadProductImage stores a product image either in Vercel Blob (when BLOB_READ_WRITE_TOKEN
// is configured) or in local ./uploads/products for local development.
func UploadProductImage(ctx context.Context, filename string, contentType string, data []byte) (string, error) {
	return UploadImage(ctx, "products", filename, contentType, data)
}

// DeleteProductImage removes a previously stored product image (best-effort).
func DeleteProductImage(ctx context.Context, imageURL string) {
	DeleteImage(ctx, imageURL)
}

func uploadToVercelBlob(ctx context.Context, token, pathname, contentType string, data []byte) (string, error) {
	u, err := url.Parse(vercelBlobAPIBase)
	if err != nil {
		return "", fmt.Errorf("invalid vercel blob base url: %w", err)
	}
	u.Path = "/" + strings.TrimLeft(pathname, "/")

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, u.String(), bytes.NewReader(data))
	if err != nil {
		return "", fmt.Errorf("failed to create vercel blob upload request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-api-version", "7")
	req.Header.Set("x-content-type", contentType)
	req.Header.Set("Content-Type", contentType)

	resp, err := blobHTTPClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to upload to vercel blob: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		return "", fmt.Errorf("vercel blob upload failed (status %d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var result vercelBlobPutResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", fmt.Errorf("failed to parse vercel blob response: %w", err)
	}
	if result.URL == "" {
		return "", fmt.Errorf("vercel blob response missing url")
	}

	return result.URL, nil
}

func deleteFromVercelBlob(ctx context.Context, token, blobURL string) error {
	payload, err := json.Marshal(map[string][]string{
		"urls": {blobURL},
	})
	if err != nil {
		return err
	}

	u, err := url.Parse(vercelBlobAPIBase)
	if err != nil {
		return err
	}
	u.Path = "/delete"

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), bytes.NewReader(payload))
	if err != nil {
		return err
	}

	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("x-api-version", "7")
	req.Header.Set("Content-Type", "application/json")

	resp, err := blobHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)
	return nil
}

func saveToLocalDisk(folder, filename string, data []byte) (string, error) {
	uploadDir := filepath.Join(".", "uploads", folder)
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return "", fmt.Errorf("gagal membuat direktori upload: %w", err)
	}

	filePath := filepath.Join(uploadDir, filename)
	if err := os.WriteFile(filePath, data, 0644); err != nil {
		return "", fmt.Errorf("gagal menulis file: %w", err)
	}

	return "/uploads/" + folder + "/" + filename, nil
}
