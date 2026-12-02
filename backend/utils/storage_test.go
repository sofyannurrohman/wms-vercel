package utils

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestUploadProductImage_VercelBlob(t *testing.T) {
	var receivedPath string
	var receivedAuth string
	var receivedContentType string
	var receivedBody []byte

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("expected PUT, got %s", r.Method)
		}
		receivedPath = r.URL.Path
		receivedAuth = r.Header.Get("Authorization")
		receivedContentType = r.Header.Get("Content-Type")
		receivedBody, _ = io.ReadAll(r.Body)

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]string{
			"url": "https://demo.public.blob.vercel-storage.com/products/1_abc12345.png",
		})
	}))
	defer server.Close()

	origBase := vercelBlobAPIBase
	origClient := blobHTTPClient
	vercelBlobAPIBase = server.URL
	blobHTTPClient = server.Client()
	defer func() {
		vercelBlobAPIBase = origBase
		blobHTTPClient = origClient
	}()

	t.Setenv("BLOB_READ_WRITE_TOKEN", "vercel_blob_rw_test_token")

	payload := []byte("fake-png-bytes")
	gotURL, err := UploadProductImage(context.Background(), "1_abc12345.png", "image/png", payload)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if gotURL != "https://demo.public.blob.vercel-storage.com/products/1_abc12345.png" {
		t.Fatalf("unexpected URL: %s", gotURL)
	}
	if receivedPath != "/products/1_abc12345.png" {
		t.Fatalf("unexpected blob pathname: %s", receivedPath)
	}
	if receivedAuth != "Bearer vercel_blob_rw_test_token" {
		t.Fatalf("unexpected auth header: %s", receivedAuth)
	}
	if receivedContentType != "image/png" {
		t.Fatalf("unexpected content-type: %s", receivedContentType)
	}
	if string(receivedBody) != string(payload) {
		t.Fatalf("unexpected body: %q", string(receivedBody))
	}
}

func TestUploadAndDeleteProductImage_LocalFallback(t *testing.T) {
	tmpDir := t.TempDir()
	origWD, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(origWD) }()

	t.Setenv("BLOB_READ_WRITE_TOKEN", "")

	urlPath, err := UploadProductImage(context.Background(), "2_deadbeef.jpg", "image/jpeg", []byte("jpeg-data"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if urlPath != "/uploads/products/2_deadbeef.jpg" {
		t.Fatalf("unexpected local path: %s", urlPath)
	}

	savedFile := filepath.Join(tmpDir, "uploads", "products", "2_deadbeef.jpg")
	if _, err := os.Stat(savedFile); err != nil {
		t.Fatalf("expected file to exist at %s: %v", savedFile, err)
	}

	DeleteProductImage(context.Background(), urlPath)
	if _, err := os.Stat(savedFile); !os.IsNotExist(err) {
		t.Fatalf("expected file to be deleted, stat err=%v", err)
	}
}

func TestJWT_GenerateAndValidate(t *testing.T) {
	t.Setenv("JWT_SECRET", "super-secret-key-for-unit-testing-32chars")

	tok, err := GenerateToken(42, "admin")
	if err != nil {
		t.Fatalf("GenerateToken failed: %v", err)
	}
	if strings.TrimSpace(tok) == "" {
		t.Fatal("expected non-empty token")
	}

	claims, err := ValidateToken(tok)
	if err != nil {
		t.Fatalf("ValidateToken failed: %v", err)
	}
	if claims.UserID != 42 || claims.Role != "admin" {
		t.Fatalf("unexpected claims: %+v", claims)
	}
}
