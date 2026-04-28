# Load Optimization API

## Steps to Run

docker compose up --build

## Test Health Check

curl http://localhost:8080/healthz

## Test API Optimize

curl -X POST http://localhost:8080/api/v1/load-optimizer/optimize \
-H "Content-Type: application/json" \
-d @sample.json

### Test API for windows powershell

curl.exe -X POST http://localhost:8080/api/v1/load-optimizer/optimize \
-H "Content-Type: application/json" \
-d "@sample.json"
