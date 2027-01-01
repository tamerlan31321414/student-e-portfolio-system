package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"student-e-portfolio-system/backend/internal/auth"
	"student-e-portfolio-system/backend/internal/models"
	"student-e-portfolio-system/backend/internal/router"
)

type memoryPrivacyRepo struct {
	mu       sync.RWMutex
	users    *memoryUserRepo
	byUserID map[int64]*models.PrivacySettings
	forceErr error
}

func newMemoryPrivacyRepo(users *memoryUserRepo) *memoryPrivacyRepo {
	return &memoryPrivacyRepo{
		users:    users,
		byUserID: make(map[int64]*models.PrivacySettings),
	}
}

func (r *memoryPrivacyRepo) GetByUserID(ctx context.Context, userID int64) (*models.PrivacySettings, error) {
	r.mu.RLock()
	forceErr := r.forceErr
	r.mu.RUnlock()
	if forceErr != nil {
		return nil, forceErr
	}

	user, err := r.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	r.mu.RLock()
	defer r.mu.RUnlock()

	if existing, ok := r.byUserID[userID]; ok {
		cp := *existing
		return &cp, nil
	}

	return &models.PrivacySettings{
		PortfolioVisibility: models.PortfolioVisibilityPrivate,
		ShowEmail:           false,
		ShowAnalytics:       true,
		UpdatedAt:           user.CreatedAt.UTC(),
	}, nil
}

func (r *memoryPrivacyRepo) Upsert(
	ctx context.Context,
	userID int64,
	update models.PrivacySettingsUpdate,
) (*models.PrivacySettings, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.forceErr != nil {
		return nil, r.forceErr
	}

	if _, err := r.users.FindByID(ctx, userID); err != nil {
		return nil, err
	}

	saved := &models.PrivacySettings{
		PortfolioVisibility: update.PortfolioVisibility,
		ShowEmail:           update.ShowEmail,
		ShowAnalytics:       update.ShowAnalytics,
		UpdatedAt:           time.Now().UTC(),
	}
	r.byUserID[userID] = saved

	cp := *saved
	return &cp, nil
}

type privacyTestEnv struct {
	engine      *gin.Engine
	userRepo    *memoryUserRepo
	privacyRepo *memoryPrivacyRepo
}

func setupPrivacyTestEnv() *privacyTestEnv {
	gin.SetMode(gin.TestMode)
	userRepo := newMemoryUserRepo()
	privacyRepo := newMemoryPrivacyRepo(userRepo)
	tm := auth.NewTokenManager("unit-test-jwt-secret", time.Hour)

	engine := router.New(router.Dependencies{
		UserRepo:           userRepo,
		PrivacyRepo:        privacyRepo,
		TokenManager:       tm,
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		DBHealthChecker:    func(_ context.Context) error { return nil },
	})

	return &privacyTestEnv{
		engine:      engine,
		userRepo:    userRepo,
		privacyRepo: privacyRepo,
	}
}

