Cascade Ranker Service (Golang)
A simplified gRPC-based cascade ranking service with configurable scoring, observability, and Docker
support.
Table of Contents
1. Prerequisites
2. Clone Repository
3. Install Dependencies
4. Configuration
5. Generate gRPC Code
6. Build & Run Server
7. Testing
8. Docker Setup
9. Postman / gRPC Request Example
10. Observability
11. Cleanup
12. Optional AWS Stretch Goals
13. Checklist Summary
1. Prerequisites
Install the following on your system:
- Go >= 1.24
- Docker & Docker Compose
- Protocol Buffers (protoc)
- GNU Make (optional but recommended)
- Postman (for gRPC testing)
Verify installations:
go version
docker --version
docker-compose --version
protoc --version
make --version
2. Clone Repository
git clone https://github.com/<your-username>/CascadeRankerService.git
cd CascadeRankerService
3. Install Dependencies
go mod tidy
Dependencies include:
- go.uber.org/zap (logging)
- github.com/prometheus/client_golang (metrics)
- github.com/stretchr/testify (testing)
  google.golang.org/grpc (gRPC)
1. Configuration
YAML (default) - config/config.yaml:
alpha: 1.0
beta: 0.0
coeffs:
 feature1: 1.0
 feature2: 0.5
Environment Variables (optional):
export RANKER_ALPHA=1.0
export RANKER_BETA=0.0
export RANKER_COEFFS='{"feature1":1.0,"feature2":0.5}'
1. Generate gRPC Code
make proto
1. Build & Run Server
Build:
make build
Binary will be available at bin/server.
Run:
make run
- gRPC server → localhost:50051
- Prometheus metrics → localhost:2112/metrics
1. Testing
Unit Tests:
make test
Integration Test:
1. Ensure server is running (make run)
2. Run:
go test ./test -run TestSearchIntegration
1. Docker Setup
Build Docker Image:
make docker-build
Run Docker Compose:
make docker-run
Services:
- ranker: gRPC port 50051, metrics 2112
- prometheus: port 9090
1. Postman / gRPC Request Example
Steps:
1. Open Postman → New → gRPC Request
2. Set gRPC URL: localhost:50051
3. Import proto file (proto/ranker.proto)
4. Choose Service: ranker.Ranker
5. Select Method: Search
Request Body:
{
 "params": {
 "alpha": 1.0,
 "beta": 0.0,
 "coeffs": { "feature1": 1.0 }
 },
 "candidates": [
 { "id": "c1", "features": { "feature1": 2.0 } },
 { "id": "c2", "features": { "feature1": 1.0 } }
 ],
 "top_k": 1
}
Expected Response:
{
 "candidates": [
 { "id": "c1", "score": 0.8808 }
 ]
}
1.  Observability
- Logs: Structured Zap logs
- Metrics (Prometheus /metrics):
 - grpc_requests_total
 - grpc_request_latency_seconds
1.  Cleanup
Stop Docker Compose:
docker-compose down
Remove Docker image (optional):
docker rmi cascade-ranker:latest
1.  Optional AWS Stretch Goals
- ECS Fargate / EC2 deployment
- Async ingestion via SQS
- Persist coefficients in DynamoDB
- CI/CD pipeline
(Not implemented in this version)
1.   Checklist Summary
2. Clone repository 
3. Install Go, Docker, protoc, Make, Postman 
4. Install Go dependencies 
5. Configure YAML / env variables 
6. Generate gRPC code 
7. Build Go binary 
8. Run server locally 
9. Run unit & integration tests 
10. Build Docker image 
11. Run Docker Compose with Prometheus 
12. Test gRPC API request in Postman 
13. Observe logs & metrics 
14. Optional AWS goals noted 