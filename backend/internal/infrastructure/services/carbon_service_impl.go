package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sort"

	"eco_route_backend/internal/domain/entities"
	"eco_route_backend/internal/domain/repositories"
)

// CarbonServiceImpl implements the CarbonService interface
type CarbonServiceImpl struct {
	carbonFactors entities.CarbonFactors
}

// NewCarbonService creates a new carbon service instance
func NewCarbonService() *CarbonServiceImpl {
	return &CarbonServiceImpl{
		carbonFactors: entities.DefaultCarbonFactors,
	}
}

// CalculateCO2Emissions calculates CO2 emissions for a given distance and transport mode
func (c *CarbonServiceImpl) CalculateCO2Emissions(distance float64, mode entities.TransportMode) float64 {
	var factor float64

	switch mode {
	case entities.Driving:
		factor = c.carbonFactors.Driving
	case entities.Cycling:
		factor = c.carbonFactors.Cycling
	case entities.Walking:
		factor = c.carbonFactors.Walking
	case entities.PublicTransport:
		factor = c.carbonFactors.PublicTransport
	default:
		factor = c.carbonFactors.Driving
	}

	return distance * factor
}

// GetCarbonFactors returns the current carbon factors
func (c *CarbonServiceImpl) GetCarbonFactors() entities.CarbonFactors {
	return c.carbonFactors
}

// SetCarbonFactors updates the carbon factors
func (c *CarbonServiceImpl) SetCarbonFactors(factors entities.CarbonFactors) {
	c.carbonFactors = factors
}

// RouteServiceImpl implements the RouteService interface
type RouteServiceImpl struct {
	routeRepo     repositories.RouteRepository
	carbonService *CarbonServiceImpl
}

// NewRouteService creates a new route service instance
func NewRouteService(routeRepo repositories.RouteRepository, carbonService *CarbonServiceImpl) *RouteServiceImpl {
	return &RouteServiceImpl{
		routeRepo:     routeRepo,
		carbonService: carbonService,
	}
}

// GetEcoFriendlyRoutes fetches routes for all transport modes and sorts them by eco-friendliness
func (r *RouteServiceImpl) GetEcoFriendlyRoutes(request entities.RouteRequest) (*entities.RouteResponse, error) {
	// Resolve coordinates if only addresses provided
	start := request.StartCoords
	end := request.EndCoords
	var err error
	if (start.Latitude == 0 && start.Longitude == 0) && request.StartLocation != "" {
		if startPtr, geErr := r.routeRepo.GeocodeAddress(request.StartLocation); geErr == nil {
			start = *startPtr
		} else {
			return nil, geErr
		}
	}
	if (end.Latitude == 0 && end.Longitude == 0) && request.EndLocation != "" {
		if endPtr, geErr := r.routeRepo.GeocodeAddress(request.EndLocation); geErr == nil {
			end = *endPtr
		} else {
			return nil, geErr
		}
	}

	// Define all transport modes to check
	modes := []entities.TransportMode{
		entities.Walking,
		entities.Cycling,
		entities.PublicTransport,
		entities.Driving,
	}

	// Get routes for all modes
	routes, err := r.routeRepo.GetRoutes(start, end, modes)
	if err != nil {
		// Translate common ORS errors to friendly messages
		if httpErr, ok := err.(*ORSHTTPError); ok {
			// Create a compact JSON message to bubble to controller
			msg := map[string]any{
				"provider":  "openrouteservice",
				"operation": httpErr.Operation,
				"status":    httpErr.StatusCode,
			}
			// Classify 401/403/429 specially; others generic
			switch httpErr.StatusCode {
			case http.StatusUnauthorized, http.StatusForbidden:
				msg["error"] = "Your API key is not permitted for this service. Enable Directions and Geocoding or use a valid key."
			case http.StatusTooManyRequests:
				msg["error"] = "Rate limit exceeded. Please wait and try again."
			default:
				msg["error"] = "Upstream service error."
			}
			b, _ := json.Marshal(msg)
			return nil, fmt.Errorf(string(b))
		}
		return nil, err
	}

	// Calculate CO2 emissions for each route
	for i := range routes {
		routes[i].CO2Emissions = r.carbonService.CalculateCO2Emissions(routes[i].Distance, routes[i].TransportMode)
		routes[i].Summary = r.generateRouteSummary(routes[i])
	}

	// Sort routes by eco-friendliness (lowest CO2 first)
	sortedRoutes := r.SortRoutesByEcoFriendliness(routes)

	return &entities.RouteResponse{
		Routes:  sortedRoutes,
		Request: request,
	}, nil
}

// SortRoutesByEcoFriendliness sorts routes by CO2 emissions (ascending)
func (r *RouteServiceImpl) SortRoutesByEcoFriendliness(routes []entities.Route) []entities.Route {
	sorted := make([]entities.Route, len(routes))
	copy(sorted, routes)

	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].CO2Emissions < sorted[j].CO2Emissions
	})

	return sorted
}

// generateRouteSummary creates a human-readable summary for the route
func (r *RouteServiceImpl) generateRouteSummary(route entities.Route) string {
	durationMinutes := int(route.Duration.Minutes())

	switch route.TransportMode {
	case entities.Walking:
		return fmt.Sprintf("Walk %.1f km in %d minutes (%.2f kg CO2)", route.Distance, durationMinutes, route.CO2Emissions)
	case entities.Cycling:
		return fmt.Sprintf("Cycle %.1f km in %d minutes (%.2f kg CO2)", route.Distance, durationMinutes, route.CO2Emissions)
	case entities.PublicTransport:
		return fmt.Sprintf("Take public transport %.1f km in %d minutes (%.2f kg CO2)", route.Distance, durationMinutes, route.CO2Emissions)
	case entities.Driving:
		return fmt.Sprintf("Drive %.1f km in %d minutes (%.2f kg CO2)", route.Distance, durationMinutes, route.CO2Emissions)
	default:
		return fmt.Sprintf("Travel %.1f km in %d minutes (%.2f kg CO2)", route.Distance, durationMinutes, route.CO2Emissions)
	}
}
