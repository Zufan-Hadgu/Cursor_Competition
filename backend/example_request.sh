#!/bin/bash

# Example API requests for the Eco-Route Backend

echo "🌍 Testing Eco-Route Backend API"
echo "=================================="

# Health check
echo "1. Health Check:"
curl -X GET http://localhost:8080/health
echo -e "\n\n"

# Route planning example (London to Paris)
echo "2. Route Planning (London to Paris):"
curl -X POST http://localhost:8080/api/routes \
  -H "Content-Type: application/json" \
  -d '{
    "start_lat": 51.5074,
    "start_lng": -0.1278,
    "end_lat": 48.8566,
    "end_lng": 2.3522,
    "start_location": "London",
    "end_location": "Paris"
  }'
echo -e "\n\n"

# Route planning example (New York to Boston)
echo "3. Route Planning (New York to Boston):"
curl -X POST http://localhost:8080/api/routes \
  -H "Content-Type: application/json" \
  -d '{
    "start_lat": 40.7128,
    "start_lng": -74.0060,
    "end_lat": 42.3601,
    "end_lng": -71.0589,
    "start_location": "New York",
    "end_location": "Boston"
  }'
echo -e "\n\n"

echo "✅ API testing complete!"

