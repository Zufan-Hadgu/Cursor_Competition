package entities

import "time"

// TransportMode represents different modes of transportation
type TransportMode string

const (
	Driving         TransportMode = "driving"
	Cycling         TransportMode = "cycling"
	Walking         TransportMode = "walking"
	PublicTransport TransportMode = "public-transport"
)

// Coordinates represents a geographical point
type Coordinates struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// RouteRequest represents a request for route planning
type RouteRequest struct {
	StartLocation string      `json:"start_location"`
	EndLocation   string      `json:"end_location"`
	StartCoords   Coordinates `json:"start_coords"`
	EndCoords     Coordinates `json:"end_coords"`
}

// Route represents a complete route with all details
type Route struct {
	TransportMode TransportMode `json:"transport_mode"`
	Distance      float64       `json:"distance_km"`
	Duration      time.Duration `json:"duration_minutes"`
	CO2Emissions  float64       `json:"co2_emissions_kg"`
	Coordinates   []Coordinates `json:"coordinates"`
	Summary       string        `json:"summary"`
}

// RouteResponse represents the response containing all route options
type RouteResponse struct {
	Routes  []Route      `json:"routes"`
	Request RouteRequest `json:"request"`
}

// CarbonFactors defines CO2 emissions per km for different transport modes
type CarbonFactors struct {
	Driving         float64 // kg CO2 per km
	Cycling         float64 // kg CO2 per km (very low)
	Walking         float64 // kg CO2 per km (negligible)
	PublicTransport float64 // kg CO2 per km
}

// DefaultCarbonFactors provides realistic CO2 emission factors
var DefaultCarbonFactors = CarbonFactors{
	Driving:         0.2,  // Average car emissions
	Cycling:         0.0,  // No direct emissions
	Walking:         0.0,  // No direct emissions
	PublicTransport: 0.05, // Bus/train emissions per passenger
}
