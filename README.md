# Optimal Truck Load Planner

## Problem Statement

Our logistics platform matches shippers with carriers. When a shipper creates a load (shipment), carriers bid on it.

A truck has limited weight capacity (e.g., 44,000 lbs) and volume capacity (e.g., 3,000 cubic feet) and can carry multiple compatible orders on the same route (multi-stop milk-run or LTL consolidation).

You need to build the core service that, given a truck and a list of available orders, returns the optimal combination of orders that:

- Maximizes revenue (sum of `order.payout_to_carrier`)
- Respects truck weight and volume limits
- All orders must be compatible:
  - Same origin → destination cities (or at least same headhaul lane)
  - Pickup and delivery windows must not conflict (we simplify: pickup date ≤ delivery date for all, and no overlapping time conflicts for now)

---

## Requirements

Implement one REST API (stateless, in-memory only).

### Endpoint

```
POST /api/v1/load-optimizer/optimize
```

Receives the JSON request below and returns the optimal combination of orders that maximizes `payout_to_carrier` while respecting:

- Weight
- Volume
- Hazmat
- Route
- Time-window constraints

---

## Input

```json
{
  "truck": {
    "id": "truck-123",
    "max_weight_lbs": 44000,
    "max_volume_cuft": 3000
  },
  "orders": [
    {
      "id": "ord-001",
      "payout_cents": 250000,
      "weight_lbs": 18000,
      "volume_cuft": 1200,
      "origin": "Los Angeles, CA",
      "destination": "Dallas, TX",
      "pickup_date": "2025-12-05",
      "delivery_date": "2025-12-09",
      "is_hazmat": false
    },
    {
      "id": "ord-002",
      "payout_cents": 180000,
      "weight_lbs": 12000,
      "volume_cuft": 900,
      "origin": "Los Angeles, CA",
      "destination": "Dallas, TX",
      "pickup_date": "2025-12-04",
      "delivery_date": "2025-12-10",
      "is_hazmat": false
    },
    {
      "id": "ord-003",
      "payout_cents": 320000,
      "weight_lbs": 30000,
      "volume_cuft": 1800,
      "origin": "Los Angeles, CA",
      "destination": "Dallas, TX",
      "pickup_date": "2025-12-06",
      "delivery_date": "2025-12-08",
      "is_hazmat": true
    }
  ]
}
```

> Up to 20 orders will be provided in the real test.

---

## Expected Output

```json
{
  "truck_id": "truck-123",
  "selected_order_ids": [
    "ord-001",
    "ord-002"
  ],
  "total_payout_cents": 430000,
  "total_weight_lbs": 30000,
  "total_volume_cuft": 2100,
  "utilization_weight_percent": 68.18,
  "utilization_volume_percent": 70.0
}
```

---

## Requirements (What We Evaluate)

### 1. Correctness

- Must never exceed weight/volume limits.
- Must respect hazmat and route compatibility.

### 2. Performance

- Must finish under **2 seconds** even with **20–22 orders**.
- `2^22 = 4M` states is acceptable with DP + bitmask.

### 3. Code Quality

- Clean
- Testable
- Well-named
- SOLID principles

### 4. Real-world Thinking

- Handle edge cases (empty orders, no feasible combination, etc.)
- Use 64-bit integers for money (cents) — no float
- Thread-safety not required but bonus if you mention caching/memoization strategy

### 5. Bonus Points

Mention or implement any of:

- Dynamic Programming with bitmask (classic solution for `n ≤ 22`)
- Recursive backtracking with pruning
- Return all Pareto-optimal solutions (max revenue vs max utilization)
- Configurable weights (e.g., prefer utilization over pure revenue)

---

## Tech Constraints & Rules

- You may use any of these stacks:
  - Java/Kotlin (Spring Boot, Micronaut, Quarkus)
  - Go
  - Node.js/TypeScript (NestJS/Fastify/Express)
  - Python (FastAPI)
  - C# (.NET 8)

- The service must be completely stateless.
  - **No database allowed** (PostgreSQL, MySQL, SQLite, MongoDB, etc.)

- In-memory caching (Caffeine, Guava, Redis, simple Map, etc.) is allowed and encouraged.

- Must run inside Docker.

- Must listen on **port 8080**.

- Must return correct HTTP status codes:
  - `200` Success
  - `400` Invalid input
  - `413` Payload too large
  - etc.

- Money must be handled only in integer cents.

---

## What We Will Evaluate

1. Correctness on hidden test cases
   - n = 22 orders
   - Hazmat isolation
   - Time-window conflicts

2. Performance
   - Under **800 ms** on the judge machine for n = 22

3. API design

4. Validation

5. Error handling

6. Code structure & readability

7. Dockerfile quality

8. README clarity

---

## How to Submit

Create a **public GitHub repository** and share the GitHub link.

Your repository must contain:

- Complete source code
- Dockerfile (multi-stage preferred)
- docker-compose.yml that starts only your service
- README.md

---

# SmartLoad Optimization API

## How to Run

```bash
git clone <your-repo>

cd <folder>

docker compose up --build
```

Service will be available at:

```
http://localhost:8080
```

### Health Check

```bash
curl http://localhost:8080/actuator/health
```

or

```bash
curl http://localhost:8080/healthz
```

(for Go/Node implementations)

---

## Example Request

```bash
curl -X POST http://localhost:8080/api/v1/load-optimizer/optimize \
-H "Content-Type: application/json" \
-d @sample-request.json
```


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
