package validator

import (
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
)

func ValidateImageFile(file *multipart.FileHeader, maxSizeMB int) error {
	if file == nil {
		return errors.New("file is required")
	}

	maxSize := int64(maxSizeMB * 1024 * 1024)
	if file.Size > maxSize {
		return fmt.Errorf("file size exceeds %dMB limit", maxSizeMB)
	}

	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowedExts := []string{".png", ".jpg", ".jpeg"}

	isValidExt := false
	for _, allowedExt := range allowedExts {
		if ext == allowedExt {
			isValidExt = true
			break
		}
	}

	if !isValidExt {
		return errors.New("only PNG, JPG, and JPEG files are allowed")
	}

	fileContent, err := file.Open()
	if err != nil {
		return fmt.Errorf("failed to open file: %w", err)
	}
	defer fileContent.Close()

	buffer := make([]byte, 512)
	_, err = fileContent.Read(buffer)
	if err != nil {
		return fmt.Errorf("failed to read file: %w", err)
	}

	mimeType := http.DetectContentType(buffer)
	allowedMimes := []string{"image/png", "image/jpeg"}

	isValidMime := false
	for _, allowedMime := range allowedMimes {
		if mimeType == allowedMime {
			isValidMime = true
			break
		}
	}

	if !isValidMime {
		return fmt.Errorf("invalid image format, detected: %s", mimeType)
	}

	return nil
}
