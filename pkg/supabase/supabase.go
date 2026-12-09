package supabase

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"path/filepath"
	"strings"
	"time"

	"github.com/fickysp/Iqbal-Laundry-Backend.git/pkg/sentinel"
	"github.com/google/uuid"
	storage_go "github.com/supabase-community/storage-go"
)

const maxFileSize = 5 * 1024 * 1024 // 5 MB

type FileUploadInput struct {
	Content     io.Reader
	Filename    string
	Size        int64
	ContentType string
}

type SupabaseStorage interface {
	UploadFile(input FileUploadInput, folderName string) (string, error)
	DeleteFile(publicURL string) error
}

type supabaseStorage struct {
	client *storage_go.Client
	bucket string
	url    string
}

func NewSupabaseStorage(url, key, bucket string) SupabaseStorage {
	cleanURL := strings.TrimRight(url, "/")
	if cleanURL == "" || key == "" || bucket == "" {
		slog.Error("konfigurasi supabase tidak lengkap",
			"url_empty", cleanURL == "",
			"key_empty", key == "",
			"bucket_empty", bucket == "",
		)
	}

	storageURL := fmt.Sprintf("%s/storage/v1", cleanURL)
	client := storage_go.NewClient(storageURL, key, nil)

	slog.Info("supabase storage diinisialisasi", "storage_url", storageURL, "bucket", bucket)

	return &supabaseStorage{
		client: client,
		bucket: bucket,
		url:    cleanURL,
	}
}

func (s *supabaseStorage) UploadFile(input FileUploadInput, folderName string) (string, error) {
	if s == nil || s.client == nil {
		return "", errors.New("terjadi masalah pada client supabase")
	}

	if input.Size > maxFileSize {
		return "", sentinel.ErrFileTooLarge
	}

	ext := strings.ToLower(filepath.Ext(input.Filename))
	if ext != ".jpg" && ext != ".jpeg" && ext != ".png" && ext != ".webp" {
		return "", sentinel.ErrInvalidFileFormat
	}

	buf := new(bytes.Buffer)
	if _, err := buf.ReadFrom(input.Content); err != nil {
		return "", fmt.Errorf("gagal membaca stream file ke buffer: %w", err)
	}

	uniqueName := fmt.Sprintf("%d_%s%s", time.Now().Unix(), uuid.New().String()[:8], ext)
	cleanFolder := strings.Trim(folderName, "/")
	filePath := fmt.Sprintf("%s/%s", cleanFolder, uniqueName)

	contentType := input.ContentType
	if contentType == "" {
		contentType = "image/jpeg"
	}

	resp, err := s.client.UploadFile(s.bucket, filePath, buf, storage_go.FileOptions{
		ContentType: &contentType,
	})
	if err != nil {
		return "", fmt.Errorf("gagal terhubung ke supabase storage: %w", err)
	}

	if resp.Error != "" {
		return "", fmt.Errorf("gagal mengunggah ke supabase: %s", resp.Error)
	}

	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s", s.url, s.bucket, filePath)
	slog.Info("file berhasil diunggah ke supabase", "path", filePath, "url", publicURL)

	return publicURL, nil
}

func (s *supabaseStorage) DeleteFile(publicURL string) error {
	if s == nil || s.client == nil || publicURL == "" {
		return nil
	}

	// Ekstrak relative filePath dari publicURL
	prefix := fmt.Sprintf("%s/storage/v1/object/public/%s/", s.url, s.bucket)
	if !strings.HasPrefix(publicURL, prefix) {
		return fmt.Errorf("URL tidak sesuai dengan bucket konfigurasi: %s", publicURL)
	}

	filePath := strings.TrimPrefix(publicURL, prefix)
	_, err := s.client.RemoveFile(s.bucket, []string{filePath})
	if err != nil {
		slog.Error("gagal menghapus file rollback di supabase", "error", err, "path", filePath)
		return err
	}

	slog.Info("file berhasil dihapus dari supabase", "path", filePath)
	return nil
}
