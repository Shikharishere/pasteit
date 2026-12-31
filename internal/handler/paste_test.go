package handler_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"pasteit/internal/handler"
	"pasteit/internal/middleware"
	"pasteit/internal/store"

	"github.com/gin-gonic/gin"
)

// fakeStore implements store.PasteStore for fast, isolated unit tests
type fakeStore struct {
	getFunc    func(ctx context.Context, id string) (store.PasteResponse, error)
	unlockFunc func(ctx context.Context, id, password string) (store.PasteResponse, error)
	addFunc    func(ctx context.Context, req store.PasteRequest) (store.PasteResponse, error)
	deleteFunc func(ctx context.Context, id string) (bool, error)
}

func (f *fakeStore) Add(ctx context.Context, req store.PasteRequest) (store.PasteResponse, error) {
	return f.addFunc(ctx, req)
}
func (f *fakeStore) Get(ctx context.Context, id string) (store.PasteResponse, error) {
	return f.getFunc(ctx, id)
}
func (f *fakeStore) Unlock(ctx context.Context, id, password string) (store.PasteResponse, error) {
	return f.unlockFunc(ctx, id, password)
}
func (f *fakeStore) Delete(ctx context.Context, id string) (bool, error) {
	return f.deleteFunc(ctx, id)
}

type fakeCache struct {
	fetchFunc      func(ctx context.Context, key string) (string, error)
	cacheFunc      func(ctx context.Context, key, value string, ttl time.Duration) error
	invalidateFunc func(ctx context.Context, key string) error
	incrFunc       func(ctx context.Context, key string) error
}

func (f *fakeCache) Fetch(ctx context.Context, id string) (string, error) {
	if f.fetchFunc != nil {
		return f.fetchFunc(ctx, id)
	}
	return "", errors.New("cache miss")
}

func (f *fakeCache) Cache(ctx context.Context, id, value string, ttl time.Duration) error {
	if f.cacheFunc != nil {
		return f.cacheFunc(ctx, id, value, ttl)
	}
	return nil
}

func (f *fakeCache) Invalidate(ctx context.Context, id string) error {
	if f.invalidateFunc != nil {
		return f.invalidateFunc(ctx, id)
	}
	return nil
}

func (f *fakeCache) Incr(ctx context.Context, key string) error {
	if f.incrFunc != nil {
		return f.incrFunc(ctx, key)
	}
	return nil
}

func setupTestRouter(s store.PasteStore, c store.CacheStore) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.Use(middleware.ErrorHandler())

	h := handler.NewPasteHandler(c, s)
	router.POST("/pastes", h.AddPasteHandler)
	router.GET("/pastes/:id", h.GetPasteHandler)
	router.POST("/pastes/:id/unlock", h.UnlockPasteHandler)
	router.DELETE("/pastes/:id", h.DeletePasteHandler)

	return router
}

func TestGetPasteHandler(t *testing.T) {
	tests := []struct {
		name           string
		cacheVal       string
		cacheErr       error
		storeResp      store.PasteResponse
		storeErr       error
		expectedStatus int
		expectStoreHit bool
	}{
		{
			name:           "returns 200 from cache without hitting store",
			cacheVal:       `{"id":"123","content":"from redis"}`,
			cacheErr:       nil,
			expectedStatus: http.StatusOK,
			expectStoreHit: false,
		},
		{
			name:           "falls back to store on cache miss",
			cacheErr:       errors.New("cache miss"),
			storeResp:      store.PasteResponse{Id: "123", Content: "from mongo"},
			expectedStatus: http.StatusOK,
			expectStoreHit: true,
		},
		{
			name:           "returns 404 when paste not found",
			cacheErr:       errors.New("cache miss"),
			storeErr:       store.PasteNotFound,
			expectedStatus: http.StatusNotFound,
			expectStoreHit: true,
		},
		{
			name:           "returns 410 when paste is expired",
			cacheErr:       errors.New("cache miss"),
			storeErr:       store.PasteExpired,
			expectedStatus: http.StatusGone,
			expectStoreHit: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			storeCalled := false

			cacheMock := &fakeCache{
				fetchFunc: func(ctx context.Context, key string) (string, error) {
					return tc.cacheVal, tc.cacheErr
				},
			}
			storeMock := &fakeStore{
				getFunc: func(ctx context.Context, id string) (store.PasteResponse, error) {
					storeCalled = true
					return tc.storeResp, tc.storeErr
				},
			}

			router := setupTestRouter(storeMock, cacheMock)

			req := httptest.NewRequest(http.MethodGet, "/pastes/123", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			if w.Code != tc.expectedStatus {
				t.Fatalf("got status %d, want %d (body: %s)", w.Code, tc.expectedStatus, w.Body.String())
			}
			if storeCalled != tc.expectStoreHit {
				t.Errorf("storeCalled = %v, want %v", storeCalled, tc.expectStoreHit)
			}
		})
	}
}

