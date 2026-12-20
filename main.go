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

	"github.com/gin-gonic/gin"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	mongoURI := os.Getenv("MONGO_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	initCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()

	pasteStore, mongoClient, err := store.NewMongoStore(initCtx, mongoURI, "pasteit")
	if err != nil {
		log.Fatalf("failed to connect to MongoDB: %v", err)
	}
	defer func() {
		disconnectCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if err := mongoClient.Disconnect(disconnectCtx); err != nil {
			log.Printf("mongo disconnect error: %v", err)
		}
	}()

	pasteHandler := handler.NewPasteHandler(pasteStore)

	router := gin.Default()
	router.Use(middleware.ErrorHandler())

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