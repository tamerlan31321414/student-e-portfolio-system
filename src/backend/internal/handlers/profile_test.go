package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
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

type storedProfile struct {
	University string
	Major      string
	Course     *int
	Bio        string
	AvatarURL  string
	UpdatedAt  time.Time
}

type memoryProfileRepo struct {
	mu        sync.RWMutex
	users     *memoryUserRepo
	profiles  map[int64]*storedProfile
	getErr    error
	upsertErr error
}

func newMemoryProfileRepo(users *memoryUserRepo) *memoryProfileRepo {
	return &memoryProfileRepo{
		users:    users,
		profiles: make(map[int64]*storedProfile),
	}
}

func (m *memoryProfileRepo) GetByUserID(ctx context.Context, userID int64) (*models.Profile, error) {
	m.mu.RLock()
	getErr := m.getErr
	m.mu.RUnlock()
	if getErr != nil {
		return nil, getErr
	}

	user, err := m.users.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}

	m.mu.RLock()
	defer m.mu.RUnlock()

	profile := &models.Profile{
		UserID:    user.ID,
		Email:     user.Email,
		Role:      user.Role,
		FullName:  user.FullName,
		UpdatedAt: user.CreatedAt.UTC(),
	}

	if stored, ok := m.profiles[userID]; ok {
		profile.University = stored.University
		profile.Major = stored.Major
		if stored.Course != nil {
			c := *stored.Course
			profile.Course = &c
		}
		profile.Bio = stored.Bio
		profile.AvatarURL = stored.AvatarURL
		profile.UpdatedAt = stored.UpdatedAt.UTC()
	}

	return profile, nil
}

func (m *memoryProfileRepo) Upsert(_ context.Context, userID int64, update models.ProfileUpdate) (*models.Profile, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.upsertErr != nil {
		return nil, m.upsertErr
	}

	m.users.mu.Lock()
	user, ok := m.users.byID[userID]
	if !ok {
		m.users.mu.Unlock()
		return nil, repository.ErrUserNotFound
	}
	user.FullName = update.FullName
	email := user.Email
	role := user.Role
	fullName := user.FullName
	m.users.mu.Unlock()

	now := time.Now().UTC()
	var courseCopy *int
	if update.Course != nil {
		c := *update.Course
		courseCopy = &c
	}

	m.profiles[userID] = &storedProfile{
		University: update.University,
		Major:      update.Major,
		Course:     courseCopy,
		Bio:        update.Bio,
		AvatarURL:  update.AvatarURL,
		UpdatedAt:  now,
	}

	var respCourse *int
	if courseCopy != nil {
		c := *courseCopy
		respCourse = &c
	}

	return &models.Profile{
		UserID:     userID,
		Email:      email,
		Role:       role,
		FullName:   fullName,
		University: update.University,
		Major:      update.Major,
		Course:     respCourse,
		Bio:        update.Bio,
		AvatarURL:  update.AvatarURL,
		UpdatedAt:  now,
	}, nil
}

type profileTestEnv struct {
	engine      *gin.Engine
	userRepo    *memoryUserRepo
	profileRepo *memoryProfileRepo
	tokens      *auth.TokenManager
}

func setupProfileTestEnv() *profileTestEnv {
	gin.SetMode(gin.TestMode)
	userRepo := newMemoryUserRepo()
	profileRepo := newMemoryProfileRepo(userRepo)
	tm := auth.NewTokenManager("unit-test-jwt-secret", time.Hour)

	engine := router.New(router.Dependencies{
		UserRepo:           userRepo,
		ProfileRepo:        profileRepo,
		TokenManager:       tm,
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		DBHealthChecker:    func(_ context.Context) error { return nil },
	})

	return &profileTestEnv{
		engine:      engine,
		userRepo:    userRepo,
		profileRepo: profileRepo,
		tokens:      tm,
	}
}

