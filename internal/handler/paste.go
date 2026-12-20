package handler

import (
	"errors"
	"net/http"

	"pasteit/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type PasteHandler struct {
	store store.PasteStore
}

func NewPasteHandler(s store.PasteStore) *PasteHandler {
	return &PasteHandler{store: s}
}

func PingHandler(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "pong"})
}

func (h *PasteHandler) AddPasteHandler(c *gin.Context) {
	var req store.PasteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		var ve validator.ValidationErrors
		if errors.As(err, &ve) {
			out := make([]string, len(ve))
			for i, fe := range ve {
				out[i] = fe.Error()
			}
			c.JSON(http.StatusBadRequest, gin.H{"errors": out})
			return
		}
		c.Error(store.InvalidPayload)
		return
	}

	paste, err := h.store.Add(c.Request.Context(), req)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Paste added",
		"paste":   paste,
	})
}

func (h *PasteHandler) GetPasteHandler(c *gin.Context) {
	id := c.Param("id")

	paste, err := h.store.Get(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"paste": paste})
}

func (h *PasteHandler) UnlockPasteHandler(c *gin.Context) {
	id := c.Param("id")

	var body struct {
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.Error(store.InvalidPayload)
		return
	}

	paste, err := h.store.Unlock(c.Request.Context(), id, body.Password)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"paste": paste})
}

func (h *PasteHandler) DeletePasteHandler(c *gin.Context) {
	id := c.Param("id")

	_, err := h.store.Delete(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	c.Status(http.StatusNoContent)
}