package handlers

import (
	"errors"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"student-e-portfolio-system/backend/internal/cache"
	"student-e-portfolio-system/backend/internal/middleware"
	"student-e-portfolio-system/backend/internal/models"
	"student-e-portfolio-system/backend/internal/repository"
	"student-e-portfolio-system/backend/internal/storage"
)

const (
	minAchievementTitleLen = 2
	maxAchievementTitleLen = 255
	maxAchievementDescLen  = 2000
	maxAchievementOrgLen   = 255
	isoDateLayout          = "2006-01-02"
)

type AchievementHandler struct {
	achievements   repository.AchievementRepository
	files          repository.FileRepository
	storage        storage.ObjectStorage
	analyticsCache cache.AnalyticsCache
}

func NewAchievementHandler(
	achievements repository.AchievementRepository,
	files repository.FileRepository,
	objectStorage storage.ObjectStorage,
	analyticsCache cache.AnalyticsCache,
) *AchievementHandler {
	return &AchievementHandler{
		achievements:   achievements,
		files:          files,
		storage:        objectStorage,
		analyticsCache: analyticsCache,
	}
}

type AchievementRequest struct {
	Title        string `json:"title"`
	Category     string `json:"category"`
	Description  string `json:"description"`
	Date         string `json:"date"`
	Organization string `json:"organization"`
	Visibility   string `json:"visibility"`
}

type AchievementListResponse struct {
	Achievements []models.Achievement `json:"achievements"`
	Total        int                  `json:"total"`
}

type AchievementSingleResponse struct {
	Achievement *models.Achievement `json:"achievement"`
}

func (h *AchievementHandler) List(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	category := strings.TrimSpace(c.Query("category"))
	if category != "" && !models.IsValidAchievementCategory(category) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid category query parameter",
		})
		return
	}

	visibility := strings.TrimSpace(c.Query("visibility"))
	if visibility != "" && !models.IsValidAchievementVisibility(visibility) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid visibility query parameter",
		})
		return
	}

	search := strings.TrimSpace(c.Query("search"))

	items, err := h.achievements.ListByUser(c.Request.Context(), userID, models.AchievementFilter{
		Category:   category,
		Visibility: visibility,
		Search:     search,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to list achievements",
		})
		return
	}

	if items == nil {
		items = make([]models.Achievement, 0)
	}
	if h.files != nil && len(items) > 0 {
		ids := make([]int64, len(items))
		for i := range items {
			ids[i] = items[i].ID
		}
		filesByAchievement, err := h.files.ListByAchievementIDs(c.Request.Context(), ids)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to load achievement files",
			})
			return
		}
		for i := range items {
			if attached, ok := filesByAchievement[items[i].ID]; ok && attached != nil {
				items[i].Files = attached
			} else {
				items[i].Files = make([]models.AchievementFile, 0)
			}
		}
	} else {
		for i := range items {
			if items[i].Files == nil {
				items[i].Files = make([]models.AchievementFile, 0)
			}
		}
	}

	c.JSON(http.StatusOK, AchievementListResponse{
		Achievements: items,
		Total:        len(items),
	})
}

func (h *AchievementHandler) Create(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	var req AchievementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid achievement payload",
		})
		return
	}

	input, validationErr := validateAchievementInput(req)
	if validationErr != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": validationErr,
		})
		return
	}

	item, err := h.achievements.Create(c.Request.Context(), userID, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to create achievement",
		})
		return
	}

	if item.Files == nil {
		item.Files = make([]models.AchievementFile, 0)
	}

	h.invalidateAnalyticsCache(c, userID)

	c.JSON(http.StatusCreated, AchievementSingleResponse{
		Achievement: item,
	})
}

func (h *AchievementHandler) GetByID(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	id, ok := parseAchievementID(c)
	if !ok {
		return
	}

	item, err := h.achievements.GetByID(c.Request.Context(), id, userID)
	if err != nil {
		writeAchievementRepoError(c, err, "failed to load achievement")
		return
	}

	if err := h.attachFiles(c, item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to load achievement files",
		})
		return
	}

	c.JSON(http.StatusOK, AchievementSingleResponse{
		Achievement: item,
	})
}

func (h *AchievementHandler) Update(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	id, ok := parseAchievementID(c)
	if !ok {
		return
	}

	var req AchievementRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid achievement payload",
		})
		return
	}

	input, validationErr := validateAchievementInput(req)
	if validationErr != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": validationErr,
		})
		return
	}

	item, err := h.achievements.Update(c.Request.Context(), id, userID, input)
	if err != nil {
		writeAchievementRepoError(c, err, "failed to update achievement")
		return
	}

	if err := h.attachFiles(c, item); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to load achievement files",
		})
		return
	}

	h.invalidateAnalyticsCache(c, userID)

	c.JSON(http.StatusOK, AchievementSingleResponse{
		Achievement: item,
	})
}

