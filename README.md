DEMO # FluxGate — High-Throughput Distributed API Gateway & Rate Limiter

A low-latency reverse proxy, atomic Redis Lua rate limiter, and circuit breaker built in **Go**, featuring real-time rule synchronization via **Firebase Firestore**.

## Architecture
- **Reverse Proxy & Load Balancer (`main.go`)**: Round-Robin traffic distribution across backend nodes (`:8081`, `:8082`) using lock-free atomic counters.
- **Distributed Rate Limiter (`limiter.go`)**: Fixed-window rate limiting using atomic **Redis Lua scripts** (`INCR` + `EXPIRE`) to prevent race conditions under concurrent load.
- **Circuit Breaker**: Automatic failover after 5 consecutive backend failures with a 15-second half-open recovery window.
- **Real-Time Control Plane Sync (`firebase_sync.go`)**: Live Firestore snapshot listeners update API keys and rate limits in memory with zero downtime.

## Benchmark Results (Vegeta Load Test)
Tested at **2,000 requests/sec** for 5 seconds (**10,000 total requests**):
- **Mean Latency**: `101.52 µs` (~0.10 ms)
- **p99 Latency**: `700.12 µs` (**0.70 ms**)
- **Rate Limiter Enforcement**: `200 OK` (10 allowed) | `429 Too Many Requests` (9,990 blocked)

## Quick Start
1. Place your Firebase Admin SDK key at `serviceAccountKey.json`.
2. Run `./start.ps1` to launch Redis, both upstream servers, and the FluxGate proxy on `:8000`.



https://fluxgate-brand-refresh.lovable.app
