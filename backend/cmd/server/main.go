package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"eco_route_backend/internal/delivery/controller"
	"eco_route_backend/internal/delivery/router"
	infra "eco_route_backend/internal/infrastructure/services"
	repos "eco_route_backend/internal/repositories"
)

func main() {
	// Load .env from project root (backend/.env)
	if err := godotenv.Load("../../.env"); err != nil {
		log.Println("Warning: .env file not found, using system environment variables")
	}

	// Configuration
	orsBaseURL := getEnv("ORS_BASE_URL", "https://api.openrouteservice.org")
	orsAPIKey := getEnv("ORS_API_KEY", "")
	port := getEnv("PORT", "8080")

	// Initialize infrastructure services
	orsClient := infra.NewORSClient(orsBaseURL, orsAPIKey)

	// Initialize repositories
	routeRepo := repos.NewRouteRepository(orsClient)

	// Initialize domain services
	carbonService := infra.NewCarbonService()
	routeService := infra.NewRouteService(routeRepo, carbonService)

	// Initialize controllers
	routeController := controller.NewRouteController(routeService)

	// Initialize router
	appRouter := router.NewRouter(routeController)
	mux := appRouter.SetupRoutes()

	// Start server
	log.Printf("Starting Eco-Route Backend server on port %s", port)
	log.Printf("OpenRouteService URL: %s", orsBaseURL)

	if orsAPIKey == "" {
		log.Println("Warning: No OpenRouteService API key provided. Some features may be limited.")
	}

	// Add logging middleware
	handler := loggingMiddleware(mux)

	if err := http.ListenAndServe(":"+port, handler); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}

// getEnv gets an environment variable or returns a default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// loggingMiddleware adds basic request logging
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Printf("%s %s %s", r.RemoteAddr, r.Method, r.URL)
		next.ServeHTTP(w, r)
	})
}
