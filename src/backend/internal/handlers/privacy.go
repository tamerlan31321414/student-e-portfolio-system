package handlers

import (
	"errors"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"student-e-portfolio-system/backend/internal/middleware"
	"student-e-portfolio-system/backend/internal/models"
	"student-e-portfolio-system/backend/internal/repository"
)

type PrivacyHandler struct {
	privacy repository.PrivacyRepository
}

func NewPrivacyHandler(privacy repository.PrivacyRepository) *PrivacyHandler {
	return &PrivacyHandler{
		privacy: privacy,
	}
}

type UpdatePrivacyRequest struct {
	PortfolioVisibility string `json:"portfolio_visibility"`
	ShowEmail           *bool  `json:"show_email"`
	ShowAnalytics       *bool  `json:"show_analytics"`
}

type PrivacyResponse struct {
	Privacy *models.PrivacySettings `json:"privacy"`
}

func (h *PrivacyHandler) GetPrivacy(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	settings, err := h.privacy.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "user not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to load privacy settings",
		})
		return
	}

	c.JSON(http.StatusOK, PrivacyResponse{
		Privacy: settings,
	})
}

func (h *PrivacyHandler) UpdatePrivacy(c *gin.Context) {
	userID, ok := h.authenticatedUserID(c)
	if !ok {
		return
	}

	var req UpdatePrivacyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid privacy settings payload",
		})
		return
	}

	visibility := strings.TrimSpace(req.PortfolioVisibility)
	if !models.IsValidPortfolioVisibility(visibility) {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "portfolio_visibility must be either 'public' or 'private'",
		})
		return
	}

	if req.ShowEmail == nil || req.ShowAnalytics == nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "show_email and show_analytics boolean fields are required",
		})
		return
	}

	settings, err := h.privacy.Upsert(c.Request.Context(), userID, models.PrivacySettingsUpdate{
		PortfolioVisibility: visibility,
		ShowEmail:           *req.ShowEmail,
		ShowAnalytics:       *req.ShowAnalytics,
	})
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "user not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to update privacy settings",
		})
		return
	}

	c.JSON(http.StatusOK, PrivacyResponse{
		Privacy: settings,
	})
}

func (h *PrivacyHandler) authenticatedUserID(c *gin.Context) (int64, bool) {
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