func registerUserForProfileTest(t *testing.T, engine *gin.Engine, fullName, email string) (string, models.User) {
	t.Helper()

	payload, err := json.Marshal(map[string]string{
		"full_name": fullName,
		"email":     email,
		"password":  "password123",
	})
	if err != nil {
		t.Fatalf("marshal register payload: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, "/api/auth/register", bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on register, got %d: %s", rec.Code, rec.Body.String())
	}

	var resp struct {
		Token string      `json:"token"`
		User  models.User `json:"user"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	return resp.Token, resp.User
}

func TestProfileEmptyDefaults(t *testing.T) {
	env := setupProfileTestEnv()
	token, user := registerUserForProfileTest(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	req := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	env.engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d: %s", rec.Code, rec.Body.String())
	}

	// Verify snake_case JSON keys and explicit null for course.
	var raw map[string]map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode raw response: %v", err)
	}
	rawProfile, ok := raw["profile"]
	if !ok {
		t.Fatalf("expected top-level 'profile' key, got %v", raw)
	}

	requiredKeys := []string{
		"user_id", "email", "role", "full_name",
		"university", "major", "course", "bio", "avatar_url", "updated_at",
	}
	for _, key := range requiredKeys {
		if _, exists := rawProfile[key]; !exists {
			t.Fatalf("expected snake_case key %q in profile response: %s", key, rec.Body.String())
		}
	}
	if rawProfile["course"] != nil {
		t.Fatalf("expected course to be null for empty profile, got %v", rawProfile["course"])
	}

	var resp struct {
		Profile models.Profile `json:"profile"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode profile response: %v", err)
	}

	p := resp.Profile
	if p.UserID != user.ID || p.Email != "murat@aitu.edu.kz" || p.Role != models.RoleStudent || p.FullName != "Murat Tamerlan" {
		t.Fatalf("unexpected base user fields in profile: %+v", p)
	}
	if p.University != "" || p.Major != "" || p.Bio != "" || p.AvatarURL != "" {
		t.Fatalf("expected empty strings for unset profile text fields, got %+v", p)
	}
	if p.Course != nil {
		t.Fatalf("expected nil course for unset profile, got %v", *p.Course)
	}
	if p.UpdatedAt.IsZero() {
		t.Fatalf("expected non-zero updated_at timestamp")
	}
}

func TestProfileUpdateSuccessAndFullNameSync(t *testing.T) {
	env := setupProfileTestEnv()
	token, user := registerUserForProfileTest(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	updatePayload := `{
		"full_name": "Murat Tamerlan Updated",
		"university": "Astana IT University",
		"major": "Software Engineering",
		"course": 4,
		"bio": "Undergraduate student specializing in backend systems and analytics.",
		"avatar_url": "https://example.com/avatars/murat.png"
	}`
	putReq := httptest.NewRequest(http.MethodPut, "/api/profile", bytes.NewBufferString(updatePayload))
	putReq.Header.Set("Content-Type", "application/json")
	putReq.Header.Set("Authorization", "Bearer "+token)
	putRec := httptest.NewRecorder()
	env.engine.ServeHTTP(putRec, putReq)

	if putRec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on PUT /api/profile, got %d: %s", putRec.Code, putRec.Body.String())
	}

	var putResp struct {
		Profile models.Profile `json:"profile"`
	}
	if err := json.Unmarshal(putRec.Body.Bytes(), &putResp); err != nil {
		t.Fatalf("decode PUT response: %v", err)
	}

	p := putResp.Profile
	if p.UserID != user.ID || p.Email != "murat@aitu.edu.kz" || p.Role != models.RoleStudent {
		t.Fatalf("unexpected identity fields: %+v", p)
	}
	if p.FullName != "Murat Tamerlan Updated" {
		t.Fatalf("expected updated full_name, got %q", p.FullName)
	}
	if p.University != "Astana IT University" || p.Major != "Software Engineering" {
		t.Fatalf("unexpected academic fields: %+v", p)
	}
	if p.Course == nil || *p.Course != 4 {
		t.Fatalf("expected course=4, got %v", p.Course)
	}
	if p.Bio != "Undergraduate student specializing in backend systems and analytics." {
		t.Fatalf("unexpected bio: %q", p.Bio)
	}
	if p.AvatarURL != "https://example.com/avatars/murat.png" {
		t.Fatalf("unexpected avatar_url: %q", p.AvatarURL)
	}

	// Verify GET /api/profile returns the updated values.
	getReq := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	getReq.Header.Set("Authorization", "Bearer "+token)
	getRec := httptest.NewRecorder()
	env.engine.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on GET /api/profile, got %d: %s", getRec.Code, getRec.Body.String())
	}
	var getResp struct {
		Profile models.Profile `json:"profile"`
	}
	if err := json.Unmarshal(getRec.Body.Bytes(), &getResp); err != nil {
		t.Fatalf("decode GET response: %v", err)
	}
	if getResp.Profile.FullName != "Murat Tamerlan Updated" || getResp.Profile.Course == nil || *getResp.Profile.Course != 4 {
		t.Fatalf("GET /api/profile did not return persisted update: %+v", getResp.Profile)
	}

	// Verify users.full_name synchronization via GET /api/auth/me.
	meReq := httptest.NewRequest(http.MethodGet, "/api/auth/me", nil)
	meReq.Header.Set("Authorization", "Bearer "+token)
	meRec := httptest.NewRecorder()
	env.engine.ServeHTTP(meRec, meReq)

	if meRec.Code != http.StatusOK {
		t.Fatalf("expected status 200 on GET /api/auth/me, got %d: %s", meRec.Code, meRec.Body.String())
	}
	var meResp struct {
		User models.User `json:"user"`
	}
	if err := json.Unmarshal(meRec.Body.Bytes(), &meResp); err != nil {
		t.Fatalf("decode /api/auth/me response: %v", err)
	}
	if meResp.User.FullName != "Murat Tamerlan Updated" {
		t.Fatalf("expected users.full_name to be synced, got %q", meResp.User.FullName)
	}

	// Verify clearing optional fields (course=null, empty strings).
	clearPayload := `{"full_name":"Murat Tamerlan","course":null,"avatar_url":""}`
	clearReq := httptest.NewRequest(http.MethodPut, "/api/profile", bytes.NewBufferString(clearPayload))
	clearReq.Header.Set("Content-Type", "application/json")
	clearReq.Header.Set("Authorization", "Bearer "+token)
	clearRec := httptest.NewRecorder()
	env.engine.ServeHTTP(clearRec, clearReq)

	if clearRec.Code != http.StatusOK {
		t.Fatalf("expected status 200 when clearing optional fields, got %d: %s", clearRec.Code, clearRec.Body.String())
	}
	var clearResp struct {
		Profile models.Profile `json:"profile"`
	}
	if err := json.Unmarshal(clearRec.Body.Bytes(), &clearResp); err != nil {
		t.Fatalf("decode clear response: %v", err)
	}
	if clearResp.Profile.Course != nil || clearResp.Profile.University != "" || clearResp.Profile.AvatarURL != "" {
		t.Fatalf("expected cleared optional fields, got %+v", clearResp.Profile)
	}
}

