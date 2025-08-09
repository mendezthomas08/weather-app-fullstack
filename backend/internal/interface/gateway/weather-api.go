package gateway

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
	"weather-app/internal/domain"

	"github.com/joho/godotenv"
)

type WeatherAPI struct {
}

func NewWeatherAPI() *WeatherAPI {
	return &WeatherAPI{}
}

func (w *WeatherAPI) GetWeather(city string) (*domain.Weather, error) {
	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
	}
	apiKey := os.Getenv("WEATHER_API_KEY")
	url := fmt.Sprintf(
		"http://api.openweathermap.org/data/2.5/weather?q=%s&units=metric&appid=%s",
		city, apiKey,
	)
	log.Println("Fetching weather data from:", url)

	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	// ✅ Check API status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("weather API returned status %d for city '%s'", resp.StatusCode, city)
	}

	var data struct {
		Main struct {
			Temp     float64 `json:"temp"`
			Humidity float64 `json:"humidity"`
		} `json:"main"`
		Weather []struct {
			Description string `json:"description"`
		} `json:"weather"`
		Name string `json:"name"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, err
	}

	return &domain.Weather{
		City:        data.Name,
		Temperature: data.Main.Temp,
		Description: data.Weather[0].Description,
		Humidity:    data.Main.Humidity,
		UpdatedAt:   time.Now(),
	}, nil
}
