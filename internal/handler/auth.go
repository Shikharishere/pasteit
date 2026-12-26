package handler

import (
	"encoding/json/v2"
	"log"
	"net/http"
	"pasteit/internal/auth"
	"pasteit/internal/store"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/bson"
	"golang.org/x/crypto/bcrypt"
)

const refreshCookieName = "refresh_token"

type AuthHandler struct {
	redis *store.RedisStore
	store *store.AuthStore
	secret string
}

func NewAuthHandler(r *store.RedisStore, s *store.AuthStore, secret string) *AuthHandler {
	return &AuthHandler{
		redis: r,
		store: s,
		secret: secret,
	}
}

type authRequest struct {
	Email string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=8"`
}

func (h *AuthHandler) Register(c *gin.Context) {
	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(store.InvalidPayload)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		c.Error(err)
		return
	}

	user, err := h.store.CreateUser(c.Request.Context(), strings.ToLower(req.Email), string(hash))
	if err != nil {
		c.Error(err)
		return
	}

	accessToken, err := h.issueTokens(c, user.ID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusCreated, gin.H{"accessToken": accessToken, "user": user})
}

func (h *AuthHandler) Login(c *gin.Context) {
	// rate limiting
	key := "rl:login:" + c.ClientIP()

	val, err := h.redis.Fetch(c.Request.Context(), key)

	if err == nil {
		if count, err := strconv.Atoi(val); err == nil {
			if count >= 5 {
				c.JSON(http.StatusTooManyRequests, nil)
				return;
			} else {
				h.redis.Client.Incr(c.Request.Context(), key)
			}
		}
	} else {
		err = h.redis.Client.Set(c.Request.Context(), key, 1, time.Minute).Err();

		if err != nil {
			log.Printf("Couldn't set key-val for rate-limiting (redis): %v", err)
		}
	}

	var req authRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(store.InvalidPayload)
		return
	}

	user, err := h.store.FindUserByEmail(c.Request.Context(), strings.ToLower(req.Email))
	if err != nil {
		c.Error(err)
		return
	}

	// Reject password login if user only signed up via Google
	if user.PasswordHash == "" || bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)) != nil {
		c.Error(store.InvalidCredentials)
		return
	}

	accessToken, err := h.issueTokens(c, user.ID)
	if err != nil {
		c.Error(err)
		return
	}


	c.JSON(http.StatusOK, gin.H{"accessToken": accessToken, "user": user})
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	rawToken, err := c.Cookie(refreshCookieName)
	if err != nil || rawToken == "" {
		c.Error(store.InvalidToken)
		return
	}

	// Atomically delete old token and get userID
	userID, err := h.store.ConsumeRefreshToken(c.Request.Context(), auth.HashToken(rawToken))
	if err != nil {
		c.Error(err)
		return
	}

	// Issue fresh Access JWT + rotated Refresh cookie
	accessToken, err := h.issueTokens(c, userID)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, gin.H{"accessToken": accessToken})
}

func (h *AuthHandler) Logout(c *gin.Context) {
	if rawToken, err := c.Cookie(refreshCookieName); err == nil && rawToken != "" {
		_ = h.store.DeleteRefreshToken(c.Request.Context(), auth.HashToken(rawToken))
	}
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, "", -1, "/auth", "", false, true)
	c.Status(http.StatusNoContent)
}

func (h *AuthHandler) Me(c *gin.Context) {
	userID := c.GetString("userId")

	// check in cache
	val, err := h.redis.Fetch(c.Request.Context(), "user:" + userID)

	var cachedUser store.User;

	err = json.Unmarshal([]byte(val), &cachedUser)

	if err == nil {
		c.JSON(http.StatusOK, gin.H{"user": cachedUser})
		return;
	}

	user, err := h.store.FindUserByID(c.Request.Context(), userID)
	if err != nil {
		c.Error(err)
		return
	}

	jsonBytes, err := json.Marshal(user)

	if err != nil {
		log.Fatal(err)
	}

	// add to cache with a ttl of 10 minutes
	if err := h.redis.Cache(c.Request.Context(), "user:" + userID, string(jsonBytes), 10*time.Minute); err != nil {
		log.Fatal(err)
	}
	
	c.JSON(http.StatusOK, gin.H{"user": user})
}

// issueTokens creates an Access JWT and sets an HttpOnly Refresh cookie.
func (h *AuthHandler) issueTokens(c *gin.Context, userID bson.ObjectID) (string, error) {
	accessToken, err := auth.GenerateAccessToken(userID.Hex(), h.secret)
	if err != nil {
		return "", err
	}

	rawRefresh, hashRefresh, err := auth.GenerateRefreshToken()
	if err != nil {
		return "", err
	}

	expiresAt := time.Now().Add(auth.RefreshTokenTTL)
	if err := h.store.SaveRefreshToken(c.Request.Context(), userID, hashRefresh, expiresAt); err != nil {
		return "", err
	}

	// REMEMBER!!!!!!!! TO Set secure=true in production (HTTPS)
	c.SetSameSite(http.SameSiteLaxMode)
	c.SetCookie(refreshCookieName, rawRefresh, int(auth.RefreshTokenTTL.Seconds()), "/auth", "", false, true)
	return accessToken, nil
}