package main

import (
	"task/internal/delivery/handler"
	"task/internal/delivery/middleware"
	"task/internal/usecase"
	"github.com/gin-gonic/gin"
)

func main() {

	r := gin.Default()

	authUsecase := usecase.NewAuthUsecase()
	authHandler := handler.NewAuthHandler(authUsecase)

	r.POST("/login", authHandler.Login)

	protected := r.Group("/")
	protected.Use(middleware.JWTMiddleware())

	protected.GET("/dashboard", authHandler.Dashboard)

	r.Run(":8080")
}