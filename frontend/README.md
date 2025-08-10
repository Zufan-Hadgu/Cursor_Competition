# Eco Route Planner - Frontend

A modern React application for finding eco-friendly travel routes with real-time CO₂ emission calculations.

## 🌟 Features

### UI Design
- **Responsive Layout**: Beautiful Tailwind CSS design that works on desktop and mobile
- **Modern Interface**: Clean, intuitive design with eco-friendly color scheme
- **Interactive Map**: LeafletJS integration for route visualization
- **Route Cards**: Responsive cards showing route details with eco-friendliness indicators

### Functionality
- **Route Search**: Input start and end locations (addresses or coordinates)
- **Multiple Transport Modes**: Driving, cycling, walking, and public transport
- **Real-time CO₂ Calculation**: Automatic emission calculations for each route
- **Eco-friendly Sorting**: Routes automatically sorted from most to least environmentally friendly
- **Interactive Map**: Click routes to highlight them on the map
- **Loading States**: Smooth loading animations and error handling

### Integration
- **Backend API**: Connects to Go backend at `http://localhost:8080/api/routes`
- **Custom Hooks**: `useRoutes` hook for state management and API calls
- **Data Formatting**: CO₂ values to 2 decimal places, distances to 1 decimal place
- **CORS Support**: Configured for cross-origin requests

## 🚀 Quick Start

### Prerequisites
- Node.js (v14 or higher)
- npm or yarn
- Backend server running on `http://localhost:8080`

### Installation

1. **Install dependencies**:
   ```bash
   npm install
   ```

2. **Start the development server**:
   ```bash
   npm start
   ```

3. **Open your browser**:
   Navigate to `http://localhost:3000`

### Build for Production

```bash
npm run build
```

## 📁 Project Structure

```
src/
├── components/
│   ├── RouteForm.jsx       # Search form with start/end inputs
│   ├── MapDisplay.jsx      # Leaflet map component
│   └── RoutesList.jsx      # Route cards list
├── hooks/
│   └── useRoutes.js        # Custom hook for API management
├── App.jsx                 # Main application component
├── index.jsx              # Application entry point
└── index.css              # Tailwind CSS and custom styles
```

## 🎨 Component Details

### RouteForm
- **Purpose**: Handles user input for start and end locations
- **Features**: 
  - Form validation
  - Loading states
  - Example route buttons
  - Error display
  - Responsive design

### MapDisplay
- **Purpose**: Displays selected route on an interactive map
- **Features**:
  - LeafletJS integration
  - Route polyline visualization
  - Start/end markers
  - Automatic map fitting
  - Custom marker styling

### RoutesList
- **Purpose**: Shows all available routes sorted by eco-friendliness
- **Features**:
  - Route cards with mode icons
  - CO₂ emission badges
  - Distance and duration display
  - Selection highlighting
  - Scrollable list

### useRoutes Hook
- **Purpose**: Manages route fetching and state
- **Features**:
  - API integration
  - Loading states
  - Error handling
  - Route selection
  - State management

## 🎯 Usage Examples

### Basic Route Search
1. Enter start location (e.g., "London")
2. Enter end location (e.g., "Paris")
3. Click "Find Eco-Friendly Routes"
4. View results sorted by CO₂ emissions

### Using Coordinates
- Start: `51.5074,-0.1278` (London)
- End: `48.8566,2.3522` (Paris)

### Example Routes
The app includes quick buttons for:
- London → Paris
- New York → Boston
- London → Paris (coordinates)

## 🔧 Configuration

### Environment Variables
Create a `.env` file in the frontend directory:

```env
REACT_APP_API_URL=http://localhost:8080
REACT_APP_MAP_TILE_URL=https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png
```

### Tailwind CSS Customization
Edit `tailwind.config.js` to customize:
- Color scheme
- Spacing
- Typography
- Custom components

## 🧪 Testing

```bash
# Run tests
npm test

# Run tests with coverage
npm test -- --coverage
```

## 📱 Responsive Design

The application is fully responsive with:
- **Desktop**: Sidebar layout with map and routes list
- **Tablet**: Stacked layout with map above routes
- **Mobile**: Full-width layout with routes below map

## 🌱 Eco-Friendly Features

- **CO₂ Calculation**: Real-time emission calculations
- **Green Sorting**: Routes automatically sorted by environmental impact
- **Visual Indicators**: Color-coded eco-friendliness badges
- **Eco Tips**: Helpful information about sustainable travel

## 🔗 API Integration

The frontend communicates with the backend via:
- **Endpoint**: `POST /api/routes`
- **Request Format**: JSON with start/end locations
- **Response Format**: JSON with route array and metadata

## 🚀 Deployment

### Build for Production
```bash
npm run build
```

### Deploy to Netlify
1. Connect your repository
2. Set build command: `npm run build`
3. Set publish directory: `build`

### Deploy to Vercel
1. Connect your repository
2. Vercel will auto-detect React settings
3. Deploy automatically

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## 📄 License

This project is licensed under the MIT License.

## 🙏 Acknowledgments

- **OpenRouteService**: For route calculation API
- **LeafletJS**: For interactive maps
- **Tailwind CSS**: For beautiful styling
- **React**: For the amazing framework

