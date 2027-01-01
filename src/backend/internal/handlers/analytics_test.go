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
	"student-e-portfolio-system/backend/internal/router"
)

type memoryAnalyticsCache struct {
	mu          sync.RWMutex
	entries     map[int64]map[string][]byte
	invalidates int
}

func newMemoryAnalyticsCache() *memoryAnalyticsCache {
	return &memoryAnalyticsCache{
		entries: make(map[int64]map[string][]byte),
	}
}

func (c *memoryAnalyticsCache) Get(_ context.Context, userID int64, from, to string) ([]byte, bool, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	userEntries, ok := c.entries[userID]
	if !ok {
		return nil, false, nil
	}
	payload, hit := userEntries[from+"|"+to]
	if !hit {
		return nil, false, nil
	}
	return append([]byte(nil), payload...), true, nil
}

func (c *memoryAnalyticsCache) Set(_ context.Context, userID int64, from, to string, payload []byte, _ time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[userID]; !ok {
		c.entries[userID] = make(map[string][]byte)
	}
	c.entries[userID][from+"|"+to] = append([]byte(nil), payload...)
	return nil
}

func (c *memoryAnalyticsCache) InvalidateUser(_ context.Context, userID int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.entries, userID)
	c.invalidates++
	return nil
}

type memoryAnalyticsRepo struct {
	mu           sync.Mutex
	achievements *memoryAchievementRepo
	calls        int
	forceErr     error
}

func newMemoryAnalyticsRepo(achievements *memoryAchievementRepo) *memoryAnalyticsRepo {
	return &memoryAnalyticsRepo{
		achievements: achievements,
	}
}

func (r *memoryAnalyticsRepo) GetSummary(
	ctx context.Context,
	userID int64,
	filter models.AnalyticsFilter,
) (*models.AnalyticsSummary, error) {
	r.mu.Lock()
	r.calls++
	forceErr := r.forceErr
	r.mu.Unlock()

	if forceErr != nil {
		return nil, forceErr
	}

	all, err := r.achievements.ListByUser(ctx, userID, models.AchievementFilter{})
	if err != nil {
		return nil, err
	}

	filtered := make([]models.Achievement, 0, len(all))
	for _, a := range all {
		if filter.From != "" && a.Date < filter.From {
			continue
		}
		if filter.To != "" && a.Date > filter.To {
			continue
		}
		filtered = append(filtered, a)
	}

	catMap := make(map[string]int)
	monthMap := make(map[string]int)
	for _, a := range filtered {
		catMap[a.Category]++
		if len(a.Date) >= 7 {
			monthMap[a.Date[:7]]++
		}
	}

	byCategory := make([]models.CategoryCount, 0, len(catMap))
	for cat, cnt := range catMap {
		byCategory = append(byCategory, models.CategoryCount{Category: cat, Count: cnt})
	}
	sort.Slice(byCategory, func(i, j int) bool {
		if byCategory[i].Count != byCategory[j].Count {
			return byCategory[i].Count > byCategory[j].Count
		}
		return byCategory[i].Category < byCategory[j].Category
	})

	byMonth := make([]models.MonthCount, 0, len(monthMap))
	for m, cnt := range monthMap {
		byMonth = append(byMonth, models.MonthCount{Month: m, Count: cnt})
	}
	sort.Slice(byMonth, func(i, j int) bool {
		return byMonth[i].Month < byMonth[j].Month
	})

	limit := len(filtered)
	if limit > 5 {
		limit = 5
	}
	recent := make([]models.RecentAchievement, 0, limit)
	for i := 0; i < limit; i++ {
		a := filtered[i]
		recent = append(recent, models.RecentAchievement{
			ID:           a.ID,
			Title:        a.Title,
			Category:     a.Category,
			Date:         a.Date,
			Organization: a.Organization,
			Visibility:   a.Visibility,
		})
	}

	return &models.AnalyticsSummary{
		TotalCount:         len(filtered),
		ByCategory:         byCategory,
		ByMonth:            byMonth,
		RecentAchievements: recent,
	}, nil
}

type analyticsTestEnv struct {
	engine          *gin.Engine
	userRepo        *memoryUserRepo
	achievementRepo *memoryAchievementRepo
	analyticsRepo   *memoryAnalyticsRepo
	cache           *memoryAnalyticsCache
}

