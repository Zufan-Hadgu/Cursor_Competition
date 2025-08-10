package services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"eco_route_backend/internal/domain/entities"
)

type ORSClient struct {
	baseURL string
	apiKey  string
	client  *http.Client
}

type ORSRouteRequest struct {
	Coordinates [][]float64 `json:"coordinates"`
}

type ORSRouteResponse struct {
	Routes []struct {
		Summary struct {
			Distance float64 `json:"distance"`
			Duration float64 `json:"duration"`
		} `json:"summary"`
		Geometry struct {
			Coordinates [][]float64 `json:"coordinates"`
		} `json:"geometry"`
	} `json:"routes"`
}

// ORSHTTPError represents an HTTP error returned by OpenRouteService
type ORSHTTPError struct {
	StatusCode int
	Body       string
	Operation  string
}

func (e *ORSHTTPError) Error() string {
	return fmt.Sprintf("ORS %s error (%d): %s", e.Operation, e.StatusCode, e.Body)
}

// Geocoding response (simplified for first result)
type ORSGeocodeResponse struct {
	Features []struct {
		Geometry struct {
			Coordinates []float64 `json:"coordinates"`
		} `json:"geometry"`
	} `json:"features"`
}

func NewORSClient(baseURL, apiKey string) *ORSClient {
	return &ORSClient{
		baseURL: baseURL,
		apiKey:  apiKey,
		client: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *ORSClient) GetRoute(startCoords, endCoords entities.Coordinates, mode entities.TransportMode) (*entities.Route, error) {
	profile := c.getORSProfile(mode)
	url := fmt.Sprintf("%s/v2/directions/%s/geojson", c.baseURL, profile)

	payload := ORSRouteRequest{
		Coordinates: [][]float64{
			{startCoords.Longitude, startCoords.Latitude},
			{endCoords.Longitude, endCoords.Latitude},
		},
	}

	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.apiKey)
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, &ORSHTTPError{StatusCode: resp.StatusCode, Body: string(b), Operation: "directions"}
	}

	var orsResp ORSRouteResponse
	if err := json.NewDecoder(resp.Body).Decode(&orsResp); err != nil {
		return nil, err
	}

	if len(orsResp.Routes) == 0 {
		return nil, fmt.Errorf("no routes found")
	}

	r := orsResp.Routes[0]
	coords := make([]entities.Coordinates, 0, len(r.Geometry.Coordinates))
	for _, cpair := range r.Geometry.Coordinates {
		if len(cpair) == 2 {
			coords = append(coords, entities.Coordinates{Longitude: cpair[0], Latitude: cpair[1]})
		}
	}

	return &entities.Route{
		TransportMode: mode,
		Distance:      r.Summary.Distance / 1000.0,
		Duration:      time.Duration(r.Summary.Duration/60.0) * time.Minute,
		Coordinates:   coords,
	}, nil
}

// GeocodeAddress resolves a free-text address to coordinates using ORS Geocoding
func (c *ORSClient) GeocodeAddress(address string) (*entities.Coordinates, error) {
	if address == "" {
		return nil, fmt.Errorf("empty address")
	}
	u := fmt.Sprintf("%s/geocode/search?text=%s", c.baseURL, url.QueryEscape(address))

	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.apiKey)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		b, _ := io.ReadAll(resp.Body)
		return nil, &ORSHTTPError{StatusCode: resp.StatusCode, Body: string(b), Operation: "geocode"}
	}
	var geo ORSGeocodeResponse
	if err := json.NewDecoder(resp.Body).Decode(&geo); err != nil {
		return nil, err
	}
	if len(geo.Features) == 0 || len(geo.Features[0].Geometry.Coordinates) != 2 {
		return nil, fmt.Errorf("no geocode results")
	}
	lon := geo.Features[0].Geometry.Coordinates[0]
	lat := geo.Features[0].Geometry.Coordinates[1]
	return &entities.Coordinates{Latitude: lat, Longitude: lon}, nil
}

func (c *ORSClient) getORSProfile(mode entities.TransportMode) string {
	switch mode {
	case entities.Walking:
		return "foot-walking"
	case entities.Cycling:
		return "cycling-regular"
	case entities.PublicTransport:
		// ORS does not provide public transport directly; use driving as placeholder
		return "driving-car"
	case entities.Driving:
		fallthrough
	default:
		return "driving-car"
	}
}
