package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"github.com/gin-gonic/gin"

	"student-e-portfolio-system/backend/internal/middleware"
	"student-e-portfolio-system/backend/internal/models"
	"student-e-portfolio-system/backend/internal/repository"
)

const (
	minFullNameLen   = 2
	maxFullNameLen   = 255
	maxUniversityLen = 255
	maxMajorLen      = 255
	minCourseValue   = 1
	maxCourseValue   = 6
	maxBioLen        = 1000
	maxAvatarURLLen  = 500
)

type ProfileHandler struct {
	profiles repository.ProfileRepository
}

func NewProfileHandler(profiles repository.ProfileRepository) *ProfileHandler {
	return &ProfileHandler{
		profiles: profiles,
	}
}

type UpdateProfileRequest struct {
	FullName   string `json:"full_name"`
	University string `json:"university"`
	Major      string `json:"major"`
	Course     *int   `json:"course"`
	Bio        string `json:"bio"`
	AvatarURL  string `json:"avatar_url"`
}

type ProfileResponse struct {
	Profile *models.Profile `json:"profile"`
}

func (h *ProfileHandler) GetProfile(c *gin.Context) {
	userID, ok := extractAuthenticatedUserID(c)
	if !ok {
		return
	}

	profile, err := h.profiles.GetByUserID(c.Request.Context(), userID)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "profile not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to load profile",
		})
		return
	}

	c.JSON(http.StatusOK, ProfileResponse{
		Profile: profile,
	})
}

func (h *ProfileHandler) UpdateProfile(c *gin.Context) {
	userID, ok := extractAuthenticatedUserID(c)
	if !ok {
		return
	}

	var req UpdateProfileRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "invalid profile payload",
		})
		return
	}

	update, validationErr := validateProfileUpdate(req)
	if validationErr != "" {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": validationErr,
		})
		return
	}

	profile, err := h.profiles.Upsert(c.Request.Context(), userID, update)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			c.JSON(http.StatusNotFound, gin.H{
				"error": "profile not found",
			})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "failed to update profile",
		})
		return
	}

	c.JSON(http.StatusOK, ProfileResponse{
		Profile: profile,
	})
}

func extractAuthenticatedUserID(c *gin.Context) (int64, bool) {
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

func validateProfileUpdate(req UpdateProfileRequest) (models.ProfileUpdate, string) {
	fullName := strings.TrimSpace(req.FullName)
	fullNameLen := utf8.RuneCountInString(fullName)
	if fullNameLen < minFullNameLen || fullNameLen > maxFullNameLen {
		return models.ProfileUpdate{}, "full_name must be between 2 and 255 characters"
	}

	university := strings.TrimSpace(req.University)
	if utf8.RuneCountInString(university) > maxUniversityLen {
		return models.ProfileUpdate{}, "university must not exceed 255 characters"
	}

	major := strings.TrimSpace(req.Major)
	if utf8.RuneCountInString(major) > maxMajorLen {
		return models.ProfileUpdate{}, "major must not exceed 255 characters"
	}

	var course *int
	if req.Course != nil {
		if *req.Course < minCourseValue || *req.Course > maxCourseValue {
			return models.ProfileUpdate{}, "course must be an integer between 1 and 6"
		}
		c := *req.Course
		course = &c
	}

	bio := strings.TrimSpace(req.Bio)
	if utf8.RuneCountInString(bio) > maxBioLen {
		return models.ProfileUpdate{}, "bio must not exceed 1000 characters"
	}

	avatarURL := strings.TrimSpace(req.AvatarURL)
	if avatarURL != "" {
		if utf8.RuneCountInString(avatarURL) > maxAvatarURLLen {
			return models.ProfileUpdate{}, "avatar_url must not exceed 500 characters"
		}
		if !isValidHTTPURL(avatarURL) {
			return models.ProfileUpdate{}, "avatar_url must be a valid http:// or https:// URL"
		}
	}

	return models.ProfileUpdate{
		FullName:   fullName,
		University: university,
		Major:      major,
		Course:     course,
		Bio:        bio,
		AvatarURL:  avatarURL,
	}, ""
}

func isValidHTTPURL(raw string) bool {
	if strings.ContainsAny(raw, " \t\r\n") {
		return false
	}
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	if scheme != "http" && scheme != "https" {
		return false
	}
	return u.Host != "" && u.Hostname() != ""
}
