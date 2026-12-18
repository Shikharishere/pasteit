package main;

import (
	"github.com/gin-gonic/gin"
	"pasteit/internal/handler"
)

func main() {
	router := gin.Default()

	router.GET("/ping", handler.PingHandler)
	router.POST("/pastes", handler.AddPasteHandler)
	router.GET("/pastes/:id", handler.GetPasteHandler)	
	router.DELETE("/pastes/:id", handler.DeletePasteHandler)

	router.Run()
}