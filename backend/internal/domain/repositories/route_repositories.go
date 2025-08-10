package repositories

import "eco_route_backend/internal/domain/entities"

type RouteRepository interface {
	GetRoutes(startCoords, endCoords entities.Coordinates, modes []entities.TransportMode) ([]entities.Route, error)
	GeocodeAddress(address string) (*entities.Coordinates, error)
}
