import React from 'react';

const RoutesList = ({ routes, selectedRoute, onRouteSelect }) => {
  const getModeIcon = (mode) => {
    switch (mode.toLowerCase()) {
      case 'walking':
        return '🚶';
      case 'cycling':
        return '🚴';
      case 'public_transport':
        return '🚌';
      case 'driving':
        return '🚗';
      default:
        return '🚀';
    }
  };

  const getEcoColor = (index) => {
    if (index === 0) return 'border-eco-green bg-eco-light-green';
    if (index === 1) return 'border-green-400 bg-green-50';
    if (index === 2) return 'border-yellow-400 bg-yellow-50';
    return 'border-gray-300 bg-gray-50';
  };

  const getEcoBadge = (index) => {
    if (index === 0) return { text: 'Most Eco-Friendly', color: 'bg-eco-green text-white' };
    if (index === 1) return { text: 'Very Green', color: 'bg-green-500 text-white' };
    if (index === 2) return { text: 'Moderate', color: 'bg-yellow-500 text-white' };
    return { text: 'Less Green', color: 'bg-gray-500 text-white' };
  };

  const formatCO2 = (co2) => {
    return parseFloat(co2).toFixed(2);
  };

  const formatDistance = (distance) => {
    return parseFloat(distance).toFixed(1);
  };

  const formatDuration = (duration) => {
    return Math.round(duration);
  };

  if (!routes || routes.length === 0) {
    return (
      <div className="bg-white rounded-lg shadow-md p-6">
        <h3 className="text-lg font-semibold text-gray-800 mb-4">
          🛤️ Available Routes
        </h3>
        <div className="text-center text-gray-500 py-8">
          <div className="text-4xl mb-2">🔍</div>
          <p>Search for routes to see eco-friendly options</p>
        </div>
      </div>
    );
  }

  return (
    <div className="bg-white rounded-lg shadow-md p-4">
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-gray-800">
          🛤️ Available Routes ({routes.length})
        </h3>
        <div className="text-sm text-gray-600">
          Sorted by eco-friendliness
        </div>
      </div>
      
      <div className="space-y-3 max-h-96 overflow-y-auto routes-list">
        {routes.map((route, index) => {
          const isSelected = selectedRoute && selectedRoute.mode === route.mode;
          const ecoBadge = getEcoBadge(index);
          
          return (
            <div
              key={`${route.mode}-${index}`}
              onClick={() => onRouteSelect(route)}
              className={`p-4 rounded-lg border-2 cursor-pointer transition-all duration-200 hover:shadow-md ${
                isSelected 
                  ? 'border-eco-green bg-eco-light-green shadow-md' 
                  : getEcoColor(index)
              }`}
            >
              <div className="flex items-start justify-between">
                <div className="flex items-center space-x-3 flex-1">
                  <div className="text-2xl">
                    {getModeIcon(route.mode)}
                  </div>
                  
                  <div className="flex-1">
                    <div className="flex items-center space-x-2 mb-1">
                      <h4 className="font-semibold text-gray-800 capitalize">
                        {route.mode.replace('_', ' ')}
                      </h4>
                      <span className={`px-2 py-1 text-xs font-medium rounded-full ${ecoBadge.color}`}>
                        {ecoBadge.text}
                      </span>
                    </div>
                    
                    <div className="grid grid-cols-3 gap-4 text-sm text-gray-600">
                      <div>
                        <span className="font-medium">Distance:</span>
                        <br />
                        <span className="text-gray-800">{formatDistance(route.distance)} km</span>
                      </div>
                      <div>
                        <span className="font-medium">Duration:</span>
                        <br />
                        <span className="text-gray-800">{formatDuration(route.duration)} min</span>
                      </div>
                      <div>
                        <span className="font-medium">CO₂:</span>
                        <br />
                        <span className="text-gray-800">{formatCO2(route.co2_emissions)} kg</span>
                      </div>
                    </div>
                  </div>
                </div>
                
                <div className="flex flex-col items-end space-y-1">
                  {isSelected && (
                    <div className="text-eco-green">
                      <svg className="w-5 h-5" fill="currentColor" viewBox="0 0 20 20">
                        <path fillRule="evenodd" d="M16.707 5.293a1 1 0 010 1.414l-8 8a1 1 0 01-1.414 0l-4-4a1 1 0 011.414-1.414L8 12.586l7.293-7.293a1 1 0 011.414 0z" clipRule="evenodd" />
                      </svg>
                    </div>
                  )}
                  <div className="text-xs text-gray-500">
                    #{index + 1}
                  </div>
                </div>
              </div>
              
              {index === 0 && (
                <div className="mt-3 p-2 bg-eco-green bg-opacity-10 rounded-md">
                  <p className="text-xs text-eco-dark-green font-medium">
                    🌱 This is the most environmentally friendly option!
                  </p>
                </div>
              )}
            </div>
          );
        })}
      </div>
      
      <div className="mt-4 p-3 bg-gray-50 rounded-md">
        <p className="text-xs text-gray-600 text-center">
          💡 Routes are automatically sorted by CO₂ emissions (lowest first)
        </p>
      </div>
    </div>
  );
};

export default RoutesList;

