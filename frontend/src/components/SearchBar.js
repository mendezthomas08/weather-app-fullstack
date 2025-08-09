// src/components/SearchBar.js
import React from "react";
import { TextField, Button, Box } from "@mui/material";

export default function SearchBar({ city, setCity, fetchWeather }) {
  return (
    <Box display="flex" gap={2} alignItems="center" justifyContent="center" mt={4}>
      <TextField
        label="Enter City"
        variant="outlined"
        value={city}
        onChange={(e) => setCity(e.target.value)}
      />
      <Button variant="contained" color="primary" onClick={fetchWeather}>
        Get Weather
      </Button>
    </Box>
  );
}
