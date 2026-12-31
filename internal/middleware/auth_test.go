package middleware_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"pasteit/internal/auth"
	"pasteit/internal/middleware"

	"github.com/gin-gonic/gin"
)

func TestRequireAuth(t *testing.T) {
	const secret = "test-secret"
	const expectedUserID = "user-123"

	validToken, err := auth.GenerateAccessToken(expectedUserID, secret)
	if err != nil {
		t.Fatalf("failed to generate token: %v", err)
	}

	tests := []struct {
		name           string
		authHeader     string
		expectedStatus int
		expectNext     bool
	}{
		{
			name:           "returns 401 when Authorization header is missing",
			authHeader:     "",
			expectedStatus: http.StatusUnauthorized,
			expectNext:     false,
		},
		{
			name:           "returns 401 when Bearer prefix is missing",
			authHeader:     validToken,
			expectedStatus: http.StatusUnauthorized,
			expectNext:     false,
		},
		{
			name:           "returns 401 for invalid token",
			authHeader:     "Bearer not-a-real-jwt",
			expectedStatus: http.StatusUnauthorized,
			expectNext:     false,
		},
		{
			name:           "returns 200 and sets userID for valid token",
			authHeader:     "Bearer " + validToken,
			expectedStatus: http.StatusOK,
			expectNext:     true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			r := gin.New()
			r.Use(middleware.ErrorHandler())

			handlerCalled := false
			var capturedUserID string
			r.GET("/protected", middleware.RequireAuth(secret), func(c *gin.Context) {
				handlerCalled = true
				capturedUserID = c.GetString("userId")
				c.Status(http.StatusOK)
			})

			req := httptest.NewRequest(http.MethodGet, "/protected", nil)
			if tc.authHeader != "" {
				req.Header.Set("Authorization", tc.authHeader)
			}
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)

			if w.Code != tc.expectedStatus {
				t.Fatalf("got status %d, want %d (body: %s)", w.Code, tc.expectedStatus, w.Body.String())
			}
			if handlerCalled != tc.expectNext {
				t.Errorf("handlerCalled = %v, want %v", handlerCalled, tc.expectNext)
			}
			if tc.expectNext && capturedUserID != expectedUserID {
				t.Errorf("got userID %q, want %q", capturedUserID, expectedUserID)
			}
		})
	}
}