func TestPrivacyDefaultsAndUpdateFlow(t *testing.T) {
	env := setupPrivacyTestEnv()
	token, _ := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	// 1. Default settings for newly created user: private, show_email=false, show_analytics=true.
	getReq := httptest.NewRequest(http.MethodGet, "/api/settings/privacy", nil)
	getReq.Header.Set("Authorization", "Bearer "+token)
	getRec := httptest.NewRecorder()
	env.engine.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on default GET privacy, got %d: %s", getRec.Code, getRec.Body.String())
	}

	var defaultResp struct {
		Privacy models.PrivacySettings `json:"privacy"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &defaultResp); err != nil {
		t.Fatalf("decode default privacy response: %v", err)
	}
	if defaultResp.Privacy.PortfolioVisibility != models.PortfolioVisibilityPrivate ||
		defaultResp.Privacy.ShowEmail != false ||
		defaultResp.Privacy.ShowAnalytics != true ||
		defaultResp.Privacy.UpdatedAt.IsZero() {
		t.Fatalf("unexpected default privacy settings: %+v", defaultResp.Privacy)
	}

	// 2. Update privacy settings.
	putPayload := `{"portfolio_visibility":"public","show_email":true,"show_analytics":false}`
	putReq := httptest.NewRequest(http.MethodPut, "/api/settings/privacy", bytes.NewBufferString(putPayload))
	putReq.Header.Set("Content-Type", "application/json")
	putReq.Header.Set("Authorization", "Bearer "+token)
	putRec := httptest.NewRecorder()
	env.engine.ServeHTTP(putRec, putReq)

	if putRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on PUT privacy, got %d: %s", putRec.Code, putRec.Body.String())
	}

	var updatedResp struct {
		Privacy models.PrivacySettings `json:"privacy"`
	}
	if err := json.Unmarshal(putRec.Body.Bytes(), &updatedResp); err != nil {
		t.Fatalf("decode updated privacy response: %v", err)
	}
	if updatedResp.Privacy.PortfolioVisibility != models.PortfolioVisibilityPublic ||
		!updatedResp.Privacy.ShowEmail ||
		updatedResp.Privacy.ShowAnalytics {
		t.Fatalf("unexpected updated privacy settings: %+v", updatedResp.Privacy)
	}

	// 3. Subsequent GET returns persisted values.
	verifyReq := httptest.NewRequest(http.MethodGet, "/api/settings/privacy", nil)
	verifyReq.Header.Set("Authorization", "Bearer "+token)
	verifyRec := httptest.NewRecorder()
	env.engine.ServeHTTP(verifyRec, verifyReq)
	var verifyResp struct {
		Privacy models.PrivacySettings `json:"privacy"`
	}
	_ = json.Unmarshal(verifyRec.Body.Bytes(), &verifyResp)
	if verifyRec.Code != http.StatusOK || verifyResp.Privacy.PortfolioVisibility != models.PortfolioVisibilityPublic || !verifyResp.Privacy.ShowEmail || verifyResp.Privacy.ShowAnalytics {
		t.Fatalf("GET did not return updated privacy settings: code=%d resp=%+v", verifyRec.Code, verifyResp)
	}
}

func TestPrivacyValidationAuthAndServerErrors(t *testing.T) {
	env := setupPrivacyTestEnv()
	token, _ := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	// Unauthorized cases -> 401.
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		req := httptest.NewRequest(method, "/api/settings/privacy", bytes.NewBufferString(`{"portfolio_visibility":"public","show_email":true,"show_analytics":true}`))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401 for unauthenticated %s privacy, got %d", method, rec.Code)
		}
	}

	// Validation errors -> 400.
	badPayloads := []struct {
		name    string
		payload string
	}{
		{name: "malformed json", payload: `{"portfolio_visibility":`},
		{name: "invalid visibility", payload: `{"portfolio_visibility":"friends","show_email":true,"show_analytics":true}`},
		{name: "missing visibility", payload: `{"show_email":true,"show_analytics":true}`},
		{name: "missing show_email", payload: `{"portfolio_visibility":"public","show_analytics":true}`},
		{name: "missing show_analytics", payload: `{"portfolio_visibility":"public","show_email":false}`},
		{name: "wrong bool type", payload: `{"portfolio_visibility":"public","show_email":"true","show_analytics":true}`},
	}

	for _, tc := range badPayloads {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/api/settings/privacy", bytes.NewBufferString(tc.payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			env.engine.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 for %s, got %d: %s", tc.name, rec.Code, rec.Body.String())
			}
		})
	}

	// Database errors -> 500.
	env.privacyRepo.forceErr = errors.New("db failure")
	for _, method := range []string{http.MethodGet, http.MethodPut} {
		req := httptest.NewRequest(method, "/api/settings/privacy", bytes.NewBufferString(`{"portfolio_visibility":"public","show_email":true,"show_analytics":true}`))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 on %s privacy db failure, got %d", method, rec.Code)
		}
	}
}
