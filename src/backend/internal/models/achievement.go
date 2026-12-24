package models

import "time"

const (
	CategoryAcademic        = "academic"
	CategoryCompetition     = "competition"
	CategoryCertification   = "certification"
	CategoryProject         = "project"
	CategoryResearch        = "research"
	CategoryExtracurricular = "extracurricular"
	CategoryOther           = "other"

	VisibilityPublic  = "public"
	VisibilityPrivate = "private"
)

var allowedAchievementCategories = map[string]struct{}{
	CategoryAcademic:        {},
	CategoryCompetition:     {},
	CategoryCertification:   {},
	CategoryProject:         {},
	CategoryResearch:        {},
	CategoryExtracurricular: {},
	CategoryOther:           {},
}

var allowedAchievementVisibilities = map[string]struct{}{
	VisibilityPublic:  {},
	VisibilityPrivate: {},
}

func IsValidAchievementCategory(category string) bool {
	_, ok := allowedAchievementCategories[category]
	return ok
}

func IsValidAchievementVisibility(visibility string) bool {
	_, ok := allowedAchievementVisibilities[visibility]
	return ok
}

type AchievementFile struct {
	ID            int64     `json:"id"`
	AchievementID int64     `json:"achievement_id"`
	FileName      string    `json:"file_name"`
	ContentType   string    `json:"content_type"`
	SizeBytes     int64     `json:"size_bytes"`
	URL           string    `json:"url"`
	CreatedAt     time.Time `json:"created_at"`
}

type Achievement struct {
	ID           int64             `json:"id"`
	UserID       int64             `json:"user_id"`
	Title        string            `json:"title"`
	Category     string            `json:"category"`
	Description  string            `json:"description"`
	Date         string            `json:"date"`
	Organization string            `json:"organization"`
	Visibility   string            `json:"visibility"`
	Files        []AchievementFile `json:"files"`
	CreatedAt    time.Time         `json:"created_at"`
	UpdatedAt    time.Time         `json:"updated_at"`
}

type AchievementInput struct {
	Title        string
	Category     string
	Description  string
	Date         string
	Organization string
	Visibility   string
}

type AchievementFilter struct {
	Category   string
	Visibility string
	Search     string
}
