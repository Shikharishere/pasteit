// package handler_test

// import (
// 	"context"
// 	"net/http"
// 	"net/http/httptest"
// 	"strings"
// 	"testing"
// 	"time"

// 	"pasteit/internal/handler"
// 	"pasteit/internal/middleware"
// 	"pasteit/internal/store"

// 	"github.com/gin-gonic/gin"
// )

// // fakeStore implements store.PasteStore for fast, isolated unit tests
// type fakeStore struct {
// 	getFunc    func(ctx context.Context, id string) (store.PasteResponse, error)
// 	unlockFunc func(ctx context.Context, id, password string) (store.PasteResponse, error)
// }

// func (f *fakeStore) Add(ctx context.Context, req store.PasteRequest) (store.PasteResponse, error) {
// 	return store.PasteResponse{}, nil
// }
// func (f *fakeStore) Get(ctx context.Context, id string) (store.PasteResponse, error) {
// 	return f.getFunc(ctx, id)
// }
// func (f *fakeStore) Unlock(ctx context.Context, id, password string) (store.PasteResponse, error) {
// 	return f.unlockFunc(ctx, id, password)
// }
// func (f *fakeStore) Delete(ctx context.Context, id string) (bool, error) {
// 	return true, nil
// }

// func setupTestRouter(s store.PasteStore) *gin.Engine {
// 	gin.SetMode(gin.TestMode)
// 	router := gin.New()
// 	router.Use(middleware.ErrorHandler())

// 	handler := handler.NewPasteHandler(s)
// 	router.GET("/pastes/:id", handler.GetPasteHandler)
// 	router.POST("/pastes/:id/unlock", handler.UnlockPasteHandler)

// 	return router;
// }

// func TestGetPasteHandler(t *testing.T) {
// 	tests := []struct {
// 		name           string
// 		mockResp       store.PasteResponse
// 		mockErr        error
// 		expectedStatus int
// 	}{
// 		{
// 			name:           "returns 200 when paste exists",
// 			mockResp:       store.PasteResponse{Id: "123", Content: "hello"},
// 			mockErr:        nil,
// 			expectedStatus: http.StatusOK,
// 		},
// 		{
// 			name:           "returns 404 when paste not found",
// 			mockErr:        store.PasteNotFound,
// 			expectedStatus: http.StatusNotFound,
// 		},
// 		{
// 			name:           "returns 410 when paste is expired",
// 			mockErr:        store.PasteExpired,
// 			expectedStatus: http.StatusGone,
// 		},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			mock := &fakeStore{
// 				getFunc: func(ctx context.Context, id string) (store.PasteResponse, error) {
// 					return tc.mockResp, tc.mockErr
// 				},
// 			}
// 			router := setupTestRouter(mock)

// 			request := httptest.NewRequest(http.MethodGet, "/pastes/123", nil)
// 			w := httptest.NewRecorder()
// 			router.ServeHTTP(w, request)

// 			if w.Code != tc.expectedStatus {
// 				t.Errorf("got status %d, want %d (body: %s)", w.Code, tc.expectedStatus, w.Body.String())
// 			}
// 		})
// 	}
// }

// func TestUnlockPasteHandler(t *testing.T) {
// 	tests := []struct {
// 		name string
// 		mockResp store.PasteResponse
// 		body string
// 		mockErr error
// 		expectedStatus int
// 	} {
// 		{
// 			name: "returns 400 when no password is sent with body",
// 			body: `{}`,
// 			expectedStatus: http.StatusBadRequest,
// 		},
// 		{
// 			name: "returns 401 for wrong password",
// 			body: `{"password": "wrong"}`,
// 			mockErr: store.Unauthorized,
// 			expectedStatus: http.StatusUnauthorized,
// 		},
// 		{
// 			name: "returns 200 for correct password",
// 			mockResp: store.PasteResponse{Id: "123", Content: "Hello", TTL: 10, ExpiresAt: time.Now(), MaxViews: 10, RemainingViews: 5, Secured: true},
// 			body: `{"password": "correcto"}`,
// 			mockErr: nil,
// 			expectedStatus: 200,
// 		},
// 	}

// 	for _, tc := range tests {
// 		t.Run(tc.name, func(t *testing.T) {
// 			mock := &fakeStore{
// 				unlockFunc: func(ctx context.Context, id, password string) (store.PasteResponse, error) {
// 					return tc.mockResp, tc.mockErr
// 				},
// 			}

// 			router := setupTestRouter(mock)

// 			request := httptest.NewRequest(http.MethodPost, "/pastes/123/unlock", strings.NewReader(tc.body)) 
// 			request.Header.Set("Content-Type", "application/json");

// 			w := httptest.NewRecorder()
// 			router.ServeHTTP(w, request)

// 			if w.Code != tc.expectedStatus {
// 				t.Errorf("got status %d, want %d (body: %s)", w.Code, tc.expectedStatus, w.Body.String())
// 			}
// 		})
// 	}
// }

package handler