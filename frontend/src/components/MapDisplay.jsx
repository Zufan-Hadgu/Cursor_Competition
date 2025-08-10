import React, { useEffect, useRef } from 'react';
import L from 'leaflet';

// Fix for default markers in React Leaflet
delete L.Icon.Default.prototype._getIconUrl;
L.Icon.Default.mergeOptions({
  iconRetinaUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.7.1/images/marker-icon-2x.png',
  iconUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.7.1/images/marker-icon.png',
  shadowUrl: 'https://cdnjs.cloudflare.com/ajax/libs/leaflet/1.7.1/images/marker-shadow.png',
});

const MapDisplay = ({ selectedRoute }) => {
  const mapRef = useRef(null);
  const mapInstanceRef = useRef(null);
  const routeLayerRef = useRef(null);

  useEffect(() => {
    if (!mapInstanceRef.current && mapRef.current) {
      // Initialize map
      mapInstanceRef.current = L.map(mapRef.current).setView([51.505, -0.09], 13);
      
      // Add OpenStreetMap tiles
      L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
        attribution: '© OpenStreetMap contributors'
      }).addTo(mapInstanceRef.current);
    }

    return () => {
      if (mapInstanceRef.current) {
        mapInstanceRef.current.remove();
        mapInstanceRef.current = null;
      }
    };
  }, []);

  useEffect(() => {
    if (!mapInstanceRef.current || !selectedRoute) return;

    // Clear previous route
    if (routeLayerRef.current) {
      mapInstanceRef.current.removeLayer(routeLayerRef.current);
    }

    // Create route layer
    const routeLayer = L.layerGroup();
    
    if (selectedRoute.coordinates && selectedRoute.coordinates.length > 0) {
      // Create polyline for the route
      const routePolyline = L.polyline(selectedRoute.coordinates, {
        color: '#10b981',
        weight: 4,
        opacity: 0.8
      });
      routeLayer.addLayer(routePolyline);

      // Add start marker
      if (selectedRoute.coordinates[0]) {
        const startMarker = L.marker(selectedRoute.coordinates[0], {
          icon: L.divIcon({
            className: 'custom-div-icon',
            html: '<div style="background-color: #10b981; width: 20px; height: 20px; border-radius: 50%; border: 3px solid white; box-shadow: 0 2px 4px rgba(0,0,0,0.3);"></div>',
            iconSize: [20, 20],
            iconAnchor: [10, 10]
          })
        }).bindPopup('Start');
        routeLayer.addLayer(startMarker);
      }

      // Add end marker
      if (selectedRoute.coordinates[selectedRoute.coordinates.length - 1]) {
        const endMarker = L.marker(selectedRoute.coordinates[selectedRoute.coordinates.length - 1], {
          icon: L.divIcon({
            className: 'custom-div-icon',
            html: '<div style="background-color: #ef4444; width: 20px; height: 20px; border-radius: 50%; border: 3px solid white; box-shadow: 0 2px 4px rgba(0,0,0,0.3);"></div>',
            iconSize: [20, 20],
            iconAnchor: [10, 10]
          })
        }).bindPopup('Destination');
        routeLayer.addLayer(endMarker);
      }

      // Fit map to route bounds
      const bounds = L.latLngBounds(selectedRoute.coordinates);
      mapInstanceRef.current.fitBounds(bounds, { padding: [20, 20] });
    }

    routeLayerRef.current = routeLayer;
    routeLayer.addTo(mapInstanceRef.current);

  }, [selectedRoute]);

  return (
    <div className="bg-white rounded-lg shadow-md p-4">
      <div className="flex items-center justify-between mb-4">
        <h3 className="text-lg font-semibold text-gray-800">
          🗺️ Route Map
        </h3>
        {selectedRoute && (
          <div className="text-sm text-gray-600">
            {selectedRoute.mode} • {selectedRoute.distance}km • {selectedRoute.duration}min
          </div>
        )}
      </div>
      
      <div 
        ref={mapRef} 
        className="h-96 w-full rounded-lg overflow-hidden border border-gray-200"
        style={{ minHeight: '400px' }}
      >
        {!selectedRoute && (
          <div className="h-full flex items-center justify-center bg-gray-50 text-gray-500">
            <div className="text-center">
              <div className="text-4xl mb-2">🗺️</div>
              <p>Select a route to view on map</p>
            </div>
          </div>
        )}
      </div>
    </div>
  );
};

export default MapDisplay;

