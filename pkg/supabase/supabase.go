package supabase

import (
	"fmt"
	"github.com/azmiagr/lms-project/model"
	"mime/multipart"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	storage_go "github.com/supabase-community/storage-go"
)

type Supabase struct {
	client storage_go.Client
}

type Interface interface {
	UploadFile(file *multipart.FileHeader) (string, error)
	UploadPDF(file *multipart.FileHeader) (string, error)
	DeleteFile(fileURL string) error
	DeleteFileByPath(filePath string) error
	DeleteMultipleFiles(fileURLs []string) error
}

func Init() Interface {
	url := fmt.Sprintf("%s/storage/v1", os.Getenv("SUPABASE_URL"))
	client := storage_go.NewClient(url, os.Getenv("SUPABASE_TOKEN"), nil)

	return Supabase{
		client: *client,
	}
}

func (s Supabase) UploadFile(file *multipart.FileHeader) (string, error) {
	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	path := uuid.NewString() + filepath.Ext(file.Filename)
	contentType, err := model.GetImageType(file)
	if err != nil {
		return "", err
	}

	_, err = s.client.UploadFile(
		os.Getenv("SUPABASE_BUCKET"),
		path,
		src,
		storage_go.FileOptions{
			ContentType: &contentType,
		},
	)

	if err != nil {
		return "", err
	}

	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s",
		os.Getenv("SUPABASE_URL"),
		os.Getenv("SUPABASE_BUCKET"),
		path,
	)

	return publicURL, nil
}

func (s Supabase) UploadPDF(file *multipart.FileHeader) (string, error) {
	if filepath.Ext(file.Filename) != ".pdf" {
		return "", fmt.Errorf("only PDF files are allowed")
	}

	if file.Size > 15*1024*1024 {
		return "", fmt.Errorf("file size exceeds 15MB limit")
	}

	src, err := file.Open()
	if err != nil {
		return "", err
	}
	defer src.Close()

	path := uuid.NewString() + ".pdf"
	contentType := "application/pdf"

	_, err = s.client.UploadFile(
		os.Getenv("SUPABASE_BUCKET"),
		path,
		src,
		storage_go.FileOptions{
			ContentType: &contentType,
		},
	)

	if err != nil {
		return "", err
	}

	publicURL := fmt.Sprintf("%s/storage/v1/object/public/%s/%s",
		os.Getenv("SUPABASE_URL"),
		os.Getenv("SUPABASE_BUCKET"),
		path,
	)

	return publicURL, nil
}

func (s Supabase) DeleteFile(fileURL string) error {
	baseURL := fmt.Sprintf("%s/storage/v1/object/public/%s/",
		os.Getenv("SUPABASE_URL"),
		os.Getenv("SUPABASE_BUCKET"),
	)

	if len(fileURL) <= len(baseURL) {
		return fmt.Errorf("invalid file URL format")
	}

	filePath := fileURL[len(baseURL):]
	if filePath == "" {
		return fmt.Errorf("file path is empty")
	}

	return s.DeleteFileByPath(filePath)
}

func (s Supabase) DeleteFileByPath(filePath string) error {
	if filePath == "" {
		return fmt.Errorf("file path cannot be empty")
	}

	_, err := s.client.RemoveFile(
		os.Getenv("SUPABASE_BUCKET"),
		[]string{filePath},
	)

	if err != nil {
		return fmt.Errorf("failed to delete file: %w", err)
	}

	return nil
}

func (s Supabase) DeleteMultipleFiles(fileURLs []string) error {
	if len(fileURLs) == 0 {
		return fmt.Errorf("no files to delete")
	}

	baseURL := fmt.Sprintf("%s/storage/v1/object/public/%s/",
		os.Getenv("SUPABASE_URL"),
		os.Getenv("SUPABASE_BUCKET"),
	)

	var filePaths []string
	for _, fileURL := range fileURLs {
		if len(fileURL) > len(baseURL) {
			filePath := fileURL[len(baseURL):]
			if filePath != "" {
				filePaths = append(filePaths, filePath)
			}
		}
	}

	if len(filePaths) == 0 {
		return fmt.Errorf("no valid file paths found")
	}

	_, err := s.client.RemoveFile(
		os.Getenv("SUPABASE_BUCKET"),
		filePaths,
	)

	if err != nil {
		return fmt.Errorf("failed to delete files: %w", err)
	}

	return nil
}
