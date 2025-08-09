package main

import (
	"log"
	"weather-app/internal/interface/controller"
	"weather-app/internal/interface/gateway"
	"weather-app/internal/usecase"

	"github.com/gin-contrib/cors"

	"github.com/gin-gonic/gin"
)

func main() {
	repo := gateway.NewWeatherAPI()
	uc := usecase.NewWeatherUseCase(repo)
	handler := controller.NewWeatherHandler(uc)

	r := gin.Default()

	// CORS for frontend access
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:3000"},
		AllowMethods:     []string{"GET"},
		AllowHeaders:     []string{"Origin", "Content-Type"},
		AllowCredentials: true,
	}))

	r.GET("/weather", handler.GetWeather)

	log.Println("🌦️ Starting Gin server on :8080")
	r.Run(":8000")
}