func setupAnalyticsTestEnv() *analyticsTestEnv {
	gin.SetMode(gin.TestMode)
	userRepo := newMemoryUserRepo()
	achievementRepo := newMemoryAchievementRepo()
	analyticsRepo := newMemoryAnalyticsRepo(achievementRepo)
	analyticsCache := newMemoryAnalyticsCache()
	tm := auth.NewTokenManager("unit-test-jwt-secret", time.Hour)

	engine := router.New(router.Dependencies{
		UserRepo:           userRepo,
		AchievementRepo:    achievementRepo,
		AnalyticsRepo:      analyticsRepo,
		AnalyticsCache:     analyticsCache,
		AnalyticsCacheTTL:  5 * time.Minute,
		TokenManager:       tm,
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		DBHealthChecker:    func(_ context.Context) error { return nil },
	})

	return &analyticsTestEnv{
		engine:          engine,
		userRepo:        userRepo,
		achievementRepo: achievementRepo,
		analyticsRepo:   analyticsRepo,
		cache:           analyticsCache,
	}
}

func TestAnalyticsEmptySummary(t *testing.T) {
	env := setupAnalyticsTestEnv()
	token, _ := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	req := httptest.NewRequest(http.MethodGet, "/api/analytics/summary", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	env.engine.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK, got %d: %s", rec.Code, rec.Body.String())
	}

	raw := rec.Body.String()
	for _, expected := range []string{`"total_count":0`, `"by_category":[]`, `"by_month":[]`, `"recent_achievements":[]`} {
		if !strings.Contains(raw, expected) {
			t.Fatalf("expected %s in empty analytics response, got %s", expected, raw)
		}
	}
}

func TestAnalyticsAggregationsDateRangeAndCacheInvalidation(t *testing.T) {
	env := setupAnalyticsTestEnv()
	token, _ := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	// Seed 6 achievements across 3 categories and 3 months.
	seed := []string{
		`{"title":"A1","category":"academic","date":"2026-09-10","organization":"AITU"}`,
		`{"title":"A2","category":"academic","date":"2026-10-05","organization":"AITU"}`,
		`{"title":"A3","category":"academic","date":"2026-10-20","organization":"AITU"}`,
		`{"title":"C1","category":"competition","date":"2026-10-25","organization":"ICPC"}`,
		`{"title":"C2","category":"competition","date":"2026-11-15","organization":"Hackathon"}`,
		`{"title":"Cert1","category":"certification","date":"2026-12-10","organization":"AWS"}`,
	}

	var firstID int64
	for i, body := range seed {
		req := httptest.NewRequest(http.MethodPost, "/api/achievements", bytes.NewBufferString(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("seed achievement %d failed: %d %s", i, rec.Code, rec.Body.String())
		}
		if i == 0 {
			var resp struct {
				Achievement models.Achievement `json:"achievement"`
			}
			_ = json.Unmarshal(rec.Body.Bytes(), &resp)
			firstID = resp.Achievement.ID
		}
	}

	// 1. First summary call -> Cache MISS, computes aggregations.
	req1 := httptest.NewRequest(http.MethodGet, "/api/analytics/summary", nil)
	req1.Header.Set("Authorization", "Bearer "+token)
	rec1 := httptest.NewRecorder()
	env.engine.ServeHTTP(rec1, req1)

	if rec1.Code != http.StatusOK || rec1.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("expected 200 MISS on first call, got code=%d cache=%q", rec1.Code, rec1.Header().Get("X-Cache"))
	}

	var s1 models.AnalyticsSummary
	if err := json.Unmarshal(rec1.Body.Bytes(), &s1); err != nil {
		t.Fatalf("decode summary: %v", err)
	}
	if s1.TotalCount != 6 {
		t.Fatalf("expected total_count=6, got %d", s1.TotalCount)
	}
	if len(s1.ByCategory) != 3 || s1.ByCategory[0].Category != "academic" || s1.ByCategory[0].Count != 3 ||
		s1.ByCategory[1].Category != "competition" || s1.ByCategory[1].Count != 2 {
		t.Fatalf("unexpected by_category sorting: %+v", s1.ByCategory)
	}
	if len(s1.ByMonth) != 4 || s1.ByMonth[0].Month != "2026-09" || s1.ByMonth[1].Month != "2026-10" ||
		s1.ByMonth[1].Count != 3 || s1.ByMonth[3].Month != "2026-12" {
		t.Fatalf("unexpected by_month sorting: %+v", s1.ByMonth)
	}
	if len(s1.RecentAchievements) != 5 || s1.RecentAchievements[0].Title != "Cert1" {
		t.Fatalf("expected top 5 recent achievements starting with Cert1, got %+v", s1.RecentAchievements)
	}

	// 2. Second identical call -> Cache HIT (does not increment repository call count).
	callsBefore := env.analyticsRepo.calls
	req2 := httptest.NewRequest(http.MethodGet, "/api/analytics/summary", nil)
	req2.Header.Set("Authorization", "Bearer "+token)
	rec2 := httptest.NewRecorder()
	env.engine.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusOK || rec2.Header().Get("X-Cache") != "HIT" {
		t.Fatalf("expected 200 HIT on second call, got code=%d cache=%q", rec2.Code, rec2.Header().Get("X-Cache"))
	}
	if env.analyticsRepo.calls != callsBefore {
		t.Fatalf("expected cache hit to skip repository query")
	}

	// 3. Date-filtered query (?from=2026-10-01&to=2026-11-30) returns 4 items.
	rangeReq := httptest.NewRequest(http.MethodGet, "/api/analytics/summary?from=2026-10-01&to=2026-11-30", nil)
	rangeReq.Header.Set("Authorization", "Bearer "+token)
	rangeRec := httptest.NewRecorder()
	env.engine.ServeHTTP(rangeRec, rangeReq)
	var rangeSummary models.AnalyticsSummary
	_ = json.Unmarshal(rangeRec.Body.Bytes(), &rangeSummary)
	if rangeRec.Code != http.StatusOK || rangeSummary.TotalCount != 4 {
		t.Fatalf("expected 4 achievements in Oct-Nov range, got code=%d total=%d", rangeRec.Code, rangeSummary.TotalCount)
	}

	// 4. Updating an achievement invalidates cache -> next GET is MISS.
	updReq := httptest.NewRequest(
		http.MethodPut,
		fmt.Sprintf("/api/achievements/%d", firstID),
		bytes.NewBufferString(`{"title":"A1 Updated","category":"project","date":"2026-09-10"}`),
	)
	updReq.Header.Set("Content-Type", "application/json")
	updReq.Header.Set("Authorization", "Bearer "+token)
	updRec := httptest.NewRecorder()
	env.engine.ServeHTTP(updRec, updReq)
	if updRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on update, got %d", updRec.Code)
	}

	afterUpdReq := httptest.NewRequest(http.MethodGet, "/api/analytics/summary", nil)
	afterUpdReq.Header.Set("Authorization", "Bearer "+token)
	afterUpdRec := httptest.NewRecorder()
	env.engine.ServeHTTP(afterUpdRec, afterUpdReq)
	if afterUpdRec.Code != http.StatusOK || afterUpdRec.Header().Get("X-Cache") != "MISS" {
		t.Fatalf("expected cache MISS after achievement update, got code=%d cache=%q", afterUpdRec.Code, afterUpdRec.Header().Get("X-Cache"))
	}

	// 5. Deleting an achievement invalidates cache and decrements total_count to 5.
	delReq := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/achievements/%d", firstID), nil)
	delReq.Header.Set("Authorization", "Bearer "+token)
	delRec := httptest.NewRecorder()
	env.engine.ServeHTTP(delRec, delReq)
	if delRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on delete, got %d", delRec.Code)
	}

	afterDelReq := httptest.NewRequest(http.MethodGet, "/api/analytics/summary", nil)
	afterDelReq.Header.Set("Authorization", "Bearer "+token)
	afterDelRec := httptest.NewRecorder()
	env.engine.ServeHTTP(afterDelRec, afterDelReq)
	var sAfterDel models.AnalyticsSummary
	_ = json.Unmarshal(afterDelRec.Body.Bytes(), &sAfterDel)
	if afterDelRec.Code != http.StatusOK || afterDelRec.Header().Get("X-Cache") != "MISS" || sAfterDel.TotalCount != 5 {
		t.Fatalf("expected MISS and total_count=5 after delete, got code=%d cache=%q total=%d",
			afterDelRec.Code, afterDelRec.Header().Get("X-Cache"), sAfterDel.TotalCount)
	}
}

