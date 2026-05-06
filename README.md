# Acendio

Acendio is an **open-source PaaS (Platform-as-a-Service)** platform with **self-hosted** capabilities.  
The project aims to provide a simple application deployment experience similar to Heroku or Vercel, but running entirely on infrastructure you control, comparable to Coolify.

## Key Features

- **Git-to-Deployment**  
  Connect your repository and the system automatically builds and deploys your application.

- **Auto Buildpacks**  
  Automatically detect programming language (Node.js, Go, Python, PHP, etc.) and package as Docker Image without needing to write a Dockerfile.

- **Docker Orchestration**  
  Manage container lifecycle directly through Docker SDK (Moby).

- **Real-time Log Streaming**  
  Monitor build and runtime logs in real-time through WebSocket connections.

- **Lightweight**  
  Written in Go with minimal system resource consumption.

- **Self-hosted**  
  Full control over your data and deployment infrastructure.

## Project Architecture

The project follows **Clean Architecture** with **Hexagonal Architecture** per module:

```
acendio/
├── cmd/
│   └── server/
│       └── main.go                         # 🔌 Module assembly and wiring
│
├── internal/
│   ├── modules/                            # 📦 BUSINESS DOMAINS (Decoupled)
│   │   │
│   │   ├── app/                            # Domain: Application Management
│   │   │   ├── adapter/
│   │   │   │   ├── handler/                # HTTP handlers
│   │   │   │   │   ├── http.go
│   │   │   │   │   └── router.go
│   │   │   │   └── repository/             # Database adapters
│   │   │   │       ├── model.go
│   │   │   │       └── sqlite.go
│   │   │   ├── domain/                     # Business entities & rules
│   │   │   │   ├── app.go
│   │   │   │   └── entity.go
│   │   │   ├── ports/                      # Interface contracts
│   │   │   │   ├── repository.go
│   │   │   │   └── service.go
│   │   │   └── service/                    # Business logic
│   │   │       └── app_service.go
│   │   │
│   │   ├── build/                          # Domain: Build Management (Source → Image)
│   │   │   ├── adapter/
│   │   │   │   ├── handler/
│   │   │   │   ├── repository/
│   │   │   │   ├── builder/                # CNB integration
│   │   │   │   └── git/                    # Git repository operations
│   │   │   ├── domain/
│   │   │   │   ├── release.go
│   │   │   │   └── params.go
│   │   │   ├── ports/
│   │   │   └── service/
│   │   │       └── release_service.go
│   │   │
│   │   ├── database/                       # Domain: Database Resources & Bindings
│   │   │   ├── adapter/
│   │   │   │   ├── http/                   # HTTP handlers
│   │   │   │   ├── repository/             # Database adapters
│   │   │   │   └── driver/                 # Database provisioning (Docker)
│   │   │   ├── domain/
│   │   │   │   ├── database.go
│   │   │   │   ├── params.go
│   │   │   │   └── errors.go
│   │   │   ├── ports/
│   │   │   ├── service/
│   │   │   │   └── database_service.go
│   │   │   └── controller/                 # Reconciliation logic
│   │   │       └── controller.go
│   │   │
│   │   ├── deployment/                     # Domain: Runtime (Container Management)
│   │   │   ├── adapter/
│   │   │   │   ├── handler/
│   │   │   │   ├── repository/
│   │   │   │   └── driver/
│   │   │   ├── domain/
│   │   │   │   ├── workload.go
│   │   │   │   └── reconciler.go
│   │   │   ├── ports/
│   │   │   └── service/
│   │   │       ├── deploy_service.go
│   │   │       └── reconciler.go
│   │   │
│   │   ├── project/                        # Domain: Project Management
│   │   │   ├── adapter/
│   │   │   │   ├── handler/
│   │   │   │   └── repository/
│   │   │   ├── domain/
│   │   │   │   ├── project.go
│   │   │   │   └── params.go
│   │   │   ├── ports/
│   │   │   └── service/
│   │   │       └── project_service.go
│   │   │
│   │   ├── routing/                        # Domain: Traffic & Ingress
│   │   │   ├── adapter/
│   │   │   │   ├── http/                   # HTTP handlers
│   │   │   │   ├── repository/
│   │   │   │   └── traefik/                # Traefik proxy integration
│   │   │   ├── domain/
│   │   │   │   └── ingress.go
│   │   │   ├── ports/
│   │   │   └── service/
│   │   │       └── routing_service.go
│   │   │
│   │   └── shared/                         # Shared utilities & types
│   │       ├── controller/
│   │       ├── domain/
│   │       └── ports/
│   │
│   └── infrastructure/                     # 🏗 SHARED INFRASTRUCTURE
│       └── server/
│           └── router.go                   # Central route registration
│
├── pkg/                                    # 🛠 SHARED KERNEL (Low-level utilities)
│   └── util/
│       └── pagination.go
│
├── docs/                                   # 📚 Swagger/OpenAPI documentation
│   ├── docs.go
│   ├── swagger.json
│   └── swagger.yaml
│
├── traefik-configs/                        # Configuration files
│
├── docker-compose.yml                      # Docker Compose setup
├── Dockerfile                              # Container image definition
├── go.mod
└── go.sum
```

