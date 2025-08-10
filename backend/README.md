# Eco-Route Backend

A Go-based backend service for eco-friendly route planning that calculates CO₂ emissions for different transportation modes.

## 🌍 Features

- **Multi-modal Route Planning**: Supports driving, cycling, walking, and public transport
- **CO₂ Emission Calculation**: Calculates carbon footprint for each route option
- **Eco-friendly Sorting**: Routes are automatically sorted from most to least eco-friendly
- **OpenRouteService Integration**: Uses OpenRouteService API for accurate route data
- **Clean Architecture**: Follows Go clean architecture principles

## 🏗️ Architecture

The project follows Clean Architecture principles with the following layers:

```
backend/
├── Domain/           # Business logic and entities
│   ├── entities/     # Core business objects
│   ├── services/     # Business service interfaces
│   └── repositories/ # Data access interfaces
├── Infrastructure/   # External services and implementations
│   └── services/     # OpenRouteService client, etc.
├── Repositories/     # Data access implementations
├── Delivery/         # HTTP controllers and routing
│   ├── controller/   # HTTP request handlers
│   └── router/       # Route definitions
└── server/           # Application entry point
```

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- OpenRouteService API key (optional, but recommended)

### Installation

1. Clone the repository
2. Navigate to the backend directory:
   ```bash
   cd backend
   ```

3. Install dependencies:
   ```bash
   go mod tidy
   ```

4. Set environment variables (optional):
   ```bash
   export ORS_API_KEY="your_openrouteservice_api_key"
   export ORS_BASE_URL="https://api.openrouteservice.org"
   export PORT="8080"
   ```

5. Run the server:
   ```bash
   go run server/main.go
   ```

The server will start on `http://localhost:8080`

## 📡 API Endpoints

### Health Check
```
GET /health
```
Returns service health status.

### Route Planning
```
POST /api/routes
```

**Request Body:**
```json
{
  "start_lat": 51.5074,
  "start_lng": -0.1278,
  "end_lat": 48.8566,
  "end_lng": 2.3522,
  "start_location": "London",
  "end_location": "Paris"
}
```

**Response:**
```json
{
  "routes": [
    {
      "transport_mode": "cycling",
      "distance_km": 344.2,
      "duration_minutes": 1440,
      "co2_emissions_kg": 0.0,
      "coordinates": [...],
      "summary": "Cycle 344.2 km in 1440 minutes (0.00 kg CO2)"
    },
    {
      "transport_mode": "driving",
      "distance_km": 344.2,
      "duration_minutes": 240,
      "co2_emissions_kg": 68.84,
      "coordinates": [...],
      "summary": "Drive 344.2 km in 240 minutes (68.84 kg CO2)"
    }
  ],
  "request": {
    "start_location": "London",
    "end_location": "Paris",
    "start_coords": {"latitude": 51.5074, "longitude": -0.1278},
    "end_coords": {"latitude": 48.8566, "longitude": 2.3522}
  }
}
```

## 🌱 CO₂ Emission Factors

The system uses the following default emission factors (kg CO₂ per km):

- **Driving**: 0.2 kg CO₂/km (average car)
- **Cycling**: 0.0 kg CO₂/km (no direct emissions)
- **Walking**: 0.0 kg CO₂/km (no direct emissions)
- **Public Transport**: 0.05 kg CO₂/km (bus/train per passenger)

These factors can be customized in the `CarbonFactors` struct.

## 🔧 Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `ORS_API_KEY` | "" | OpenRouteService API key |
| `ORS_BASE_URL` | "https://api.openrouteservice.org" | OpenRouteService base URL |
| `PORT` | "8080" | Server port |

### OpenRouteService API Key

To get an API key:
1. Visit [OpenRouteService](https://openrouteservice.org/)
2. Sign up for a free account
3. Generate an API key
4. Set the `ORS_API_KEY` environment variable

## 🧪 Testing

Run tests:
```bash
go test ./...
```

## 📝 Development

### Project Structure

- **Domain Layer**: Contains business logic, entities, and interfaces
- **Infrastructure Layer**: External service implementations (OpenRouteService client)
- **Repository Layer**: Data access implementations
- **Delivery Layer**: HTTP controllers and routing
- **Server**: Application entry point and dependency injection

### Adding New Features

1. Define interfaces in the Domain layer
2. Implement business logic in Domain services
3. Create infrastructure implementations
4. Add HTTP handlers in the Delivery layer
5. Update routing in the router

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

