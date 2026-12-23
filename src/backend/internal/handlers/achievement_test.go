package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sort"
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

type memoryAchievementRepo struct {
	mu       sync.RWMutex
	nextID   int64
	byID     map[int64]*models.Achievement
	forceErr error
}

func newMemoryAchievementRepo() *memoryAchievementRepo {
	return &memoryAchievementRepo{
		nextID: 1,
		byID:   make(map[int64]*models.Achievement),
	}
}

func cloneAchievement(src *models.Achievement) models.Achievement {
	cp := *src
	if src.Files == nil {
		cp.Files = make([]models.AchievementFile, 0)
	} else {
		cp.Files = append(make([]models.AchievementFile, 0, len(src.Files)), src.Files...)
	}
	return cp
}

func (m *memoryAchievementRepo) ListByUser(
	_ context.Context,
	userID int64,
	filter models.AchievementFilter,
) ([]models.Achievement, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.forceErr != nil {
		return nil, m.forceErr
	}

	searchLower := strings.ToLower(filter.Search)
	result := make([]models.Achievement, 0)
	for _, item := range m.byID {
		if item.UserID != userID {
			continue
		}
		if filter.Category != "" && item.Category != filter.Category {
			continue
		}
		if filter.Visibility != "" && item.Visibility != filter.Visibility {
			continue
		}
		if searchLower != "" {
			inTitle := strings.Contains(strings.ToLower(item.Title), searchLower)
			inOrg := strings.Contains(strings.ToLower(item.Organization), searchLower)
			if !inTitle && !inOrg {
				continue
			}
		}
		result = append(result, cloneAchievement(item))
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].Date != result[j].Date {
			return result[i].Date > result[j].Date
		}
		return result[i].ID > result[j].ID
	})

	return result, nil
}

func (m *memoryAchievementRepo) Create(
	_ context.Context,
	userID int64,
	input models.AchievementInput,
) (*models.Achievement, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.forceErr != nil {
		return nil, m.forceErr
	}

	now := time.Now().UTC()
	item := &models.Achievement{
		ID:           m.nextID,
		UserID:       userID,
		Title:        input.Title,
		Category:     input.Category,
		Description:  input.Description,
		Date:         input.Date,
		Organization: input.Organization,
		Visibility:   input.Visibility,
		Files:        make([]models.AchievementFile, 0),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	m.nextID++
	m.byID[item.ID] = item

	cp := cloneAchievement(item)
	return &cp, nil
}

func (m *memoryAchievementRepo) GetByID(
	_ context.Context,
	id, userID int64,
) (*models.Achievement, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.forceErr != nil {
		return nil, m.forceErr
	}

	item, ok := m.byID[id]
	if !ok {
		return nil, repository.ErrAchievementNotFound
	}
	if item.UserID != userID {
		return nil, repository.ErrAchievementForbidden
	}

	cp := cloneAchievement(item)
	return &cp, nil
}

func (m *memoryAchievementRepo) Update(
	_ context.Context,
	id, userID int64,
	input models.AchievementInput,
) (*models.Achievement, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.forceErr != nil {
		return nil, m.forceErr
	}

	item, ok := m.byID[id]
	if !ok {
		return nil, repository.ErrAchievementNotFound
	}
	if item.UserID != userID {
		return nil, repository.ErrAchievementForbidden
	}

	item.Title = input.Title
	item.Category = input.Category
	item.Description = input.Description
	item.Date = input.Date
	item.Organization = input.Organization
	item.Visibility = input.Visibility
	item.UpdatedAt = time.Now().UTC()

	cp := cloneAchievement(item)
	return &cp, nil
}

func (m *memoryAchievementRepo) Delete(_ context.Context, id, userID int64) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.forceErr != nil {
		return m.forceErr
	}

	item, ok := m.byID[id]
	if !ok {
		return repository.ErrAchievementNotFound
	}
	if item.UserID != userID {
		return repository.ErrAchievementForbidden
	}

	delete(m.byID, id)
	return nil
}

type achievementTestEnv struct {
	engine          *gin.Engine
	userRepo        *memoryUserRepo
	achievementRepo *memoryAchievementRepo
	tokens          *auth.TokenManager
}

