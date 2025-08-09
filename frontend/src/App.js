// src/App.js
import React, { useState } from "react";
import { ThemeProvider } from "@mui/material/styles";
import { CssBaseline, Container, Typography } from "@mui/material";
import axios from "axios";
import theme from "./theme";
import SearchBar from "./components/SearchBar";
import WeatherCard from "./components/WeatherCard";

function App() {
  const [city, setCity] = useState("");
  const [weather, setWeather] = useState(null);
  //const API_URL = window._env_.REACT_APP_API_URL || 'http://localhost:8000';

  const fetchWeather = async () => {
    try {
      const res = await axios.get(`/api/weather?location=${city}`);
      setWeather(res.data);
    } catch (err) {
      alert("Error fetching weather data");
    }
  };

  return (
    <ThemeProvider theme={theme}>
      <CssBaseline />
      <Container>
        <Typography variant="h3" align="center" mt={4}>
          Weather App
        </Typography>
        <SearchBar city={city} setCity={setCity} fetchWeather={fetchWeather} />
        <WeatherCard weather={weather} />
      </Container>
    </ThemeProvider>
  );
}

export default App;
