package services

import "eco_route_backend/internal/domain/entities"

// CarbonService defines the interface for carbon emission calculations
type CarbonService interface {
	CalculateCO2Emissions(distance float64, mode entities.TransportMode) float64
	GetCarbonFactors() entities.CarbonFactors
	SetCarbonFactors(factors entities.CarbonFactors)
}

// RouteService defines the interface for route planning operations
type RouteService interface {
	GetEcoFriendlyRoutes(request entities.RouteRequest) (*entities.RouteResponse, error)
	SortRoutesByEcoFriendliness(routes []entities.Route) []entities.Route
}
