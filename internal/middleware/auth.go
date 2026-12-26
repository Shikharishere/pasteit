package middleware

import (
	"pasteit/internal/auth"
	"pasteit/internal/store"
	"strings"

	"github.com/gin-gonic/gin"
)

func RequireAuth(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		tokenStr, ok := strings.CutPrefix(header, "Bearer ")

		if !ok || tokenStr == "" {
			c.Error(store.InvalidToken)
			c.Abort()
			return
		}

		userId, err := auth.ValidateAccessToken(tokenStr, secret)
		if err != nil {
			c.Error(store.InvalidToken)
			c.Abort()
			return
		}

		c.Set("userId", userId)
		c.Next()
	}
}