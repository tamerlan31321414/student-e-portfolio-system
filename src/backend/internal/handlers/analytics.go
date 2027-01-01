package handlers

import (
	"encoding/json"
	"log"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"student-e-portfolio-system/backend/internal/cache"
	"student-e-portfolio-system/backend/internal/middleware"
	"student-e-portfolio-system/backend/internal/models"
	"student-e-portfolio-system/backend/internal/repository"
)

const defaultAnalyticsCacheTTL = 5 * time.Minute

type AnalyticsHandler struct {
	analytics repository.AnalyticsRepository
	cache     cache.AnalyticsCache
	cacheTTL  time.Duration
}

func NewAnalyticsHandler(
	analytics repository.AnalyticsRepository,
	analyticsCache cache.AnalyticsCache,
	cacheTTL time.Duration,
) *AnalyticsHandler {
	if cacheTTL <= 0 {
		cacheTTL = defaultAnalyticsCacheTTL
	}
	return &AnalyticsHandler{
		analytics: analytics,
		cache:     analyticsCache,
		cacheTTL:  cacheTTL,
	}
}

func (h *AnalyticsHandler) GetSummary(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	fromStr := strings.TrimSpace(c.Query("from"))
	toStr := strings.TrimSpace(c.Query("to"))

	var (
		fromDate time.Time
		toDate   time.Time
		err      error
	)

	if fromStr != "" {
		fromDate, err = parseStrictISODate(fromStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "from must be a valid YYYY-MM-DD date",
			})
			return
		}
	}

	if toStr != "" {
		toDate, err = parseStrictISODate(toStr)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": "to must be a valid YYYY-MM-DD date",
			})
			return
		}
	}

	if fromStr != "" && toStr != "" && fromDate.After(toDate) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "from date must not be after to date",
		})
		return
	}

	if h.cache != nil {
		cached, hit, err := h.cache.Get(c.Request.Context(), userID, fromStr, toStr)
		if err != nil {
			log.Printf("warning: analytics cache get failed for user %d: %v", userID, err)
		} else if hit {
			c.Header("X-Cache", "HIT")
			c.Data(http.StatusOK, "application/json; charset=utf-8", cached)
			return
		}
	}

	summary, err := h.analytics.GetSummary(c.Request.Context(), userID, models.AnalyticsFilter{
		From: fromStr,
		To:   toStr,
	})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to load analytics summary",
		})
		return
	}

	normalizeAnalyticsSummary(summary)

	payload, err := json.Marshal(summary)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to serialize analytics summary",
		})
		return
	}

	if h.cache != nil {
		if err := h.cache.Set(c.Request.Context(), userID, fromStr, toStr, payload, h.cacheTTL); err != nil {
			log.Printf("warning: analytics cache set failed for user %d: %v", userID, err)
		}
	}

	c.Header("X-Cache", "MISS")
	c.Data(http.StatusOK, "application/json; charset=utf-8", payload)
}

func (h *AnalyticsHandler) authenticatedUserID(c *gin.Context) (int64, bool) {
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

func parseStrictISODate(raw string) (time.Time, error) {
	if len(raw) != len(isoDateLayout) {
		return time.Time{}, http.ErrNotSupported
	}
	parsed, err := time.Parse(isoDateLayout, raw)
	if err != nil || parsed.Format(isoDateLayout) != raw {
		return time.Time{}, http.ErrNotSupported
	}
	return parsed, nil
}

func normalizeAnalyticsSummary(s *models.AnalyticsSummary) {
	if s.ByCategory == nil {
		s.ByCategory = make([]models.CategoryCount, 0)
	}
	if s.ByMonth == nil {
		s.ByMonth = make([]models.MonthCount, 0)
	}
	if s.RecentAchievements == nil {
		s.RecentAchievements = make([]models.RecentAchievement, 0)
	}
}
