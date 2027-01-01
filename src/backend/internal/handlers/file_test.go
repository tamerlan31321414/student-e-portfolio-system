package handlers_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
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

type memoryObjectStorage struct {
	mu        sync.RWMutex
	objects   map[string][]byte
	putErr    error
	getErr    error
	deleteErr error
}

func newMemoryObjectStorage() *memoryObjectStorage {
	return &memoryObjectStorage{
		objects: make(map[string][]byte),
	}
}

func (s *memoryObjectStorage) PutObject(_ context.Context, objectKey string, reader io.Reader, _ int64, _ string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.putErr != nil {
		return s.putErr
	}
	data, err := io.ReadAll(reader)
	if err != nil {
		return err
	}
	s.objects[objectKey] = data
	return nil
}

func (s *memoryObjectStorage) GetObject(_ context.Context, objectKey string) (io.ReadCloser, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	if s.getErr != nil {
		return nil, s.getErr
	}
	data, ok := s.objects[objectKey]
	if !ok {
		return nil, errors.New("object not found")
	}
	cp := append([]byte(nil), data...)
	return io.NopCloser(bytes.NewReader(cp)), nil
}

func (s *memoryObjectStorage) DeleteObject(_ context.Context, objectKey string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.deleteErr != nil {
		return s.deleteErr
	}
	delete(s.objects, objectKey)
	return nil
}

func (s *memoryObjectStorage) count() int {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return len(s.objects)
}

type memoryFileRepo struct {
	mu        sync.RWMutex
	nextID    int64
	byID      map[int64]*models.FileRecord
	createErr error
	deleteErr error
}

func newMemoryFileRepo() *memoryFileRepo {
	return &memoryFileRepo{
		nextID: 1,
		byID:   make(map[int64]*models.FileRecord),
	}
}

func (r *memoryFileRepo) Create(_ context.Context, record *models.FileRecord) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.createErr != nil {
		return r.createErr
	}
	record.ID = r.nextID
	r.nextID++
	record.CreatedAt = time.Now().UTC()
	record.PopulateURL()
	cp := *record
	r.byID[record.ID] = &cp
	return nil
}

func (r *memoryFileRepo) GetByID(_ context.Context, id, userID int64) (*models.FileRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	rec, ok := r.byID[id]
	if !ok {
		return nil, repository.ErrFileNotFound
	}
	if rec.UserID != userID {
		return nil, repository.ErrFileForbidden
	}
	cp := *rec
	return &cp, nil
}

