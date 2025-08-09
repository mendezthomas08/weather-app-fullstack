
# Weather App

This is a full-stack weather application consisting of a Go backend and a React frontend, both containerized with Docker. Kubernetes manifests for deployment are also included.

---

## Project Structure

```
backend/
├── .env
├── Dockerfile
├── go.mod
├── go.sum
├── api-test/
│   └── get-weather.http
├── cmd/
│   └── main.go
└── internal/
    ├── domain/
    │   └── weather.go
    ├── interface/
    │   ├── controller/
    │   │   └── weather-handler.go
    │   └── gateway/
    │       └── weather-api.go
    └── usecase/
        └── weather_usecase.go

frontend/
├── .gitignore
├── Dockerfile
├── entrypoint.sh
├── nginx.conf
├── package-lock.json
├── package.json
├── README.md
├── public/
│   ├── env-config.js
│   ├── favicon.ico
│   ├── index.html
│   ├── logo192.png
│   ├── logo512.png
│   ├── manifest.json
│   └── robots.txt
└── src/
    ├── App.css
    ├── App.js
    ├── App.test.js
    ├── index.css
    ├── index.js
    ├── logo.svg
    ├── reportWebVitals.js
    ├── setupTests.js
    ├── theme.js
    └── components/
        ├── SearchBar.js
        └── WeatherCard.js

kubernetes/
├── weather-app-backend/
│   ├── weather-app-deployment.yaml
│   └── weather-app-secret.yaml
└── weather-app-frontend/
    └── weather-app-ui-deployment.yaml
```

---

## How to Run Locally

### Backend

1. Create a `.env` file in the `backend` folder with your environment variables.
2. Build and run the backend Docker image:
   ```bash
   docker build -t your-backend-image:tag ./backend
   docker run -p 8000:8000 your-backend-image:tag
   ```

### Frontend

1. Build and run the frontend Docker image:
   ```bash
   docker build -t your-frontend-image:tag ./frontend
   docker run -p 3000:80 your-frontend-image:tag
   ```

### Kubernetes

Apply the manifests under the `kubernetes` folder to deploy your app to a Kubernetes cluster:
```bash
kubectl apply -f kubernetes/weather-app-backend/weather-app-deployment.yaml
kubectl apply -f kubernetes/weather-app-backend/weather-app-secret.yaml
kubectl apply -f kubernetes/weather-app-frontend/weather-app-ui-deployment.yaml
```

---

## Environment Variables

- `WEATHER_API_KEY`: Your weather API key for the backend.
- `REACT_APP_API_URL`: The backend API URL configured for the frontend.

---

## Technologies Used

- Go for backend API
- React for frontend UI
- Docker for containerization
- Kubernetes for orchestration

---

## License

MIT License