func TestUnlockPasteHandler(t *testing.T) {
	tests := []struct {
		name           string
		cacheVal       string
		cacheErr       error
		body           string
		storeResp      store.PasteResponse
		storeErr       error
		expectedStatus int
		expectStoreHit bool
	}{
		{
			name:           "returns 400 when no password is sent with body",
			body:           `{}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "returns 401 for wrong password",
			body:           `{"password": "wrong"}`,
			storeErr:       store.Unauthorized,
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name:           "returns 200 for correct password",
			storeResp:      store.PasteResponse{Id: "123", Content: "Hello", TTL: 10, ExpiresAt: time.Now(), MaxViews: 10, RemainingViews: 5, Secured: true},
			body:           `{"password": "correcto"}`,
			storeErr:       nil,
			expectedStatus: 200,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cacheMock := &fakeCache{
				fetchFunc: func(ctx context.Context, key string) (string, error) {
					return tc.cacheVal, tc.cacheErr
				},
			}
			storeMock := &fakeStore{
				unlockFunc: func(ctx context.Context, id, password string) (store.PasteResponse, error) {
					return tc.storeResp, tc.storeErr
				},
			}

			router := setupTestRouter(storeMock, cacheMock)

			request := httptest.NewRequest(http.MethodPost, "/pastes/123/unlock", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, request)

			if w.Code != tc.expectedStatus {
				t.Errorf("got status %d, want %d (body: %s)", w.Code, tc.expectedStatus, w.Body.String())
			}
		})
	}
}

func TestAddPasteHandler(t *testing.T) {
	tests := []struct {
		name           string
		storeResp      store.PasteResponse
		body           string
		expectedStatus int
		storeErr       error
	}{
		{
			name:           "returns 201 for valid paste",
			body:           `{"content":"hello world","ttl":60}`,
			storeResp:      store.PasteResponse{Id: "123", Content: "hello world", TTL: 60},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "returns 201 for valid paste with password and maxViews",
			body:           `{"content":"secret","ttl":300,"maxViews":3,"password":"pass"}`,
			storeResp:      store.PasteResponse{Id: "124", Content: "secret", TTL: 300, MaxViews: 3, Secured: true},
			expectedStatus: http.StatusCreated,
		},
		{
			name:           "returns 400 when body is empty",
			body:           `{}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "returns 400 when content is missing",
			body:           `{"ttl":60}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "returns 400 when ttl is invalid",
			body:           `{"content":"hello","ttl":0}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "returns 400 for malformed JSON",
			body:           `{"content":"hello"`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "returns 500 on unexpected store error",
			body:           `{"content":"hello","ttl":60}`,
			storeErr:       errors.New("db failure"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mock := &fakeStore{
				addFunc: func(ctx context.Context, req store.PasteRequest) (store.PasteResponse, error) {
					return tc.storeResp, tc.storeErr
				},
			}
			router := setupTestRouter(mock, &fakeCache{})

			request := httptest.NewRequest(http.MethodPost, "/pastes", strings.NewReader(tc.body))
			request.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, request)

			if w.Code != tc.expectedStatus {
				t.Errorf("got status %d, want %d (body: %s)", w.Code, tc.expectedStatus, w.Body.String())
			}
		})

	}
}

func TestDeletePasteHandler(t *testing.T) {
	tests := []struct {
		name           string
		deleted        bool
		expectedStatus int
		storeErr       error
	}{
		{
			name:           "returns 204 when paste is deleted",
			deleted:        true,
			expectedStatus: http.StatusNoContent,
		},
		{
			name:           "returns 404 when paste does not exist",
			deleted:        false,
			storeErr:       store.PasteNotFound, // set to nil if your handler checks !deleted instead
			expectedStatus: http.StatusNotFound,
		},
		{
			name:           "returns 500 on unexpected store error",
			deleted:        false,
			storeErr:       errors.New("db failure"),
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mock := &fakeStore{
				deleteFunc: func(ctx context.Context, id string) (bool, error) {
					return tc.deleted, tc.storeErr
				},
			}
			router := setupTestRouter(mock, &fakeCache{})

			request := httptest.NewRequest(http.MethodDelete, "/pastes/123", nil)
			request.Header.Set("Content-Type", "application/json")

			w := httptest.NewRecorder()
			router.ServeHTTP(w, request)

			if w.Code != tc.expectedStatus {
				t.Errorf("got status %d, want %d (body: %s)", w.Code, tc.expectedStatus, w.Body.String())
			}
		})

	}
}
