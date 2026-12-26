package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"pasteit/internal/handler"
	"pasteit/internal/middleware"
	"pasteit/internal/store"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	redisURI := os.Getenv("REDIS_URI")
	if redisURI == "" {
		redisURI = "redis://localhost:6379"
	}

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		log.Fatal("failed to fetch JWT_SECRET")
	}

	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	redisStore, err := store.ConnectRedis(initCtx, redisURI);

	if err != nil {
		log.Fatalf("failed to connect to Redis: %v", err)
	}

	log.Println("Connected to redis: " + redisStore.Client.Options().ClientName);

	pasteStore, mongoClient, err := store.NewMongoStore(initCtx, mongoURI, "pasteit")
	if err != nil {
		log.Fatalf("failed to connect to MongoDB: %v", err)
	}

	authStore, err := store.NewAuthStore(initCtx, mongoClient, "pasteit");

	if err != nil {
		log.Fatalf("failed to initialize auth store: %v", err)
	}

	authHandler := handler.NewAuthHandler(redisStore, authStore, secret)

	defer func() {
		disconnectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongoClient.Disconnect(disconnectCtx); err != nil {
			log.Printf("mongo disconnect error: %v", err)
		}
	}()

	pasteHandler := handler.NewPasteHandler(redisStore, pasteStore)

	router := gin.Default()
	router.SetTrustedProxies(nil)
	router.Use(middleware.ErrorHandler())
	router.Use(cors.New(cors.Config{
		AllowOrigins: []string{"http://localhost:5173"},
		AllowMethods: []string{"GET", "POST", "DELETE", "OPTIONS"},
		AllowHeaders: []string{"Origin", "Content-Type", "Authorization"},
		AllowCredentials: true,
	}))

	authGroup := router.Group("/auth")
	{
		authGroup.POST("/register", authHandler.Register)
		authGroup.POST("/login", authHandler.Login)
		authGroup.POST("/refresh", authHandler.Refresh)
		authGroup.POST("/logout", authHandler.Logout)
		authGroup.GET("/me", middleware.RequireAuth(secret), authHandler.Me)
	}

	router.GET("/ping", handler.PingHandler)
	router.POST("/pastes", pasteHandler.AddPasteHandler)
	router.GET("/pastes/:id", pasteHandler.GetPasteHandler)
	router.POST("/pastes/:id/unlock", pasteHandler.UnlockPasteHandler)
	router.DELETE("/pastes/:id", pasteHandler.DeletePasteHandler)

	srv := &http.Server{
		Addr:    ":8080",
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutting down...")

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("forced shutdown: %v", err)
	}
	log.Println("Server exited cleanly")
}