package controller

import (
	"net/http"
	"weather-app/internal/usecase"

	"github.com/gin-gonic/gin"
)

type WeatherHandler struct {
	weatherUseCase *usecase.WeatherUseCase
}

func NewWeatherHandler(weatherUseCase *usecase.WeatherUseCase) *WeatherHandler {
	return &WeatherHandler{
		weatherUseCase: weatherUseCase,
	}
}
func (h *WeatherHandler) GetWeather(c *gin.Context) {
	location := c.Query("location")
	if location == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "location query parameter is required"})
		return
	}
	weather, err := h.weatherUseCase.GetWeather(location)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, weather)
}