func TestProfileValidationErrors(t *testing.T) {
	env := setupProfileTestEnv()
	token, _ := registerUserForProfileTest(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	long256 := strings.Repeat("a", 256)
	long501 := "https://example.com/" + strings.Repeat("a", 481)
	long1001 := strings.Repeat("b", 1001)

	tests := []struct {
		name    string
		payload string
	}{
		{name: "malformed json", payload: `{"full_name":`},
		{name: "missing full_name", payload: `{}`},
		{name: "whitespace full_name", payload: `{"full_name":"   "}`},
		{name: "short full_name ascii", payload: `{"full_name":"A"}`},
		{name: "short full_name unicode", payload: `{"full_name":"А"}`},
		{name: "full_name exceeds 255", payload: `{"full_name":"` + long256 + `"}`},
		{name: "university exceeds 255", payload: `{"full_name":"Murat Tamerlan","university":"` + long256 + `"}`},
		{name: "major exceeds 255", payload: `{"full_name":"Murat Tamerlan","major":"` + long256 + `"}`},
		{name: "course zero", payload: `{"full_name":"Murat Tamerlan","course":0}`},
		{name: "course negative", payload: `{"full_name":"Murat Tamerlan","course":-1}`},
		{name: "course above 6", payload: `{"full_name":"Murat Tamerlan","course":7}`},
		{name: "course float", payload: `{"full_name":"Murat Tamerlan","course":3.5}`},
		{name: "course string", payload: `{"full_name":"Murat Tamerlan","course":"4"}`},
		{name: "bio exceeds 1000", payload: `{"full_name":"Murat Tamerlan","bio":"` + long1001 + `"}`},
		{name: "avatar_url ftp scheme", payload: `{"full_name":"Murat Tamerlan","avatar_url":"ftp://example.com/a.png"}`},
		{name: "avatar_url javascript scheme", payload: `{"full_name":"Murat Tamerlan","avatar_url":"javascript:alert(1)"}`},
		{name: "avatar_url relative path", payload: `{"full_name":"Murat Tamerlan","avatar_url":"/avatars/murat.png"}`},
		{name: "avatar_url empty host", payload: `{"full_name":"Murat Tamerlan","avatar_url":"https://"}`},
		{name: "avatar_url exceeds 500", payload: `{"full_name":"Murat Tamerlan","avatar_url":"` + long501 + `"}`},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPut, "/api/profile", bytes.NewBufferString(tc.payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			env.engine.ServeHTTP(rec, req)

			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 Bad Request for %s, got %d: %s", tc.name, rec.Code, rec.Body.String())
			}

			var errBody map[string]string
			if err := json.Unmarshal(rec.Body.Bytes(), &errBody); err != nil {
				t.Fatalf("expected valid JSON error body, got %q: %v", rec.Body.String(), err)
			}
			if errBody["error"] == "" {
				t.Fatalf("expected non-empty 'error' message in body: %s", rec.Body.String())
			}
		})
	}
}

