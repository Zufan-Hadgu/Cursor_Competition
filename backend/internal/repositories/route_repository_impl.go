package repositories

import (
	"sync"

	"eco_route_backend/internal/domain/entities"
	infra "eco_route_backend/internal/infrastructure/services"
)

type RouteRepositoryImpl struct {
	orsClient *infra.ORSClient
}

func NewRouteRepository(orsClient *infra.ORSClient) *RouteRepositoryImpl {
	return &RouteRepositoryImpl{orsClient: orsClient}
}

func (r *RouteRepositoryImpl) GetRoutes(startCoords, endCoords entities.Coordinates, modes []entities.TransportMode) ([]entities.Route, error) {
	var wg sync.WaitGroup
	routesChan := make(chan entities.Route, len(modes))
	errChan := make(chan error, len(modes))

	for _, mode := range modes {
		wg.Add(1)
		go func(m entities.TransportMode) {
			defer wg.Done()
			route, err := r.orsClient.GetRoute(startCoords, endCoords, m)
			if err != nil {
				errChan <- err
				return
			}
			routesChan <- *route
		}(mode)
	}

	wg.Wait()
	close(routesChan)
	close(errChan)

	routes := make([]entities.Route, 0, len(modes))
	for route := range routesChan {
		routes = append(routes, route)
	}
	if len(routes) == 0 {
		// If all failed, return the first error if available
		for err := range errChan {
			return nil, err
		}
	}
	return routes, nil
}

func (r *RouteRepositoryImpl) GeocodeAddress(address string) (*entities.Coordinates, error) {
	return r.orsClient.GeocodeAddress(address)
}
