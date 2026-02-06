#!/bin/bash
## Docker compose image/container must be up and running

echo "Running backend server tests!"

## Testing endpoints

curl http://localhost:8080/health

curl -X POST http://localhost:8080/api/food \
    -H "Content-Type: application/json" \
    -d '{"item": "Milkshakes"}'  

curl -X POST http://localhost:8080/api/food \
    -H "Content-Type: application/json" \
    -d '{"item": "Burgers"}'

echo "Testing complete!"