func setupAchievementTestEnv() *achievementTestEnv {
	gin.SetMode(gin.TestMode)
	userRepo := newMemoryUserRepo()
	achievementRepo := newMemoryAchievementRepo()
	tm := auth.NewTokenManager("unit-test-jwt-secret", time.Hour)

	engine := router.New(router.Dependencies{
		UserRepo:           userRepo,
		AchievementRepo:    achievementRepo,
		TokenManager:       tm,
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		DBHealthChecker:    func(_ context.Context) error { return nil },
	})

	return &achievementTestEnv{
		engine:          engine,
		userRepo:        userRepo,
		achievementRepo: achievementRepo,
		tokens:          tm,
	}
}

func registerAchievementTestUser(t *testing.T, engine *gin.Engine, fullName, email string) (string, models.User) {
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

func TestAchievementsEmptyList(t *testing.T) {
	env := setupAchievementTestEnv()
	token, _ := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	req := httptest.NewRequest(http.MethodGet, "/api/achievements", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	env.engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	// Ensure empty slice serializes as [] rather than null.
	if !strings.Contains(rec.Body.String(), `"achievements":[]`) {
		t.Fatalf("expected empty array '[]' for achievements, got %s", rec.Body.String())
	}

	var resp struct {
		Achievements []models.Achievement `json:"achievements"`
		Total        int                  `json:"total"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if len(resp.Achievements) != 0 || resp.Total != 0 {
		t.Fatalf("expected 0 achievements, got len=%d total=%d", len(resp.Achievements), resp.Total)
	}
}

func TestAchievementCRUDAndFilteringFlow(t *testing.T) {
	env := setupAchievementTestEnv()
	token, user := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	// 1. Create first achievement (omitting visibility -> defaults to "public").
	create1 := `{
		"title": "1st Place — AITU Hackathon 2026",
		"category": "competition",
		"description": "Built a real-time student analytics prototype in 24 hours.",
		"date": "2026-10-12",
		"organization": "Astana IT University"
	}`
	req1 := httptest.NewRequest(http.MethodPost, "/api/achievements", bytes.NewBufferString(create1))
	req1.Header.Set("Content-Type", "application/json")
	req1.Header.Set("Authorization", "Bearer "+token)
	rec1 := httptest.NewRecorder()
	env.engine.ServeHTTP(rec1, req1)

	if rec1.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created, got %d: %s", rec1.Code, rec1.Body.String())
	}
	if !strings.Contains(rec1.Body.String(), `"files":[]`) {
		t.Fatalf("expected empty array '[]' for files, got %s", rec1.Body.String())
	}

	var created1 struct {
		Achievement models.Achievement `json:"achievement"`
	}
	if err := json.Unmarshal(rec1.Body.Bytes(), &created1); err != nil {
		t.Fatalf("decode created1: %v", err)
	}
	if created1.Achievement.UserID != user.ID || created1.Achievement.Visibility != models.VisibilityPublic {
		t.Fatalf("unexpected created1 achievement: %+v", created1.Achievement)
	}

	// 2. Create second achievement (same date, higher ID, private visibility).
	create2 := `{
		"title": "Internal Research Draft",
		"category": "research",
		"description": "Draft paper on distributed systems.",
		"date": "2026-10-12",
		"organization": "AITU Lab",
		"visibility": "private"
	}`
	req2 := httptest.NewRequest(http.MethodPost, "/api/achievements", bytes.NewBufferString(create2))
	req2.Header.Set("Content-Type", "application/json")
	req2.Header.Set("Authorization", "Bearer "+token)
	rec2 := httptest.NewRecorder()
	env.engine.ServeHTTP(rec2, req2)
	if rec2.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for second achievement, got %d: %s", rec2.Code, rec2.Body.String())
	}

	// 3. Create third achievement (newer date).
	create3 := `{
		"title": "AWS Cloud Practitioner",
		"category": "certification",
		"date": "2026-12-10",
		"organization": "Amazon Web Services",
		"visibility": "public"
	}`
	req3 := httptest.NewRequest(http.MethodPost, "/api/achievements", bytes.NewBufferString(create3))
	req3.Header.Set("Content-Type", "application/json")
	req3.Header.Set("Authorization", "Bearer "+token)
	rec3 := httptest.NewRecorder()
	env.engine.ServeHTTP(rec3, req3)
	if rec3.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for third achievement, got %d: %s", rec3.Code, rec3.Body.String())
	}

	// 4. List all: verify ordering date DESC, id DESC -> [ID 3 (2026-12-10), ID 2 (2026-10-12), ID 1 (2026-10-12)].
	listReq := httptest.NewRequest(http.MethodGet, "/api/achievements", nil)
	listReq.Header.Set("Authorization", "Bearer "+token)
	listRec := httptest.NewRecorder()
	env.engine.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK on list, got %d: %s", listRec.Code, listRec.Body.String())
	}
	var listResp struct {
		Achievements []models.Achievement `json:"achievements"`
		Total        int                  `json:"total"`
	}
	if err := json.Unmarshal(listRec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if listResp.Total != 3 || len(listResp.Achievements) != 3 {
		t.Fatalf("expected 3 achievements, got total=%d len=%d", listResp.Total, len(listResp.Achievements))
	}
	if listResp.Achievements[0].ID != 3 || listResp.Achievements[1].ID != 2 || listResp.Achievements[2].ID != 1 {
		t.Fatalf("expected order [3, 2, 1], got [%d, %d, %d]",
			listResp.Achievements[0].ID, listResp.Achievements[1].ID, listResp.Achievements[2].ID)
	}

	// 5. Filter by category=competition.
	catReq := httptest.NewRequest(http.MethodGet, "/api/achievements?category=competition", nil)
	catReq.Header.Set("Authorization", "Bearer "+token)
	catRec := httptest.NewRecorder()
	env.engine.ServeHTTP(catRec, catReq)
	var catResp struct {
		Achievements []models.Achievement `json:"achievements"`
		Total        int                  `json:"total"`
	}
	_ = json.Unmarshal(catRec.Body.Bytes(), &catResp)
	if catRec.Code != http.StatusOK || catResp.Total != 1 || catResp.Achievements[0].Category != models.CategoryCompetition {
		t.Fatalf("unexpected category filter response: code=%d resp=%+v", catRec.Code, catResp)
	}

	// 6. Filter by visibility=private.
	visReq := httptest.NewRequest(http.MethodGet, "/api/achievements?visibility=private", nil)
	visReq.Header.Set("Authorization", "Bearer "+token)
	visRec := httptest.NewRecorder()
	env.engine.ServeHTTP(visRec, visReq)
	var visResp struct {
		Achievements []models.Achievement `json:"achievements"`
		Total        int                  `json:"total"`
	}
	_ = json.Unmarshal(visRec.Body.Bytes(), &visResp)
	if visRec.Code != http.StatusOK || visResp.Total != 1 || visResp.Achievements[0].Visibility != models.VisibilityPrivate {
		t.Fatalf("unexpected visibility filter response: code=%d resp=%+v", visRec.Code, visResp)
	}

	// 7. Filter by search (case-insensitive match against organization).
	searchReq := httptest.NewRequest(http.MethodGet, "/api/achievements?search=amazon", nil)
	searchReq.Header.Set("Authorization", "Bearer "+token)
	searchRec := httptest.NewRecorder()
	env.engine.ServeHTTP(searchRec, searchReq)
	var searchResp struct {
		Achievements []models.Achievement `json:"achievements"`
		Total        int                  `json:"total"`
	}
	_ = json.Unmarshal(searchRec.Body.Bytes(), &searchResp)
	if searchRec.Code != http.StatusOK || searchResp.Total != 1 || searchResp.Achievements[0].Title != "AWS Cloud Practitioner" {
		t.Fatalf("unexpected search filter response: code=%d resp=%+v", searchRec.Code, searchResp)
	}

	// 8. GET /api/achievements/:id
	targetURL := fmt.Sprintf("/api/achievements/%d", created1.Achievement.ID)
	getReq := httptest.NewRequest(http.MethodGet, targetURL, nil)
	getReq.Header.Set("Authorization", "Bearer "+token)
	getRec := httptest.NewRecorder()
	env.engine.ServeHTTP(getRec, getReq)
	if getRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET %s, got %d: %s", targetURL, getRec.Code, getRec.Body.String())
	}

	// 9. PUT /api/achievements/:id
	updatePayload := `{
		"title": "1st Place — AITU Hackathon 2026 (Updated)",
		"category": "competition",
		"description": "Updated description.",
		"date": "2026-10-12",
		"organization": "Astana IT University",
		"visibility": "private"
	}`
	putReq := httptest.NewRequest(http.MethodPut, targetURL, bytes.NewBufferString(updatePayload))
	putReq.Header.Set("Content-Type", "application/json")
	putReq.Header.Set("Authorization", "Bearer "+token)
	putRec := httptest.NewRecorder()
	env.engine.ServeHTTP(putRec, putReq)
	if putRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on PUT %s, got %d: %s", targetURL, putRec.Code, putRec.Body.String())
	}

	var putResp struct {
		Achievement models.Achievement `json:"achievement"`
	}
	if err := json.Unmarshal(putRec.Body.Bytes(), &putResp); err != nil {
		t.Fatalf("decode PUT response: %v", err)
	}
	if putResp.Achievement.Title != "1st Place — AITU Hackathon 2026 (Updated)" ||
		putResp.Achievement.Visibility != models.VisibilityPrivate {
		t.Fatalf("unexpected updated achievement: %+v", putResp.Achievement)
	}

	// 10. DELETE /api/achievements/:id
	delReq := httptest.NewRequest(http.MethodDelete, targetURL, nil)
	delReq.Header.Set("Authorization", "Bearer "+token)
	delRec := httptest.NewRecorder()
	env.engine.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on DELETE %s, got %d: %s", targetURL, delRec.Code, delRec.Body.String())
	}
	var delBody map[string]string
	if err := json.Unmarshal(delRec.Body.Bytes(), &delBody); err != nil || delBody["message"] != "achievement deleted" {
		t.Fatalf("expected message='achievement deleted', got %s", delRec.Body.String())
	}

	// Subsequent GET must return 404 Not Found.
	afterDelReq := httptest.NewRequest(http.MethodGet, targetURL, nil)
	afterDelReq.Header.Set("Authorization", "Bearer "+token)
	afterDelRec := httptest.NewRecorder()
	env.engine.ServeHTTP(afterDelRec, afterDelReq)
	if afterDelRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", afterDelRec.Code)
	}
}

func TestAchievementOwnershipForbiddenAndNotFound(t *testing.T) {
	env := setupAchievementTestEnv()
	tokenOwner, _ := registerAchievementTestUser(t, env.engine, "Owner Student", "owner@aitu.edu.kz")
	tokenOther, _ := registerAchievementTestUser(t, env.engine, "Other Student", "other@aitu.edu.kz")

	// Owner creates achievement.
	payload := `{"title":"Dean's List","category":"academic","date":"2026-06-01"}`
	createReq := httptest.NewRequest(http.MethodPost, "/api/achievements", bytes.NewBufferString(payload))
	createReq.Header.Set("Content-Type", "application/json")
	createReq.Header.Set("Authorization", "Bearer "+tokenOwner)
	createRec := httptest.NewRecorder()
	env.engine.ServeHTTP(createRec, createReq)
	if createRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", createRec.Code)
	}

	var created struct {
		Achievement models.Achievement `json:"achievement"`
	}
	_ = json.Unmarshal(createRec.Body.Bytes(), &created)
	url := fmt.Sprintf("/api/achievements/%d", created.Achievement.ID)

	// Other user's list must be empty.
	otherListReq := httptest.NewRequest(http.MethodGet, "/api/achievements", nil)
	otherListReq.Header.Set("Authorization", "Bearer "+tokenOther)
	otherListRec := httptest.NewRecorder()
	env.engine.ServeHTTP(otherListRec, otherListReq)
	var otherList struct {
		Total int `json:"total"`
	}
	_ = json.Unmarshal(otherListRec.Body.Bytes(), &otherList)
	if otherList.Total != 0 {
		t.Fatalf("expected 0 achievements for other user, got %d", otherList.Total)
	}

	// Other user attempting GET, PUT, DELETE on owner's achievement -> 403 Forbidden.
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		var body *bytes.Buffer
		if method == http.MethodPut {
			body = bytes.NewBufferString(payload)
		} else {
			body = bytes.NewBuffer(nil)
		}
		req := httptest.NewRequest(method, url, body)
		if method == http.MethodPut {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Authorization", "Bearer "+tokenOther)
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 Forbidden on %s %s by non-owner, got %d: %s", method, url, rec.Code, rec.Body.String())
		}
	}

	// Non-existent achievement ID -> 404 Not Found on GET, PUT, DELETE.
	for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		var body *bytes.Buffer
		if method == http.MethodPut {
			body = bytes.NewBufferString(payload)
		} else {
			body = bytes.NewBuffer(nil)
		}
		req := httptest.NewRequest(method, "/api/achievements/9999", body)
		if method == http.MethodPut {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Authorization", "Bearer "+tokenOwner)
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotFound {
			t.Fatalf("expected 404 Not Found on %s /api/achievements/9999, got %d: %s", method, rec.Code, rec.Body.String())
		}
	}
}

func TestAchievementValidationErrors(t *testing.T) {
	env := setupAchievementTestEnv()
	token, _ := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	// Invalid query parameters on GET /api/achievements -> 400.
	for _, badQuery := range []string{
		"/api/achievements?category=invalid",
		"/api/achievements?visibility=friends",
	} {
		req := httptest.NewRequest(http.MethodGet, badQuery, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for %s, got %d", badQuery, rec.Code)
		}
	}

	// Invalid :id parameter on GET, PUT, DELETE -> 400.
	for _, badID := range []string{"abc", "0", "-5"} {
		for _, method := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
			req := httptest.NewRequest(method, "/api/achievements/"+badID, bytes.NewBufferString(`{"title":"Valid","category":"academic","date":"2026-10-12"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			env.engine.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 for %s /api/achievements/%s, got %d", method, badID, rec.Code)
			}
		}
	}

	long256 := strings.Repeat("a", 256)
	long2001 := strings.Repeat("d", 2001)

	badPayloads := []struct {
		name    string
		payload string
	}{
		{name: "malformed json", payload: `{"title":`},
		{name: "missing title", payload: `{"category":"academic","date":"2026-10-12"}`},
		{name: "short title ascii", payload: `{"title":"A","category":"academic","date":"2026-10-12"}`},
		{name: "short title unicode", payload: `{"title":"Я","category":"academic","date":"2026-10-12"}`},
		{name: "title exceeds 255", payload: `{"title":"` + long256 + `","category":"academic","date":"2026-10-12"}`},
		{name: "invalid category", payload: `{"title":"Valid Title","category":"sports","date":"2026-10-12"}`},
		{name: "description exceeds 2000", payload: `{"title":"Valid Title","category":"academic","description":"` + long2001 + `","date":"2026-10-12"}`},
		{name: "missing date", payload: `{"title":"Valid Title","category":"academic"}`},
		{name: "wrong date format", payload: `{"title":"Valid Title","category":"academic","date":"12-10-2026"}`},
		{name: "impossible calendar date", payload: `{"title":"Valid Title","category":"academic","date":"2026-02-30"}`},
		{name: "organization exceeds 255", payload: `{"title":"Valid Title","category":"academic","date":"2026-10-12","organization":"` + long256 + `"}`},
		{name: "invalid visibility", payload: `{"title":"Valid Title","category":"academic","date":"2026-10-12","visibility":"unlisted"}`},
	}

	for _, tc := range badPayloads {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/api/achievements", bytes.NewBufferString(tc.payload))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			rec := httptest.NewRecorder()
			env.engine.ServeHTTP(rec, req)
			if rec.Code != http.StatusBadRequest {
				t.Fatalf("expected 400 for %s, got %d: %s", tc.name, rec.Code, rec.Body.String())
			}
		})
	}
}

