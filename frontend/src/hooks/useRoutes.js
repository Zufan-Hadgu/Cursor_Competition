import { useState, useCallback } from 'react';

const useRoutes = () => {
  const [routes, setRoutes] = useState([]);
  const [loading, setLoading] = useState(false);
  const [error, setError] = useState(null);
  const [selectedRoute, setSelectedRoute] = useState(null);

  const fetchRoutes = useCallback(async (startLocation, endLocation) => {
    setLoading(true);
    setError(null);
    setRoutes([]);
    setSelectedRoute(null);

    try {
      const response = await fetch('http://localhost:8080/api/routes', {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
        },
        body: JSON.stringify({
          start_location: startLocation,
          end_location: endLocation,
        }),
      });

      if (!response.ok) {
        throw new Error(`HTTP error! status: ${response.status}`);
      }

      const data = await response.json();
      
      if (data.routes && Array.isArray(data.routes)) {
        setRoutes(data.routes);
        // Select the most eco-friendly route by default
        if (data.routes.length > 0) {
          setSelectedRoute(data.routes[0]);
        }
      } else {
        throw new Error('Invalid response format');
      }
    } catch (err) {
      setError(err.message || 'Failed to fetch routes');
      console.error('Error fetching routes:', err);
    } finally {
      setLoading(false);
    }
  }, []);

  const selectRoute = useCallback((route) => {
    setSelectedRoute(route);
  }, []);

  const clearRoutes = useCallback(() => {
    setRoutes([]);
    setSelectedRoute(null);
    setError(null);
  }, []);

  return {
    routes,
    loading,
    error,
    selectedRoute,
    fetchRoutes,
    selectRoute,
    clearRoutes,
  };
};

export default useRoutes;

