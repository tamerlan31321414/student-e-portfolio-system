package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"

	"student-e-portfolio-system/backend/internal/auth"
	"student-e-portfolio-system/backend/internal/models"
	"student-e-portfolio-system/backend/internal/repository"
	"student-e-portfolio-system/backend/internal/router"
)

type memoryUserRepo struct {
	mu     sync.RWMutex
	nextID int64
	byID   map[int64]*models.User
	byMail map[string]*models.User
}

func newMemoryUserRepo() *memoryUserRepo {
	return &memoryUserRepo{
		nextID: 1,
		byID:   make(map[int64]*models.User),
		byMail: make(map[string]*models.User),
	}
}

func (m *memoryUserRepo) Create(_ context.Context, user *models.User) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	email := strings.ToLower(strings.TrimSpace(user.Email))
	if _, exists := m.byMail[email]; exists {
		return repository.ErrEmailAlreadyExists
	}

	user.ID = m.nextID
	m.nextID++
	user.Email = email
	user.CreatedAt = time.Now().UTC()

	copyUser := *user
	m.byID[user.ID] = &copyUser
	m.byMail[email] = &copyUser
	return nil
}

func (m *memoryUserRepo) FindByEmail(_ context.Context, email string) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	user, ok := m.byMail[strings.ToLower(strings.TrimSpace(email))]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	copyUser := *user
	return &copyUser, nil
}

func (m *memoryUserRepo) FindByID(_ context.Context, id int64) (*models.User, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	user, ok := m.byID[id]
	if !ok {
		return nil, repository.ErrUserNotFound
	}
	copyUser := *user
	return &copyUser, nil
}

func setupTestRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	repo := newMemoryUserRepo()
	tm := auth.NewTokenManager("unit-test-jwt-secret", time.Hour)

	return router.New(router.Dependencies{
		UserRepo:           repo,
		TokenManager:       tm,
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		DBHealthChecker:    func(_ context.Context) error { return nil },
	})
}

func TestHealthEndpoint(t *testing.T) {
	r := setupTestRouter()

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to parse json response: %v", err)
	}
	if body["status"] != "ok" {
		t.Fatalf("expected status=ok, got %v", body["status"])
	}
}

func TestRegisterLoginAndMeFlow(t *testing.T) {
	r := setupTestRouter()

	// 1. Register new student
	regPayload := `{"full_name":"Dilnaz Kairkulova","email":"dilnaz@aitu.edu.kz","password":"password123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(regPayload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status 201 on register, got %d: %s", rec.Code, rec.Body.String())
	}

	var regResp struct {
		Token string      `json:"token"`
		User  models.User `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &regResp); err != nil {
		t.Fatalf("failed to decode register response: %v", err)
	}
	if regResp.Token == "" {
		t.Fatalf("expected non-empty JWT token")
	}
	if regResp.User.Email != "dilnaz@aitu.edu.kz" || regResp.User.Role != models.RoleStudent {
		t.Fatalf("unexpected registered user: %+v", regResp.User)
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Fatalf("response must never expose password_hash")
	}

	// 2. Duplicate registration must return 409 Conflict
	dupReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(regPayload))
	dupReq.Header.Set("Content-Type", "application/json")
	dupRec := httptest.NewRecorder()
	r.ServeHTTP(dupRec, dupReq)

	if dupRec.Code != http.StatusConflict {
		t.Fatalf("expected status 409 on duplicate email, got %d", dupRec.Code)
	}

	// 3. Login with valid credentials
	loginPayload := `{"email":"dilnaz@aitu.edu.kz","password":"password123"}`
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(loginPayload))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	r.ServeHTTP(loginRec, loginReq)

	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on login, got %d: %s", loginRec.Code, loginRec.Body.String())
	}

	var loginResp struct {
		Token string      `json:"token"`
		User  models.User `json:"user"`
	}
	if err := json.Unmarshal(loginRec.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}
	if loginResp.Token == "" {
		t.Fatalf("expected non-empty token on login")
	}

	// 4. Access protected /api/auth/me with Bearer token
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+loginResp.Token)
	meRec := httptest.NewRecorder()
	r.ServeHTTP(meRec, meReq)

	if meRec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on /api/auth/me, got %d: %s", meRec.Code, meRec.Body.String())
	}

	var meResp struct {
		User models.User `json:"user"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &meResp); err != nil {
		t.Fatalf("failed to decode /api/auth/me response: %v", err)
	}
	if meResp.User.FullName != "Dilnaz Kairkulova" || meResp.User.Email != "dilnaz@aitu.edu.kz" {
		t.Fatalf("unexpected user from /api/auth/me: %+v", meResp.User)
	}
}

func TestAuthErrorCases(t *testing.T) {
	r := setupTestRouter()

	// Missing token on /api/auth/me -> 401
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meRec := httptest.NewRecorder()
	r.ServeHTTP(meRec, meReq)
	if meRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when missing Authorization header, got %d", meRec.Code)
	}

	// Invalid token on /api/auth/me -> 401
	badReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	badReq.Header.Set("Authorization", "Bearer invalid.token.here")
	badRec := httptest.NewRecorder()
	r.ServeHTTP(badRec, badReq)
	if badRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for invalid token, got %d", badRec.Code)
	}

	// Invalid login credentials -> 401
	loginReq := httptest.NewRequest(http.MethodPost, "/api/auth/login", bytes.NewBufferString(`{"email":"unknown@aitu.edu.kz","password":"wrong"}`))
	loginReq.Header.Set("Content-Type", "application/json")
	loginRec := httptest.NewRecorder()
	r.ServeHTTP(loginRec, loginReq)
	if loginRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for unknown user, got %d", loginRec.Code)
	}

	// Invalid register payload -> 400
	badRegReq := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewBufferString(`{"full_name":"A","email":"not-an-email","password":"123"}`))
	badRegReq.Header.Set("Content-Type", "application/json")
	badRegRec := httptest.NewRecorder()
	r.ServeHTTP(badRegRec, badRegReq)
	if badRegRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid registration payload, got %d", badRegRec.Code)
	}
}

func TestCORSPreflightForFrontend(t *testing.T) {
	r := setupTestRouter()

	req := httptest.NewRequest(http.MethodOptions, "/api/auth/login", nil)
	req.Header.Set("Origin", "http://localhost:5173")
	req.Header.Set("Access-Control-Request-Method", "POST")
	req.Header.Set("Access-Control-Request-Headers", "Content-Type, Authorization")
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5173" {
		t.Fatalf("expected Access-Control-Allow-Origin http://localhost:5173, got %q", rec.Header().Get("Access-Control-Allow-Origin"))
	}
}