func TestAnalyticsValidationAuthAndServerErrors(t *testing.T) {
	env := setupAnalyticsTestEnv()
	token, _ := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")

	// Unauthorized -> 401.
	noAuthReq := httptest.NewRequest(http.MethodGet, "/api/analytics/summary", nil)
	noAuthRec := httptest.NewRecorder()
	env.engine.ServeHTTP(noAuthRec, noAuthReq)
	if noAuthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 without token, got %d", noAuthRec.Code)
	}

	// Invalid query parameters -> 400.
	badQueries := []string{
		"/api/analytics/summary?from=2026-02-30",
		"/api/analytics/summary?from=10-12-2026",
		"/api/analytics/summary?to=not-a-date",
		"/api/analytics/summary?from=2026-12-01&to=2026-10-01",
	}
	for _, q := range badQueries {
		req := httptest.NewRequest(http.MethodGet, q, nil)
		req.Header.Set("Authorization", "Bearer "+token)
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for %s, got %d: %s", q, rec.Code, rec.Body.String())
		}
	}

	// Repository error -> 500.
	env.analyticsRepo.forceErr = errors.New("analytics query failed")
	errReq := httptest.NewRequest(http.MethodGet, "/api/analytics/summary", nil)
	errReq.Header.Set("Authorization", "Bearer "+token)
	errRec := httptest.NewRecorder()
	env.engine.ServeHTTP(errRec, errReq)
	if errRec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on analytics repo error, got %d", errRec.Code)
	}
}
