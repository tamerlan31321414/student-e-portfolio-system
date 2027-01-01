package models

import (
	"fmt"
	"time"
)

const MaxFileSizeBytes int64 = 10 * 1024 * 1024 // 10 MB (10485760 bytes)

var allowedFileMIMETypes = map[string]string{
	"application/pdf": ".pdf",
	"image/png":       ".png",
	"image/jpeg":      ".jpg",
	"image/webp":      ".webp",
}

func IsAllowedFileMIME(contentType string) bool {
	_, ok := allowedFileMIMETypes[contentType]
	return ok
}

func ExtensionForFileMIME(contentType string) string {
	return allowedFileMIMETypes[contentType]
}

type FileRecord struct {
	ID            int64     `json:"id"`
	AchievementID int64     `json:"achievement_id"`
	UserID        int64     `json:"-"`
	FileName      string    `json:"file_name"`
	ContentType   string    `json:"content_type"`
	SizeBytes     int64     `json:"size_bytes"`
	ObjectKey     string    `json:"-"`
	URL           string    `json:"url"`
	CreatedAt     time.Time `json:"created_at"`
}

func (f *FileRecord) PopulateURL() {
	f.URL = fmt.Sprintf("/api/files/%d", f.ID)
}

func (f FileRecord) ToAchievementFile() AchievementFile {
	return AchievementFile{
		ID:            f.ID,
		AchievementID: f.AchievementID,
		FileName:      f.FileName,
		ContentType:   f.ContentType,
		SizeBytes:     f.SizeBytes,
		URL:           f.URL,
		CreatedAt:     f.CreatedAt,
	}
}
