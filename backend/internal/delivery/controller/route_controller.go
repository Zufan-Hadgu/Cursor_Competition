package controller

import (
	"encoding/json"
	"net/http"

	"eco_route_backend/internal/domain/entities"
	"eco_route_backend/internal/domain/services"
)

// RouteController handles HTTP requests for route planning
type RouteController struct {
	routeService services.RouteService
}

// NewRouteController creates a new route controller
func NewRouteController(routeService services.RouteService) *RouteController {
	return &RouteController{
		routeService: routeService,
	}
}

// RouteRequest represents the incoming HTTP request
type RouteRequest struct {
	StartLocation string  `json:"start_location"`
	EndLocation   string  `json:"end_location"`
	StartLat      float64 `json:"start_lat"`
	StartLng      float64 `json:"start_lng"`
	EndLat        float64 `json:"end_lat"`
	EndLng        float64 `json:"end_lng"`
}

// GetEcoFriendlyRoutes handles the route planning request
func (c *RouteController) GetEcoFriendlyRoutes(w http.ResponseWriter, r *http.Request) {
	// Set CORS headers for frontend integration
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

	// Handle preflight requests
	if r.Method == "OPTIONS" {
		w.WriteHeader(http.StatusOK)
		return
	}

	// Only allow POST requests
	if r.Method != "POST" {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Parse request body
	var req RouteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Validate required fields
	if req.StartLat == 0 && req.StartLng == 0 && req.StartLocation == "" {
		http.Error(w, "Start coordinates or location required", http.StatusBadRequest)
		return
	}
	if req.EndLat == 0 && req.EndLng == 0 && req.EndLocation == "" {
		http.Error(w, "End coordinates or location required", http.StatusBadRequest)
		return
	}

	// Create domain request
	domainReq := entities.RouteRequest{
		StartLocation: req.StartLocation,
		EndLocation:   req.EndLocation,
		StartCoords: entities.Coordinates{
			Latitude:  req.StartLat,
			Longitude: req.StartLng,
		},
		EndCoords: entities.Coordinates{
			Latitude:  req.EndLat,
			Longitude: req.EndLng,
		},
	}

	// Get eco-friendly routes
	response, err := c.routeService.GetEcoFriendlyRoutes(domainReq)
	if err != nil {
		// Attempt to pass through structured JSON message when available
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadGateway)
		// If err is JSON, write as-is; else wrap
		if len(err.Error()) > 0 && err.Error()[0] == '{' {
			w.Write([]byte(err.Error()))
		} else {
			json.NewEncoder(w).Encode(map[string]any{
				"error":   "Failed to get routes",
				"details": err.Error(),
			})
		}
		return
	}

	// Return response
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// HealthCheck provides a simple health check endpoint
func (c *RouteController) HealthCheck(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"message": "Eco-Route Backend is running",
	})
}
