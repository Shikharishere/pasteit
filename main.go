package main

import (
	"context"
	"log"
	"net/http"
	"os/signal"
	"pasteit/internal/handler"
	"pasteit/internal/store"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	pasteStore := store.New()
	pasteHandler := handler.NewPasteHandler(pasteStore)

	go pasteStore.StartCleanup(ctx, 1 * time.Minute)

	router := gin.Default()
	router.GET("/ping", handler.PingHandler)
	router.POST("/pastes", pasteHandler.AddPasteHandler)
	router.GET("/pastes/:id", pasteHandler.GetPasteHandler)	
	router.DELETE("/pastes/:id", pasteHandler.DeletePasteHandler)

	srv := &http.Server{
		Addr: ":8080",
		Handler: router,
	}

	go func() {
		if err := srv.ListenAndServe(); err != nil {
			log.Fatalf("server error: %v", err)
		}
	}()

	<-ctx.Done()

	log.Println("shutting down...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("forceful shutdown: %v", err)
	}
	log.Println("Server exited cleanly")
}