func (h *AchievementHandler) Delete(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	id, ok := parseAchievementID(c)
	if !ok {
		return
	}

	var attachedFiles []models.FileRecord
	if h.files != nil {
		if _, err := h.achievements.GetByID(c.Request.Context(), id, userID); err != nil {
			writeAchievementRepoError(c, err, "failed to verify achievement")
			return
		}
		var err error
		attachedFiles, err = h.files.ListByAchievementID(c.Request.Context(), id)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "failed to load achievement files",
			})
			return
		}
	}

	if err := h.achievements.Delete(c.Request.Context(), id, userID); err != nil {
		writeAchievementRepoError(c, err, "failed to delete achievement")
		return
	}

	if h.storage != nil {
		for _, f := range attachedFiles {
			if err := h.storage.DeleteObject(c.Request.Context(), f.ObjectKey); err != nil {
				log.Printf("warning: failed to delete minio object %s for deleted achievement %d: %v", f.ObjectKey, id, err)
			}
		}
	}

	h.invalidateAnalyticsCache(c, userID)

	c.JSON(http.StatusOK, gin.H{
		"message": "achievement deleted",
	})
}

func (h *AchievementHandler) invalidateAnalyticsCache(c *gin.Context, userID int64) {
	if h.analyticsCache == nil {
		return
	}
	if err := h.analyticsCache.InvalidateUser(c.Request.Context(), userID); err != nil {
		log.Printf("warning: failed to invalidate analytics cache for user %d: %v", userID, err)
	}
}

func (h *AchievementHandler) attachFiles(c *gin.Context, item *models.Achievement) error {
	if h.files == nil {
		if item.Files == nil {
			item.Files = make([]models.AchievementFile, 0)
		}
		return nil
	}

	records, err := h.files.ListByAchievementID(c.Request.Context(), item.ID)
	if err != nil {
		return err
	}
	attached := make([]models.AchievementFile, 0, len(records))
	for _, r := range records {
		attached = append(attached, r.ToAchievementFile())
	}
	item.Files = attached
	return nil
}

func (h *AchievementHandler) authenticatedUserID(c *gin.Context) (int64, bool) {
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

func parseAchievementID(c *gin.Context) (int64, bool) {
	id, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid achievement id",
		})
		return 0, false
	}
	return id, true
}

func writeAchievementRepoError(c *gin.Context, err error, fallbackMsg string) {
	switch {
	case errors.Is(err, repository.ErrAchievementNotFound):
		c.JSON(http.StatusNotFound, gin.H{
			"error": "achievement not found",
		})
	case errors.Is(err, repository.ErrAchievementForbidden):
		c.JSON(http.StatusForbidden, gin.H{
			"error": "access to this achievement is forbidden",
		})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": fallbackMsg,
		})
	}
}

func validateAchievementInput(req AchievementRequest) (models.AchievementInput, string) {
	title := strings.TrimSpace(req.Title)
	titleLen := utf8.RuneCountInString(title)
	if titleLen < minAchievementTitleLen || titleLen > maxAchievementTitleLen {
		return models.AchievementInput{}, "title must be between 2 and 255 characters"
	}

	category := strings.TrimSpace(req.Category)
	if !models.IsValidAchievementCategory(category) {
		return models.AchievementInput{}, "category must be one of: academic, competition, certification, project, research, extracurricular, other"
	}

	description := strings.TrimSpace(req.Description)
	if utf8.RuneCountInString(description) > maxAchievementDescLen {
		return models.AchievementInput{}, "description must not exceed 2000 characters"
	}

	dateStr := strings.TrimSpace(req.Date)
	if len(dateStr) != len(isoDateLayout) {
		return models.AchievementInput{}, "date must be a valid YYYY-MM-DD date"
	}
	parsedDate, err := time.Parse(isoDateLayout, dateStr)
	if err != nil || parsedDate.Format(isoDateLayout) != dateStr {
		return models.AchievementInput{}, "date must be a valid YYYY-MM-DD date"
	}

	organization := strings.TrimSpace(req.Organization)
	if utf8.RuneCountInString(organization) > maxAchievementOrgLen {
		return models.AchievementInput{}, "organization must not exceed 255 characters"
	}

	visibility := strings.TrimSpace(req.Visibility)
	if visibility == "" {
		visibility = models.VisibilityPublic
	} else if !models.IsValidAchievementVisibility(visibility) {
		return models.AchievementInput{}, "visibility must be either 'public' or 'private'"
	}

	return models.AchievementInput{
		Title:        title,
		Category:     category,
		Description:  description,
		Date:         dateStr,
		Organization: organization,
		Visibility:   visibility,
	}, ""
}
