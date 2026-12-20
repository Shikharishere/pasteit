package middleware

import (
	"errors"
	"net/http"
	"pasteit/internal/store"

	"github.com/gin-gonic/gin"
)

func ErrorHandler() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next();

		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}

		err := c.Errors.Last().Err

		switch {
		case errors.Is(err, store.PasteNotFound):
			c.JSON(http.StatusNotFound, gin.H{
				"error": store.PasteNotFound.Error(),
			})
		case errors.Is(err, store.PasteExpired):
			c.JSON(http.StatusGone, gin.H{
				"error": store.PasteExpired.Error(),
			})
		case errors.Is(err, store.InvalidPayload):
			c.JSON(http.StatusBadRequest, gin.H{
				"error": store.InvalidPayload.Error(),
			})
		case errors.Is(err, store.Unauthorized):
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": store.Unauthorized.Error(),
			})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": "Internal server error",
			})
		}
	}
}