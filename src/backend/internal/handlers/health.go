package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

type DBHealthChecker func(ctx context.Context) error

type HealthHandler struct {
	checkDB DBHealthChecker
}

func NewHealthHandler(checkDB DBHealthChecker) *HealthHandler {
	return &HealthHandler{checkDB: checkDB}
}

func (h *HealthHandler) Health(c *gin.Context) {
	dbStatus := "not_configured"
	if h.checkDB != nil {
		ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
		defer cancel()

		if err := h.checkDB(ctx); err != nil {
			c.JSON(http.StatusServiceUnavailable, gin.H{
				"status":    "degraded",
				"service":   "e-portfolio-backend",
				"database":  "unreachable",
				"timestamp": time.Now().UTC().Format(time.RFC3339),
			})
			return
		}
		dbStatus = "ok"
	}

	c.JSON(http.StatusOK, gin.H{
		"status":    "ok",
		"service":   "e-portfolio-backend",
		"database":  dbStatus,
		"timestamp": time.Now().UTC().Format(time.RFC3339),
	})
}
