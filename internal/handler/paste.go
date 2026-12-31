package handler

import (
	"encoding/json/v2"
	"errors"
	"log"
	"net/http"
	"strconv"
	"time"

	"pasteit/internal/store"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

type PasteHandler struct {
	redis store.CacheStore
	store store.PasteStore
}

func NewPasteHandler(r store.CacheStore, s store.PasteStore) *PasteHandler {
	return &PasteHandler{redis : r, store: s}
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

	if paste.MaxViews == 0 {
		jsonBytes, err := json.Marshal(paste)

		if err != nil {
			log.Fatal(err)
		}

		// add paste to cache with a ttl of 10 minutes
		if err := h.redis.Cache(c.Request.Context(), "paste:" + paste.Id, string(jsonBytes), time.Second * time.Duration(paste.TTL)); err != nil {
			log.Fatal(err)
		}
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "Paste added",
		"paste":   paste,
	})
}

func (h *PasteHandler) GetPasteHandler(c *gin.Context) {
	id := c.Param("id")

	// check in cache
	val, err := h.redis.Fetch(c.Request.Context(), "paste:" + id)

	var cachedPaste store.PasteResponse;

	err = json.Unmarshal([]byte(val), &cachedPaste)

	if err == nil {
		c.JSON(http.StatusOK, gin.H{"paste": cachedPaste})
		return;
	}

	paste, err := h.store.Get(c.Request.Context(), id)
	if err != nil {
		c.Error(err)
		return
	}

	if paste.MaxViews == 0 {
		jsonBytes, err := json.Marshal(paste)

		if err != nil {
			log.Fatal(err)
		}

		// add paste to cache with a ttl of 10 minutes
		if err := h.redis.Cache(c.Request.Context(), "paste:" + id, string(jsonBytes), time.Second * time.Duration(paste.TTL)); err != nil {
			log.Fatal(err)
		}
	}

	c.JSON(http.StatusOK, gin.H{"paste": paste})
}

func (h *PasteHandler) UnlockPasteHandler(c *gin.Context) {
	id := c.Param("id")

	// rate limiting
	key := "rl:unlock:" + c.ClientIP() + ":" + id

	val, err := h.redis.Fetch(c.Request.Context(), key)

	if err == nil {
		if count, err := strconv.Atoi(val); err == nil {
			if count >= 5 {
				c.JSON(http.StatusTooManyRequests, nil)
				return;
			} else {
				err = h.redis.Incr(c.Request.Context(), key)

				if err != nil {
					log.Printf("Couldn't increase key's count for rate-limiting (redis): %v", err)
				}
			}
		}
	} else {
		err = h.redis.Cache(c.Request.Context(), key, "1", time.Minute);

		if err != nil {
			log.Printf("Couldn't set key-val for rate-limiting (redis): %v", err)
		}
	}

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

	err = h.redis.Invalidate(c.Request.Context(), "paste:" + id)

	if err != nil {
		log.Printf("%v", err)
	}

	c.Status(http.StatusNoContent)
}