import React from 'react';
import RouteForm from './components/RouteForm';
import MapDisplay from './components/MapDisplay';
import RoutesList from './components/RoutesList';
import useRoutes from './hooks/useRoutes';

function App() {
  const {
    routes,
    loading,
    error,
    selectedRoute,
    fetchRoutes,
    selectRoute,
    clearRoutes
  } = useRoutes();

  const handleSearch = (startLocation, endLocation) => {
    fetchRoutes(startLocation, endLocation);
  };

  return (
    <div className="min-h-screen bg-gray-50">
      {/* Header */}
      <header className="bg-white shadow-sm border-b border-gray-200">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8">
          <div className="flex items-center justify-between h-16">
            <div className="flex items-center space-x-3">
              <div className="text-2xl">🌱</div>
              <h1 className="text-xl font-bold text-gray-900">
                Eco Route Planner
              </h1>
            </div>
            <div className="text-sm text-gray-600">
              Find the greenest way to travel
            </div>
          </div>
        </div>
      </header>

      {/* Main Content */}
      <main className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-8">
        {/* Search Form */}
        <RouteForm 
          onSearch={handleSearch}
          loading={loading}
          error={error}
        />

        {/* Results Section */}
        {routes.length > 0 && (
          <div className="grid grid-cols-1 lg:grid-cols-3 gap-6">
            {/* Map - Takes up 2/3 of the space on large screens */}
            <div className="lg:col-span-2">
              <MapDisplay selectedRoute={selectedRoute} />
            </div>
            
            {/* Routes List - Takes up 1/3 of the space on large screens */}
            <div className="lg:col-span-1">
              <RoutesList 
                routes={routes}
                selectedRoute={selectedRoute}
                onRouteSelect={selectRoute}
              />
            </div>
          </div>
        )}

        {/* Mobile Layout - Routes list below map */}
        {routes.length > 0 && (
          <div className="lg:hidden mt-6">
            <RoutesList 
              routes={routes}
              selectedRoute={selectedRoute}
              onRouteSelect={selectRoute}
            />
          </div>
        )}

        {/* Empty State */}
        {!loading && routes.length === 0 && !error && (
          <div className="text-center py-12">
            <div className="text-6xl mb-4">🌍</div>
            <h2 className="text-2xl font-semibold text-gray-800 mb-2">
              Ready to find your eco-friendly route?
            </h2>
            <p className="text-gray-600 max-w-md mx-auto">
              Enter your start and destination locations above to discover the most environmentally friendly travel options.
            </p>
          </div>
        )}

        {/* Loading State */}
        {loading && (
          <div className="text-center py-12">
            <div className="inline-block animate-spin rounded-full h-12 w-12 border-b-2 border-eco-green mb-4"></div>
            <p className="text-gray-600">Finding the best eco-friendly routes...</p>
          </div>
        )}
      </main>

      {/* Footer */}
      <footer className="bg-white border-t border-gray-200 mt-12">
        <div className="max-w-7xl mx-auto px-4 sm:px-6 lg:px-8 py-6">
          <div className="text-center text-sm text-gray-600">
            <p>🌱 Built with sustainability in mind • CO₂ emissions calculated based on standard factors</p>
            <p className="mt-1">
              Powered by OpenRouteService API • 
              <a 
                href="https://github.com/your-repo/eco-route" 
                className="text-eco-green hover:text-eco-dark-green ml-1"
                target="_blank"
                rel="noopener noreferrer"
              >
                View on GitHub
              </a>
            </p>
          </div>
        </div>
      </footer>
    </div>
  );
}

export default App;

