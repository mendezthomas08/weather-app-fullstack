// src/components/WeatherCard.js
import React from "react";
import { Card, CardContent, Typography, Box } from "@mui/material";

export default function WeatherCard({ weather }) {
  if (!weather) return null;


  return (
    <Box display="flex" justifyContent="center" mt={4}>
      <Card sx={{ width: 300, textAlign: "center" }}>
        <CardContent>
          <Typography variant="h5">{weather.city}</Typography>
          <Typography variant="h6">{weather.description}</Typography>
          <Typography variant="h4">
            {Math.round(weather.temperature)}°C
          </Typography>
          <Typography>Humidity: {weather.humidity}%</Typography>
          <Typography>Updated At: {weather.updated_at}</Typography>
        </CardContent>
      </Card>
    </Box>
  );
}
