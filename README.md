# Uber Clone API

A microservices-based ride-sharing platform API following clean architecture patterns with Go and React.

## Architecture

This project implements a distributed microservices architecture with the following services:

- **User Service** - User authentication, profile management, and address handling
- **Driver Service** - Driver registration, verification, and location tracking
- **Trip Service** - Trip management with state machine (requested → confirmed → arrived → started → completed)
- **Pricing Service** - Dynamic fare calculation based on distance, time, and vehicle type
- **Payment Service** - Transaction processing and wallet management
- **Notification Service** - OTP verification, push notifications, and email services
- **Map Service** - Geocoding, reverse geocoding, and route calculation
- **API Gateway** - Central routing and authentication layer

## Tech Stack

### Backend
- Go 1.24+
- Gin Framework
- PostgreSQL with pgx driver
- JWT Authentication
- Clean Architecture

### Frontend
- React 18+
- TypeScript
- Vite
- Neomorphic Design System

### Infrastructure
- Docker & Docker Compose
- Kubernetes
- AWS ECS
- Prometheus & Grafana
- GitHub Actions CI/CD

## Getting Started

### Prerequisites

- Go 1.24+
- Docker & Docker Compose
- Node.js 18+
- PostgreSQL 15+

### Local Development

```bash
# Clone the repository
git clone https://github.com/djamfikr7/uber-clone-api.git
cd uber-clone-api

# Start infrastructure
docker-compose up -d postgres redis

# Run user service
cd services/user-service
go run cmd/server/main.go
```

## Project Structure

```
├── services/
│   ├── user-service/        # User management
│   ├── driver-service/     # Driver management
│   ├── trip-service/       # Trip orchestration
│   ├── pricing-service/    # Fare calculation
│   ├── payment-service/    # Payment processing
│   ├── notification-service/ # Notifications
│   ├── map-service/        # Maps & routing
│   └── api-gateway/        # API Gateway
├── frontend/               # React frontend
├── infrastructure/        # K8s, AWS, monitoring
└── docs/                  # API documentation
```

## API Documentation

OpenAPI specification available at `docs/openapi.yaml`

## License

MIT License - see [LICENSE](LICENSE)
