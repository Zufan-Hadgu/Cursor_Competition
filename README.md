# 🌍 Eco-Route Planner

A comprehensive web application that helps users find the most environmentally friendly routes between locations. The system calculates CO₂ emissions for different transportation modes and sorts routes from most to least eco-friendly.

## 🚀 Features

- **Multi-modal Route Planning**: Supports driving, cycling, walking, and public transport
- **CO₂ Emission Calculation**: Realistic carbon footprint calculations for each transport mode
- **Eco-friendly Sorting**: Routes automatically sorted by environmental impact
- **Beautiful UI**: Modern, responsive frontend with intuitive design
- **OpenRouteService Integration**: Accurate route data from OpenRouteService API
- **Clean Architecture**: Well-structured Go backend following clean architecture principles

## 🏗️ Architecture

The project follows a clean architecture pattern with clear separation of concerns:

```
Eco-route/
├── backend/                 # Go backend service
│   ├── Domain/             # Business logic and entities
│   │   ├── entities/       # Core business objects
│   │   ├── services/       # Business service interfaces
│   │   └── repositories/   # Data access interfaces
│   ├── Infrastructure/     # External services
│   │   └── services/       # OpenRouteService client
│   ├── Repositories/       # Data access implementations
│   ├── Delivery/           # HTTP layer
│   │   ├── controller/     # HTTP request handlers
│   │   └── router/         # Route definitions
│   └── server/             # Application entry point
└── frontend/               # React frontend application
    ├── src/                # React source code
    │   ├── components/     # React components
    │   ├── hooks/          # Custom React hooks
    │   └── index.css       # Tailwind CSS styles
    ├── public/             # Static assets
    └── package.json        # Dependencies and scripts
```

## 🛠️ Technology Stack

### Backend
- **Language**: Go 1.21+
- **Architecture**: Clean Architecture
- **HTTP Server**: Standard library `net/http`
- **External API**: OpenRouteService for route data
- **Testing**: Go testing framework

### Frontend
- **Language**: React 18 with modern JavaScript
- **Styling**: Tailwind CSS with custom eco-friendly theme
- **UI Framework**: React components with responsive design
- **HTTP Client**: Fetch API with custom hooks
- **Maps**: LeafletJS integration for route visualization

## 🚀 Quick Start

### Prerequisites

- Go 1.21 or higher
- Web browser (for frontend)
- OpenRouteService API key (optional, but recommended)

### Backend Setup

1. **Navigate to backend directory**:
   ```bash
   cd backend
   ```

2. **Install dependencies**:
   ```bash
   go mod tidy
   ```

3. **Set environment variables** (optional):
   ```bash
   # Windows PowerShell
   $env:ORS_API_KEY="your_openrouteservice_api_key"
   $env:ORS_BASE_URL="https://api.openrouteservice.org"
   $env:PORT="8080"
   
   # Linux/macOS
   export ORS_API_KEY="your_openrouteservice_api_key"
   export ORS_BASE_URL="https://api.openrouteservice.org"
   export PORT="8080"
   ```

4. **Run the server**:
   ```bash
   go run server/main.go
   ```

The backend will start on `http://localhost:8080`

### Frontend Setup

1. **Navigate to frontend directory**:
   ```bash
   cd frontend
   ```

2. **Install dependencies**:
   ```bash
   npm install
   ```

3. **Start the development server**:
   ```bash
   npm start
   ```

4. **Access the application**:
   - Open `http://localhost:3000` in your browser
   - The React app will automatically reload on changes

## 📡 API Documentation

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

The system uses realistic emission factors based on research:

| Transport Mode | CO₂ per km | Notes |
|----------------|------------|-------|
| **Driving** | 0.2 kg CO₂/km | Average car emissions |
| **Cycling** | 0.0 kg CO₂/km | No direct emissions |
| **Walking** | 0.0 kg CO₂/km | No direct emissions |
| **Public Transport** | 0.05 kg CO₂/km | Bus/train per passenger |

## 🔧 Configuration

### Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `ORS_API_KEY` | "" | OpenRouteService API key |
| `ORS_BASE_URL` | "https://api.openrouteservice.org" | OpenRouteService base URL |
| `PORT` | "8080" | Server port |

### Getting an OpenRouteService API Key

1. Visit [OpenRouteService](https://openrouteservice.org/)
2. Sign up for a free account
3. Generate an API key
4. Set the `ORS_API_KEY` environment variable

## 🧪 Testing

### Backend Tests
```bash
cd backend
go test -v
```

### Manual Testing
Use the provided example script:
```bash
cd backend
./example_request.sh
```

## 🎨 Frontend Features

### React Components
- **RouteForm**: Search form with start/end location inputs and validation
- **MapDisplay**: Interactive LeafletJS map showing selected routes
- **RoutesList**: Responsive cards displaying all routes sorted by eco-friendliness
- **useRoutes Hook**: Custom hook for API state management and data fetching

### UI/UX Features
- **Responsive Design**: Works seamlessly on desktop, tablet, and mobile
- **Interactive Forms**: Easy-to-use route planning interface with real-time validation
- **Visual Feedback**: Loading states, success/error messages, and smooth animations
- **Example Routes**: Pre-filled examples for quick testing
- **Eco-friendly Indicators**: Color-coded route cards with emission badges
- **Interactive Map**: Click routes to highlight them on the map with custom markers
- **Modern Styling**: Beautiful Tailwind CSS design with eco-friendly color scheme

## 🔍 Usage Examples

### Example 1: London to Paris
- **Walking**: 0 kg CO₂ (344 km, ~7 days)
- **Cycling**: 0 kg CO₂ (344 km, ~24 hours)
- **Public Transport**: 17.2 kg CO₂ (344 km, ~4 hours)
- **Driving**: 68.8 kg CO₂ (344 km, ~4 hours)

### Example 2: NYC to Boston
- **Walking**: 0 kg CO₂ (306 km, ~6 days)
- **Cycling**: 0 kg CO₂ (306 km, ~20 hours)
- **Public Transport**: 15.3 kg CO₂ (306 km, ~4 hours)
- **Driving**: 61.2 kg CO₂ (306 km, ~3.5 hours)

## 🚀 Deployment

### Backend Deployment
1. Build the application:
   ```bash
   cd backend
   go build -o eco-route-backend server/main.go
   ```

2. Deploy the binary to your server
3. Set environment variables
4. Run the application

### Frontend Deployment
1. Build the React application:
   ```bash
   cd frontend
   npm run build
   ```

2. Deploy the `build` folder to your web server
3. Update the API URL in the code to point to your backend
4. Ensure CORS is properly configured on the backend

### Alternative Deployment Options
- **Netlify**: Connect repository and set build command to `npm run build`
- **Vercel**: Connect repository for automatic deployment
- **GitHub Pages**: Use `gh-pages` package for static hosting

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 Development Roadmap

- [x] ✅ React frontend with modern UI
- [x] ✅ Interactive map integration with LeafletJS
- [x] ✅ Responsive design with Tailwind CSS
- [x] ✅ Custom React hooks for state management
- [ ] Add geocoding service integration
- [ ] Implement route caching
- [ ] Add more transport modes (electric vehicles, scooters)
- [ ] Create mobile app version
- [ ] Add user accounts and route history
- [ ] Add real-time traffic data integration
- [ ] Implement PWA features
- [ ] Add offline route caching

## 🐛 Troubleshooting

### Common Issues

1. **Backend won't start**:
   - Check if port 8080 is available
   - Verify Go version (1.21+)
   - Check environment variables

2. **API requests failing**:
   - Verify OpenRouteService API key
   - Check network connectivity
   - Review API rate limits

3. **Frontend not connecting**:
   - Ensure backend is running on localhost:8080
   - Check browser console for CORS errors
   - Verify API endpoint URLs

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [OpenRouteService](https://openrouteservice.org/) for providing route data
- Go community for excellent documentation and tools
- Environmental research organizations for emission factor data

---

**🌍 Make every journey count for the planet!**
