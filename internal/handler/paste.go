package handler

import (
	"errors"
	"net/http"
	"pasteit/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

func PingHandler(c *gin.Context) {
	c.JSON(200, gin.H{
		"message": "pong",
	})
}
 
type PasteHandler struct {
	store *store.Store
}

func NewPasteHandler(s *store.Store) *PasteHandler {
	return &PasteHandler{store: s}
}

func (h *PasteHandler) AddPasteHandler(c *gin.Context) {
	var pasteRequest store.PasteRequest;

	if err := c.ShouldBindJSON(&pasteRequest); err != nil {
		var ve validator.ValidationErrors
		if(errors.As(err, &ve)) {
			out := make([]string, len(ve))
			for i, fe := range ve {
				out[i] = fe.Error()
			}

			c.JSON(http.StatusBadRequest, gin.H{
				"errors": out,
			})
			return
		}

		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid reqeust payload",
		})
		return;
	}

	paste := h.store.Add(pasteRequest)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Paste added",
		"paste": paste,
	})
}

func (h *PasteHandler) GetPasteHandler(c *gin.Context) {
	id, hasId := c.Params.Get("id")

	if(hasId) {
		paste, err := h.store.Get(id)

		if err != nil {
			c.JSON(404, gin.H{
				"error": "Paste not found",
			})
			return
		}

		c.JSON(200, gin.H{
			"paste": &paste,
		})
	} else {
		c.JSON(400, gin.H{
			"error": "Invalid request payload",
		})
	}
}

func (h *PasteHandler) DeletePasteHandler(c *gin.Context) {

	id, hasId := c.Params.Get("id")

	if hasId {
		deleted, err := h.store.Delete(id)

		if deleted {
			c.JSON(200, gin.H{
				"message": "Paste deleted",
			})
		} else {
			c.JSON(404, gin.H{
				"message": err.Error(),
			})
		}
	} else {
		c.JSON(400, gin.H{
			"error": "Invalid request payload",
		})
	}
}