func (r *memoryFileRepo) ListByAchievementID(_ context.Context, achievementID int64) ([]models.FileRecord, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]models.FileRecord, 0)
	for _, rec := range r.byID {
		if rec.AchievementID == achievementID {
			out = append(out, *rec)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func (r *memoryFileRepo) ListByAchievementIDs(_ context.Context, achievementIDs []int64) (map[int64][]models.AchievementFile, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	idSet := make(map[int64]struct{}, len(achievementIDs))
	for _, id := range achievementIDs {
		idSet[id] = struct{}{}
	}
	grouped := make(map[int64][]models.AchievementFile, len(achievementIDs))
	for _, rec := range r.byID {
		if _, ok := idSet[rec.AchievementID]; ok {
			grouped[rec.AchievementID] = append(grouped[rec.AchievementID], rec.ToAchievementFile())
		}
	}
	for id := range grouped {
		sort.Slice(grouped[id], func(i, j int) bool { return grouped[id][i].ID < grouped[id][j].ID })
	}
	return grouped, nil
}

func (r *memoryFileRepo) Delete(_ context.Context, id, userID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.deleteErr != nil {
		return r.deleteErr
	}
	rec, ok := r.byID[id]
	if !ok {
		return repository.ErrFileNotFound
	}
	if rec.UserID != userID {
		return repository.ErrFileForbidden
	}
	delete(r.byID, id)
	return nil
}

type fileTestEnv struct {
	engine          *gin.Engine
	userRepo        *memoryUserRepo
	achievementRepo *memoryAchievementRepo
	fileRepo        *memoryFileRepo
	storage         *memoryObjectStorage
}

func setupFileTestEnv() *fileTestEnv {
	gin.SetMode(gin.TestMode)
	userRepo := newMemoryUserRepo()
	achievementRepo := newMemoryAchievementRepo()
	fileRepo := newMemoryFileRepo()
	objStorage := newMemoryObjectStorage()
	tm := auth.NewTokenManager("unit-test-jwt-secret", time.Hour)

	engine := router.New(router.Dependencies{
		UserRepo:           userRepo,
		AchievementRepo:    achievementRepo,
		FileRepo:           fileRepo,
		ObjectStorage:      objStorage,
		TokenManager:       tm,
		CORSAllowedOrigins: []string{"http://localhost:5173"},
		DBHealthChecker:    func(_ context.Context) error { return nil },
	})

	return &fileTestEnv{
		engine:          engine,
		userRepo:        userRepo,
		achievementRepo: achievementRepo,
		fileRepo:        fileRepo,
		storage:         objStorage,
	}
}

func createMultipartUploadRequest(t *testing.T, url, token, fieldName, fileName string, content []byte) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if fieldName != "" {
		part, err := writer.CreateFormFile(fieldName, fileName)
		if err != nil {
			t.Fatalf("create form file: %v", err)
		}
		if _, err := part.Write(content); err != nil {
			t.Fatalf("write form file: %v", err)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}

	req := httptest.NewRequest(http.MethodPost, url, &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

func createAchievementForFileTest(t *testing.T, engine *gin.Engine, token string) int64 {
	t.Helper()
	req := httptest.NewRequest(
		http.MethodPost,
		"/api/achievements",
		bytes.NewBufferString(`{"title":"Hackathon Certificate","category":"competition","date":"2026-10-12"}`),
	)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 creating achievement, got %d: %s", rec.Code, rec.Body.String())
	}
	var resp struct {
		Achievement models.Achievement `json:"achievement"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode achievement: %v", err)
	}
	return resp.Achievement.ID
}

func TestFileUploadDownloadListAndDeleteFlow(t *testing.T) {
	env := setupFileTestEnv()
	token, _ := registerAchievementTestUser(t, env.engine, "Murat Tamerlan", "murat@aitu.edu.kz")
	achievementID := createAchievementForFileTest(t, env.engine, token)

	pdfBytes := []byte("%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\n%%EOF\n")
	pngBytes := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00\x90wS\xde")
	jpegBytes := []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00\x01\x01\x00\x00\x01\x00\x01\x00\x00\xff\xd9")
	webpBytes := []byte("RIFF\x18\x00\x00\x00WEBPVP8 \x0c\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00\x00")

	uploadURL := fmt.Sprintf("/api/achievements/%d/files", achievementID)

	// 1. Upload valid PDF, PNG, JPEG, WebP files.
	samples := []struct {
		name     string
		bytes    []byte
		expected string
	}{
		{name: "hackathon_certificate.pdf", bytes: pdfBytes, expected: "application/pdf"},
		{name: "badge.png", bytes: pngBytes, expected: "image/png"},
		{name: "photo.jpg", bytes: jpegBytes, expected: "image/jpeg"},
		{name: "diploma.webp", bytes: webpBytes, expected: "image/webp"},
	}

	var firstFileID int64
	for i, sample := range samples {
		req := createMultipartUploadRequest(t, uploadURL, token, "file", sample.name, sample.bytes)
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)

		if rec.Code != http.StatusCreated {
			t.Fatalf("expected 201 for %s, got %d: %s", sample.name, rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "object_key") {
			t.Fatalf("response must never leak object_key: %s", rec.Body.String())
		}

		var uploadResp struct {
			File models.AchievementFile `json:"file"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &uploadResp); err != nil {
			t.Fatalf("decode upload response: %v", err)
		}
		if uploadResp.File.ContentType != sample.expected ||
			uploadResp.File.FileName != sample.name ||
			uploadResp.File.SizeBytes != int64(len(sample.bytes)) ||
			uploadResp.File.URL != fmt.Sprintf("/api/files/%d", uploadResp.File.ID) {
			t.Fatalf("unexpected file metadata for %s: %+v", sample.name, uploadResp.File)
		}
		if i == 0 {
			firstFileID = uploadResp.File.ID
		}
	}

	// 2. Verify GET /api/achievements/:id includes all 4 attached files.
	getAchReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/achievements/%d", achievementID), nil)
	getAchReq.Header.Set("Authorization", "Bearer "+token)
	getAchRec := httptest.NewRecorder()
	env.engine.ServeHTTP(getAchRec, getAchReq)
	if getAchRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on GET achievement, got %d", getAchRec.Code)
	}
	var achResp struct {
		Achievement models.Achievement `json:"achievement"`
	}
	if err := json.Unmarshal(getAchRec.Body.Bytes(), &achResp); err != nil {
		t.Fatalf("decode achievement response: %v", err)
	}
	if len(achResp.Achievement.Files) != 4 {
		t.Fatalf("expected 4 attached files on achievement, got %d", len(achResp.Achievement.Files))
	}

	// 3. Download inline (default).
	inlineReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/files/%d", firstFileID), nil)
	inlineReq.Header.Set("Authorization", "Bearer "+token)
	inlineRec := httptest.NewRecorder()
	env.engine.ServeHTTP(inlineRec, inlineReq)

	if inlineRec.Code != http.StatusOK {
		t.Fatalf("expected 200 on inline download, got %d: %s", inlineRec.Code, inlineRec.Body.String())
	}
	if inlineRec.Header().Get("Content-Type") != "application/pdf" {
		t.Fatalf("expected Content-Type application/pdf, got %q", inlineRec.Header().Get("Content-Type"))
	}
	if !strings.HasPrefix(inlineRec.Header().Get("Content-Disposition"), `inline; filename="hackathon_certificate.pdf"`) {
		t.Fatalf("unexpected inline Content-Disposition: %q", inlineRec.Header().Get("Content-Disposition"))
	}
	if !bytes.Equal(inlineRec.Body.Bytes(), pdfBytes) {
		t.Fatalf("downloaded bytes do not match uploaded PDF")
	}

	// 4. Download as attachment (?download=true).
	attachReq := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/api/files/%d?download=true", firstFileID), nil)
	attachReq.Header.Set("Authorization", "Bearer "+token)
	attachRec := httptest.NewRecorder()
	env.engine.ServeHTTP(attachRec, attachReq)
	if attachRec.Code != http.StatusOK ||
		!strings.HasPrefix(attachRec.Header().Get("Content-Disposition"), `attachment; filename="hackathon_certificate.pdf"`) {
		t.Fatalf("unexpected attachment download: code=%d disposition=%q", attachRec.Code, attachRec.Header().Get("Content-Disposition"))
	}

	// 5. Delete single file.
	delFileReq := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/files/%d", firstFileID), nil)
	delFileReq.Header.Set("Authorization", "Bearer "+token)
	delFileRec := httptest.NewRecorder()
	env.engine.ServeHTTP(delFileRec, delFileReq)
	if delFileRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting file, got %d: %s", delFileRec.Code, delFileRec.Body.String())
	}
	var delMsg map[string]string
	if err := json.Unmarshal(delFileRec.Body.Bytes(), &delMsg); err != nil || delMsg["message"] != "file deleted" {
		t.Fatalf("expected message='file deleted', got %s", delFileRec.Body.String())
	}
	if env.storage.count() != 3 {
		t.Fatalf("expected 3 objects left in storage after single file delete, got %d", env.storage.count())
	}

	// 6. Deleting parent achievement removes remaining 3 files from MinIO storage.
	delAchReq := httptest.NewRequest(http.MethodDelete, fmt.Sprintf("/api/achievements/%d", achievementID), nil)
	delAchReq.Header.Set("Authorization", "Bearer "+token)
	delAchRec := httptest.NewRecorder()
	env.engine.ServeHTTP(delAchRec, delAchReq)
	if delAchRec.Code != http.StatusOK {
		t.Fatalf("expected 200 deleting achievement, got %d: %s", delAchRec.Code, delAchRec.Body.String())
	}
	if env.storage.count() != 0 {
		t.Fatalf("expected all MinIO objects cleaned up after achievement deletion, got %d", env.storage.count())
	}
}