func TestAchievementUnauthorizedAndInternalErrors(t *testing.T) {
	env := setupAchievementTestEnv()

	endpoints := []struct {
		method string
		path   string
		body   string
	}{
		{method: http.MethodGet, path: "/api/achievements"},
		{method: http.MethodPost, path: "/api/achievements", body: `{"title":"Valid","category":"academic","date":"2026-10-12"}`},
		{method: http.MethodGet, path: "/api/achievements/1"},
		{method: http.MethodPut, path: "/api/achievements/1", body: `{"title":"Valid","category":"academic","date":"2026-10-12"}`},
		{method: http.MethodDelete, path: "/api/achievements/1"},
	}

	// 1. Missing and invalid token -> 401 on all 5 routes.
	for _, ep := range endpoints {
		for _, authHeader := range []string{"", "Bearer bad.jwt.token"} {
			req := httptest.NewRequest(ep.method, ep.path, bytes.NewBufferString(ep.body))
			if ep.body != "" {
				req.Header.Set("Content-Type", "application/json")
			}
			if authHeader != "" {
				req.Header.Set("Authorization", authHeader)
			}
			rec := httptest.NewRecorder()
			env.engine.ServeHTTP(rec, req)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("expected 401 on %s %s (auth=%q), got %d", ep.method, ep.path, authHeader, rec.Code)
			}
		}
	}

	// 2. Repository failure -> 500 on all 5 routes.
	token, _ := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")
	env.achievementRepo.forceErr = errors.New("database unreachable")

	for _, ep := range endpoints {
		req := httptest.NewRequest(ep.method, ep.path, bytes.NewBufferString(ep.body))
		if ep.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500 on %s %s when repo fails, got %d: %s", ep.method, ep.path, rec.Code, rec.Body.String())
		}
	}
}
