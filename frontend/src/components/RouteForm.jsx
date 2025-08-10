import React, { useState } from 'react';

const RouteForm = ({ onSearch, loading, error }) => {
  const [startLocation, setStartLocation] = useState('');
  const [endLocation, setEndLocation] = useState('');

  const handleSubmit = (e) => {
    e.preventDefault();
    if (startLocation.trim() && endLocation.trim()) {
      onSearch(startLocation.trim(), endLocation.trim());
    }
  };

  const handleExampleClick = (start, end) => {
    setStartLocation(start);
    setEndLocation(end);
  };

  return (
    <div className="bg-white rounded-lg shadow-md p-6 mb-6">
      <h2 className="text-2xl font-bold text-gray-800 mb-4">
        🌍 Find Your Eco-Friendly Route
      </h2>
      
      <form onSubmit={handleSubmit} className="space-y-4">
        <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
          <div>
            <label htmlFor="startLocation" className="block text-sm font-medium text-gray-700 mb-2">
              Start Location
            </label>
            <input
              type="text"
              id="startLocation"
              value={startLocation}
              onChange={(e) => setStartLocation(e.target.value)}
              placeholder="Enter start address or coordinates"
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-eco-green focus:border-transparent"
              disabled={loading}
              required
            />
          </div>
          
          <div>
            <label htmlFor="endLocation" className="block text-sm font-medium text-gray-700 mb-2">
              End Location
            </label>
            <input
              type="text"
              id="endLocation"
              value={endLocation}
              onChange={(e) => setEndLocation(e.target.value)}
              placeholder="Enter destination address or coordinates"
              className="w-full px-3 py-2 border border-gray-300 rounded-md focus:outline-none focus:ring-2 focus:ring-eco-green focus:border-transparent"
              disabled={loading}
              required
            />
          </div>
        </div>

        <div className="flex flex-col sm:flex-row gap-3">
          <button
            type="submit"
            disabled={loading || !startLocation.trim() || !endLocation.trim()}
            className="flex-1 bg-eco-green hover:bg-eco-dark-green disabled:bg-gray-400 text-white font-medium py-2 px-4 rounded-md transition-colors duration-200 flex items-center justify-center"
          >
            {loading ? (
              <>
                <svg className="animate-spin -ml-1 mr-3 h-5 w-5 text-white" xmlns="http://www.w3.org/2000/svg" fill="none" viewBox="0 0 24 24">
                  <circle className="opacity-25" cx="12" cy="12" r="10" stroke="currentColor" strokeWidth="4"></circle>
                  <path className="opacity-75" fill="currentColor" d="M4 12a8 8 0 018-8V0C5.373 0 0 5.373 0 12h4zm2 5.291A7.962 7.962 0 014 12H0c0 3.042 1.135 5.824 3 7.938l3-2.647z"></path>
                </svg>
                Finding Routes...
              </>
            ) : (
              'Find Eco-Friendly Routes'
            )}
          </button>
        </div>
      </form>

      {error && (
        <div className="mt-4 p-3 bg-red-100 border border-red-400 text-red-700 rounded-md">
          <p className="text-sm">{error}</p>
        </div>
      )}

      <div className="mt-6">
        <p className="text-sm text-gray-600 mb-3">Try these example routes:</p>
        <div className="flex flex-wrap gap-2">
          <button
            onClick={() => handleExampleClick('London', 'Paris')}
            className="px-3 py-1 text-xs bg-gray-100 hover:bg-gray-200 text-gray-700 rounded-md transition-colors"
          >
            London → Paris
          </button>
          <button
            onClick={() => handleExampleClick('New York', 'Boston')}
            className="px-3 py-1 text-xs bg-gray-100 hover:bg-gray-200 text-gray-700 rounded-md transition-colors"
          >
            New York → Boston
          </button>
          <button
            onClick={() => handleExampleClick('51.5074,-0.1278', '48.8566,2.3522')}
            className="px-3 py-1 text-xs bg-gray-100 hover:bg-gray-200 text-gray-700 rounded-md transition-colors"
          >
            London → Paris (Coords)
          </button>
        </div>
      </div>
    </div>
  );
};

export default RouteForm;