func TestFileValidationSizeMIMEAndOwnershipErrors(t *testing.T) {
	env := setupFileTestEnv()
	tokenOwner, _ := registerAchievementTestUser(t, env.engine, "Owner Student", "owner@aitu.edu.kz")
	tokenOther, _ := registerAchievementTestUser(t, env.engine, "Other Student", "other@aitu.edu.kz")
	achievementID := createAchievementForFileTest(t, env.engine, tokenOwner)
	uploadURL := fmt.Sprintf("/api/achievements/%d/files", achievementID)

	// Missing file field -> 400.
	missingReq := createMultipartUploadRequest(t, uploadURL, tokenOwner, "", "", nil)
	missingRec := httptest.NewRecorder()
	env.engine.ServeHTTP(missingRec, missingReq)
	if missingRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for missing file field, got %d", missingRec.Code)
	}

	// Invalid achievement ID -> 400.
	badIDReq := createMultipartUploadRequest(t, "/api/achievements/abc/files", tokenOwner, "file", "a.pdf", []byte("%PDF-1.4\n"))
	badIDRec := httptest.NewRecorder()
	env.engine.ServeHTTP(badIDRec, badIDReq)
	if badIDRec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid achievement id, got %d", badIDRec.Code)
	}

	// Unsupported MIME (plain text disguised with .pdf extension) -> 415.
	badMIMEReq := createMultipartUploadRequest(t, uploadURL, tokenOwner, "file", "fake.pdf", []byte("<html>not a pdf</html>"))
	badMIMERec := httptest.NewRecorder()
	env.engine.ServeHTTP(badMIMERec, badMIMEReq)
	if badMIMERec.Code != http.StatusUnsupportedMediaType {
		t.Fatalf("expected 415 Unsupported Media Type, got %d: %s", badMIMERec.Code, badMIMERec.Body.String())
	}
	if !strings.Contains(badMIMERec.Body.String(), "unsupported file type; allowed: PDF, PNG, JPEG, WebP") {
		t.Fatalf("unexpected 415 message: %s", badMIMERec.Body.String())
	}

	// Oversized file (> 10MB) -> 413.
	oversized := make([]byte, models.MaxFileSizeBytes+1)
	copy(oversized, []byte("%PDF-1.4\n"))
	tooLargeReq := createMultipartUploadRequest(t, uploadURL, tokenOwner, "file", "huge.pdf", oversized)
	tooLargeRec := httptest.NewRecorder()
	env.engine.ServeHTTP(tooLargeRec, tooLargeReq)
	if tooLargeRec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 Payload Too Large, got %d: %s", tooLargeRec.Code, tooLargeRec.Body.String())
	}
	if !strings.Contains(tooLargeRec.Body.String(), "file exceeds maximum allowed size of 10MB") {
		t.Fatalf("unexpected 413 message: %s", tooLargeRec.Body.String())
	}

	// Non-owner upload -> 403.
	pdfBytes := []byte("%PDF-1.4\n%%EOF\n")
	forbidUploadReq := createMultipartUploadRequest(t, uploadURL, tokenOther, "file", "cert.pdf", pdfBytes)
	forbidUploadRec := httptest.NewRecorder()
	env.engine.ServeHTTP(forbidUploadRec, forbidUploadReq)
	if forbidUploadRec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-owner upload, got %d", forbidUploadRec.Code)
	}

	// Upload to non-existent achievement -> 404.
	notFoundUploadReq := createMultipartUploadRequest(t, "/api/achievements/9999/files", tokenOwner, "file", "cert.pdf", pdfBytes)
	notFoundUploadRec := httptest.NewRecorder()
	env.engine.ServeHTTP(notFoundUploadRec, notFoundUploadReq)
	if notFoundUploadRec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 for non-existent achievement upload, got %d", notFoundUploadRec.Code)
	}

	// Owner uploads valid file, then non-owner tries GET & DELETE -> 403.
	okUploadReq := createMultipartUploadRequest(t, uploadURL, tokenOwner, "file", "cert.pdf", pdfBytes)
	okUploadRec := httptest.NewRecorder()
	env.engine.ServeHTTP(okUploadRec, okUploadReq)
	if okUploadRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d", okUploadRec.Code)
	}
	var uploaded struct {
		File models.AchievementFile `json:"file"`
	}
	_ = json.Unmarshal(okUploadRec.Body.Bytes(), &uploaded)

	for _, method := range []string{http.MethodGet, http.MethodDelete} {
		req := httptest.NewRequest(method, fmt.Sprintf("/api/files/%d", uploaded.File.ID), nil)
		req.Header.Set("Authorization", "Bearer "+tokenOther)
		rec := httptest.NewRecorder()
		env.engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusForbidden {
			t.Fatalf("expected 403 on %s by non-owner, got %d", method, rec.Code)
		}
	}

	// Missing auth -> 401 on upload, download, delete.
	noAuthReq := createMultipartUploadRequest(t, uploadURL, "", "file", "cert.pdf", pdfBytes)
	noAuthRec := httptest.NewRecorder()
	env.engine.ServeHTTP(noAuthRec, noAuthReq)
	if noAuthRec.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 on unauthenticated upload, got %d", noAuthRec.Code)
	}

	// DB failure after storage upload must roll back object from storage and return 500.
	env.fileRepo.createErr = errors.New("db insert failed")
	beforeCount := env.storage.count()
	dbFailReq := createMultipartUploadRequest(t, uploadURL, tokenOwner, "file", "cert2.pdf", pdfBytes)
	dbFailRec := httptest.NewRecorder()
	env.engine.ServeHTTP(dbFailRec, dbFailReq)
	if dbFailRec.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500 on db insert failure, got %d", dbFailRec.Code)
	}
	if env.storage.count() != beforeCount {
		t.Fatalf("expected orphaned storage object to be rolled back on db failure")
	}
}
