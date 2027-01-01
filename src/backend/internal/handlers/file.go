package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"student-e-portfolio-system/backend/internal/middleware"
	"student-e-portfolio-system/backend/internal/models"
	"student-e-portfolio-system/backend/internal/repository"
	"student-e-portfolio-system/backend/internal/storage"
)

const (
	maxMultipartRequestOverhead = 1 << 20 // 1 MiB for multipart headers/boundaries
	maxStoredFileNameLen        = 255
)

type FileHandler struct {
	achievements repository.AchievementRepository
	files        repository.FileRepository
	storage      storage.ObjectStorage
}

func NewFileHandler(
	achievements repository.AchievementRepository,
	files repository.FileRepository,
	objectStorage storage.ObjectStorage,
) *FileHandler {
	return &FileHandler{
		achievements: achievements,
		files:        files,
		storage:      objectStorage,
	}
}

type FileUploadResponse struct {
	File *models.FileRecord `json:"file"`
}

func (h *FileHandler) Upload(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	achievementID, ok := parsePositiveIDParam(c, "id", "invalid achievement id")
	if !ok {
		return
	}

	if _, err := h.achievements.GetByID(c.Request.Context(), achievementID, userID); err != nil {
		writeAchievementRepoError(c, err, "failed to verify achievement")
		return
	}

	c.Request.Body = http.MaxBytesReader(
		c.Writer,
		c.Request.Body,
		models.MaxFileSizeBytes+maxMultipartRequestOverhead,
	)

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": "file exceeds maximum allowed size of 10MB",
			})
			return
		}
		if errors.Is(err, http.ErrMissingFile) {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "file form field is required",
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid multipart form payload",
		})
		return
	}
	defer file.Close()

	if header.Size > models.MaxFileSizeBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"error": "file exceeds maximum allowed size of 10MB",
		})
		return
	}

	data, err := io.ReadAll(io.LimitReader(file, models.MaxFileSizeBytes+1))
	if err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			c.JSON(http.StatusRequestEntityTooLarge, gin.H{
				"error": "file exceeds maximum allowed size of 10MB",
			})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "failed to read uploaded file",
		})
		return
	}

	if int64(len(data)) > models.MaxFileSizeBytes {
		c.JSON(http.StatusRequestEntityTooLarge, gin.H{
			"error": "file exceeds maximum allowed size of 10MB",
		})
		return
	}
	if len(data) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "uploaded file must not be empty",
		})
		return
	}

	detectedMIME := http.DetectContentType(data)
	if !models.IsAllowedFileMIME(detectedMIME) {
		c.JSON(http.StatusUnsupportedMediaType, gin.H{
			"error": "unsupported file type; allowed: PDF, PNG, JPEG, WebP",
		})
		return
	}

	if h.storage == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "file storage is not configured",
		})
		return
	}

	safeName := sanitizeFileName(header.Filename, detectedMIME)
	objectKey := fmt.Sprintf(
		"users/%d/achievements/%d/%s%s",
		userID,
		achievementID,
		uuid.NewString(),
		models.ExtensionForFileMIME(detectedMIME),
	)

	if err := h.storage.PutObject(
		c.Request.Context(),
		objectKey,
		bytes.NewReader(data),
		int64(len(data)),
		detectedMIME,
	); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to upload file to storage",
		})
		return
	}

	record := &models.FileRecord{
		AchievementID: achievementID,
		UserID:        userID,
		FileName:      safeName,
		ContentType:   detectedMIME,
		SizeBytes:     int64(len(data)),
		ObjectKey:     objectKey,
	}

	if err := h.files.Create(c.Request.Context(), record); err != nil {
		_ = h.storage.DeleteObject(c.Request.Context(), objectKey)
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to save file metadata",
		})
		return
	}

	c.JSON(http.StatusCreated, FileUploadResponse{
		File: record,
	})
}

func (h *FileHandler) Download(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	fileID, ok := parsePositiveIDParam(c, "id", "invalid file id")
	if !ok {
		return
	}

	record, err := h.files.GetByID(c.Request.Context(), fileID, userID)
	if err != nil {
		writeFileRepoError(c, err, "failed to load file metadata")
		return
	}

	if h.storage == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "file storage is not configured",
		})
		return
	}

	obj, err := h.storage.GetObject(c.Request.Context(), record.ObjectKey)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to retrieve file from storage",
		})
		return
	}
	defer obj.Close()

	disposition := "inline"
	if strings.EqualFold(strings.TrimSpace(c.Query("download")), "true") {
		disposition = "attachment"
	}

	extraHeaders := map[string]string{
		"Content-Disposition": fmt.Sprintf(`%s; filename="%s"`, disposition, escapeContentDispositionFilename(record.FileName)),
	}

	c.DataFromReader(http.StatusOK, record.SizeBytes, record.ContentType, obj, extraHeaders)
}

func (h *FileHandler) Delete(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	fileID, ok := parsePositiveIDParam(c, "id", "invalid file id")
	if !ok {
		return
	}

	record, err := h.files.GetByID(c.Request.Context(), fileID, userID)
	if err != nil {
		writeFileRepoError(c, err, "failed to load file metadata")
		return
	}

	if h.storage == nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "file storage is not configured",
		})
		return
	}

	if err := h.storage.DeleteObject(c.Request.Context(), record.ObjectKey); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to delete file from storage",
		})
		return
	}

	if err := h.files.Delete(c.Request.Context(), fileID, userID); err != nil {
		writeFileRepoError(c, err, "failed to delete file metadata")
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "file deleted",
	})
}

func (h *FileHandler) authenticatedUserID(c *gin.Context) (int64, bool) {
	rawID, exists := c.Get(middleware.ContextUserIDKey)
	if !exists {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "authentication required",
		})
		return 0, false
	}

	userID, ok := rawID.(int64)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "invalid authentication context",
		})
		return 0, false
	}

	return userID, true
}

func parsePositiveIDParam(c *gin.Context, paramName, errMsg string) (int64, bool) {
	id, err := strconv.ParseInt(c.Param(paramName), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": errMsg,
		})
		return 0, false
	}
	return id, true
}

func writeFileRepoError(c *gin.Context, err error, fallbackMsg string) {
	switch {
	case errors.Is(err, repository.ErrFileNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"error": "file not found",
		})
	case errors.Is(err, repository.ErrFileForbidden):
		c.JSON(http.StatusForbidden, gin.H{
			"error": "access to this file is forbidden",
		})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fallbackMsg,
		})
	}
}

func sanitizeFileName(raw, contentType string) string {
	// Normalize Windows and POSIX path separators before taking base name.
	normalized := strings.ReplaceAll(strings.TrimSpace(raw), `\`, "/")
	base := filepath.Base(normalized)
	base = strings.Map(func(r rune) rune {
		if r < 32 || r == '"' || r == '\\' || r == '/' {
			return '_'
		}
		return r
	}, base)
	base = strings.TrimSpace(base)
	if base == "" || base == "." || base == ".." {
		base = "document" + models.ExtensionForFileMIME(contentType)
	}
	if utf8.RuneCountInString(base) > maxStoredFileNameLen {
		runes := []rune(base)
		base = string(runes[:maxStoredFileNameLen])
	}
	return base
}

func escapeContentDispositionFilename(name string) string {
	replacer := strings.NewReplacer(`"`, "", "\r", "", "\n", "", `\`, "_")
	safe := replacer.Replace(name)
	if safe == "" {
		return "file"
	}
	return safe
}
