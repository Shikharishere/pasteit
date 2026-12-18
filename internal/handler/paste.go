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

func AddPasteHandler(c *gin.Context) {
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
	}

	pRequest := store.Add(pasteRequest)

	c.JSON(http.StatusCreated, gin.H{
		"message": "Paste added",
		"paste": pRequest,
	})
}

func GetPasteHandler(c *gin.Context) {
	id, hasId := c.Params.Get("id")

	if(hasId) {
		paste, err := store.Get(id)

		if err != nil {
			c.JSON(404, gin.H{
				"error": "paste not found",
			})
			return
		}

		c.JSON(200, gin.H{
			"paste": &paste,
		})
	} else {
		c.JSON(404, gin.H{
			"error": "No id passed",
		})
	}
}

func DeletePasteHandler(c *gin.Context) {
	c.JSON(200, gin.H{})
}