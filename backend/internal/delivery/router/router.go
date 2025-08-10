package router

import (
	"net/http"

	"eco_route_backend/internal/delivery/controller"
)

// Router sets up the HTTP routes for the application
type Router struct {
	routeController *controller.RouteController
}

// NewRouter creates a new router instance
func NewRouter(routeController *controller.RouteController) *Router {
	return &Router{
		routeController: routeController,
	}
}

// SetupRoutes configures all the HTTP routes
func (r *Router) SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()

	// Health check endpoint
	mux.HandleFunc("/health", r.routeController.HealthCheck)

	// Route planning endpoint
	mux.HandleFunc("/api/routes", r.routeController.GetEcoFriendlyRoutes)

	return mux
}