### Architecture Principles

Each module follows a consistent layered structure:

- **Domain Layer**: Business entities, validation rules, and domain errors
- **Ports Layer**: Service and repository interfaces (contracts)
- **Service Layer**: Business logic orchestration, cross-module coordination
- **Adapter Layer**: 
  - `handler/`: HTTP endpoints and request/response mapping
  - `repository/`: Data persistence (SQLite, PostgreSQL)
  - Other adapters: Git operations, Docker integration, Traefik configuration


## Technology Stack

- **Language:** Go (Golang) 1.21+
- **Container Engine:** Docker SDK (Moby)
- **Build Engine:** Cloud Native Buildpacks (CNB)
- **Database:** SQLite (default) or PostgreSQL
- **Web Framework:** Gin Gonic
- **API Documentation:** Swagger/OpenAPI
- **Source Control Integration:** Git  

## Quick Start Guide

### System Requirements

- Go 1.21 or higher
- Docker Engine installed and running
- Git

### Installation Steps

1. Clone the repository:

```bash
git clone https://github.com/huyvnnb/acendio
cd acendio
```

2. Install dependencies:

```bash
go mod tidy
```

3. Set up environment (optional):  
Create an `.env` file and configure environment variables if needed. You can check the existing configuration in docker-compose.yml as reference.

4. Run the application:

```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080` by default.

### Docker Compose (Recommended for local development)

```bash
docker-compose up -d
```

This will start:
- Acendio server on port 8080
- SQLite database (in-container)
- Traefik reverse proxy on port 80

## API Documentation

After starting the server, access the Swagger UI at:

```
http://localhost:8080/swagger/index.html
```

If you modify endpoints or request/response models, regenerate the documentation:

```bash
swag init --generalInfo cmd/server/main.go --output docs --parseDependency --parseInternal
```

## Project Structure Overview

### Module Organization

Each module (`app`, `build`, `database`, `deployment`, `project`, `routing`) follows hexagonal architecture:

| Layer | Responsibility |
|-------|----------------|
| **Domain** | Core business entities, validation rules, domain-specific errors |
| **Ports** | Interface contracts (repository, service interfaces) |
| **Service** | Business logic, orchestration, inter-module coordination |
| **Adapter** | External integrations (HTTP handlers, databases, APIs) |

### Key Modules

- **project**: Project management (CRUD operations, grouping)
- **app**: Application definitions and lifecycle management
- **build**: CI/CD pipeline, buildpack detection, image building
- **deployment**: Runtime orchestration, container management, scaling
- **database**: Database resource provisioning and binding
- **routing**: Ingress configuration, traffic routing via Traefik

## Development Guidelines

### Code Style

- Follow the [Project Module](internal/modules/project) as the architectural reference
- Use consistent error handling patterns across modules
- Place DTOs in `ports/` for interface clarity
- Validate at domain layer, not in HTTP handlers

### Testing

- Write unit tests for domain logic
- Use test fixtures and interfaces for mocking
- Maintain test coverage for critical paths

### Contributing

Before submitting a PR:
1. Ensure all tests pass: `go test ./...`
2. Run code formatter: `go fmt ./...`
3. Update Swagger docs if you add/modify endpoints
4. Follow the established module structure

## License

This project is licensed under the **MIT License** - see the [LICENSE](LICENSE) file for details.

MIT License allows you to:
- ✅ Use the software for any purpose
- ✅ Copy, modify, and distribute the software
- ✅ Include the software in proprietary applications

With the condition that:
- ⚠️ The license and copyright notice must be included in all copies or substantial portions of the software

For more information, visit https://opensource.org/licenses/MIT