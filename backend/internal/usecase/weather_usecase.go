package usecase

import (
	"weather-app/internal/domain"
)

type WeatherUseCase struct {
	weatherService domain.WeatherService
}

func NewWeatherUseCase(weatherService domain.WeatherService) *WeatherUseCase {
	return &WeatherUseCase{
		weatherService: weatherService,
	}
}

func (uc *WeatherUseCase) GetWeather(location string) (*domain.Weather, error) {
	return uc.weatherService.GetWeather(location)
}