func TestProfileUnauthorized(t *testing.T) {
	env := setupProfileTestEnv()

	cases := []struct {
		name       string
		method     string
		authHeader string
		body       string
	}{
		{name: "GET without auth", method: http.MethodGet},
		{name: "GET with invalid token", method: http.MethodGet, authHeader: "Bearer invalid.token.here"},
		{name: "GET with non-bearer scheme", method: http.MethodGet, authHeader: "Basic dGVzdDp0ZXN0"},
		{name: "PUT without auth", method: http.MethodPut, body: `{"full_name":"Murat Tamerlan"}`},
		{name: "PUT with invalid token", method: http.MethodPut, authHeader: "Bearer invalid.token.here", body: `{"full_name":"Murat Tamerlan"}`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var bodyReader *bytes.Buffer
			if tc.body != "" {
				bodyReader = bytes.NewBufferString(tc.body)
			} else {
				bodyReader = bytes.NewBuffer(nil)
			}

			req := httptest.NewRequest(tc.method, "/api/profile", bodyReader)
			if tc.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			rec := httptest.NewRecorder()
			env.engine.ServeHTTP(rec, req)

			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401 Unauthorized for %s, got %d: %s", tc.name, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestProfileNotFoundAndInternalError(t *testing.T) {
	env := setupProfileTestEnv()

	// Valid token for a user that does not exist -> 404 Not Found.
	missingUserToken, err := env.tokens.GenerateToken(&models.User{
		ID:    999,
		Email: "ghost@aitu.edu.kz",
		Role:  models.RoleStudent,
	})
	if err != nil {
		t.Fatalf("generate token: %v", err)
	}

	getNotFoundReq := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	getNotFoundReq.Header.Set("Authorization", "Bearer "+missingUserToken)
	getNotFoundRec := httptest.NewRecorder()
	env.engine.ServeHTTP(getNotFoundRec, getNotFoundReq)
	if getNotFoundRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on GET for missing user, got %d: %s", getNotFoundRec.Code, getNotFoundRec.Body.String())
	}

	putNotFoundReq := httptest.NewRequest(http.MethodPut, "/api/profile", bytes.NewBufferString(`{"full_name":"Ghost User"}`))
	putNotFoundReq.Header.Set("Content-Type", "application/json")
	putNotFoundReq.Header.Set("Authorization", "Bearer "+missingUserToken)
	putNotFoundRec := httptest.NewRecorder()
	env.engine.ServeHTTP(putNotFoundRec, putNotFoundReq)
	if putNotFoundRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 on PUT for missing user, got %d: %s", putNotFoundRec.Code, putNotFoundRec.Body.String())
	}

	// Unexpected repository error -> 500 Internal Server Error.
	token, _ := registerUserForProfileTest(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")
	env.profileRepo.getErr = errors.New("db connection lost")
	env.profileRepo.upsertErr = errors.New("db write failed")

	getErrReq := httptest.NewRequest(http.MethodGet, "/api/profile", nil)
	getErrReq.Header.Set("Authorization", "Bearer "+token)
	getErrRec := httptest.NewRecorder()
	env.engine.ServeHTTP(getErrRec, getErrReq)
	if getErrRec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on GET db failure, got %d: %s", getErrRec.Code, getErrRec.Body.String())
	}

	putErrReq := httptest.NewRequest(http.MethodPut, "/api/profile", bytes.NewBufferString(`{"full_name":"Murat Tamerlan"}`))
	putErrReq.Header.Set("Content-Type", "application/json")
	putErrReq.Header.Set("Authorization", "Bearer "+token)
	putErrRec := httptest.NewRecorder()
	env.engine.ServeHTTP(putErrRec, putErrReq)
	if putErrRec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on PUT db failure, got %d: %s", putErrRec.Code, putErrRec.Body.String())
	}
}
