# Acendio

Acendio là một nền tảng **PaaS (Platform-as-a-Service)** mã nguồn mở, có thể **tự vận hành (self-hosted)**.  
Dự án hướng tới việc cung cấp trải nghiệm triển khai ứng dụng đơn giản tương tự Heroku hoặc Vercel, nhưng chạy hoàn toàn trên hạ tầng do bạn kiểm soát, tương tự Coolify.

## Tính năng chính

- **Git-to-Deployment**  
  Kết nối repository, hệ thống tự động build và triển khai ứng dụng.

- **Auto Buildpacks**  
  Tự động phát hiện ngôn ngữ (Node.js, Go, Python, PHP, …) và đóng gói thành Docker Image mà không cần viết Dockerfile.

- **Docker Orchestration**  
  Quản lý vòng đời container trực tiếp thông qua Docker SDK (Moby).

- **Log Streaming**  
  Theo dõi log build và runtime theo thời gian thực thông qua WebSocket.

- **Lightweight**  
  Được viết bằng Go, tiêu thụ ít tài nguyên hệ thống.

- **Self-hosted**  
  Toàn quyền kiểm soát dữ liệu và hạ tầng triển khai.

## Kiến trúc thư mục

Dự án tuân theo **Clean Architecture**:

```
acendio/
├── cmd/
│   └── server/
│       └── main.go                 # 🔌 Nơi lắp ghép các Module lại với nhau
│
├── internal/
│   ├── modules/                    # 📦 CÁC DOMAIN NGHIỆP VỤ (Tách biệt nhau)
│   │   ├── project/                    # Domain mới: quản lý project
│   │   │   ├── domain/
│   │   │   │   ├── project.go
│   │   │   │   └── params.go
│   │   │   ├── ports/
│   │   │   │   ├── repository.go
│   │   │   │   └── service.go
│   │   │   ├── service/
│   │   │   │   └── project_service.go
│   │   │   └── adapter/
│   │   │       ├── handler/
│   │   │       │   ├── http.go
│   │   │       │   └── router.go
│   │   │       └── repository/
│   │   │           ├── model.go
│   │   │           └── sqlite.go
│   │   │
│   │   ├── database/                   # Domain mới: DB resource + binding
│   │   │   ├── domain/
│   │   │   │   ├── resource.go         # byodb / managed
│   │   │   │   └── binding.go          # app <-> db binding
│   │   │   ├── ports/
│   │   │   │   ├── repository.go
│   │   │   │   ├── service.go
│   │   │   │   └── provisioner.go      # interface provision DB
│   │   │   ├── service/
│   │   │   │   └── database_service.go
│   │   │   └── adapter/
│   │   │       ├── handler/
│   │   │       │   ├── http.go
│   │   │       │   └── router.go
│   │   │       ├── repository/
│   │   │       │   ├── model.go
│   │   │       │   └── sqlite.go
│   │   │       └── provisioner/
│   │   │           └── docker_postgres.go   # phase sau
│   │   │
│   │   ├── app/                    # 👉 Domain 1: Quản lý Ứng dụng (CRUD, Env Vars)
│   │   │   ├── domain/             # Entity: App, EnvVar
│   │   │   ├── ports/              # Interfaces: AppRepository, AppService
│   │   │   ├── service/            # Logic: CreateApp, UpdateEnv
│   │   │   └── adapter/            # Repo Impl (SQL), HTTP Handler
│   │   │
│   │   ├── build/                  # 👉 Domain 2: Quản lý Build (Source -> Image)
│   │   │   ├── domain/             # Entity: BuildJob, BuildLog
│   │   │   ├── ports/              # Interfaces: Builder (CNB/Docker), BuildRepo
│   │   │   ├── service/            # Logic: TriggerBuild, CancelBuild
│   │   │   └── adapter/            # CNB Adapter, Dockerfile Adapter
│   │   │
│   │   ├── deployment/             # 👉 Domain 3: Runtime (Container Management)
│   │   │   ├── domain/             # Entity: Deployment, Replica
│   │   │   ├── ports/              # Interfaces: ContainerRuntime (Docker/K8s)
│   │   │   ├── service/            # Logic: DeployImage, Rollback, Scale
│   │   │   └── adapter/            # Docker Client Adapter
│   │   │
│   │   └── routing/                # 👉 Domain 4: Traffic & Domains
│   │       ├── domain/             # Entity: Route, Domain, Certificate
│   │       ├── ports/              # Interfaces: ProxyConfigurator
│   │       └── adapter/            # Traefik Adapter
│   │
│   └── infrastructure/             # 🏗 HẠ TẦNG CHUNG (Dùng chung cho các module)
│       ├── database/               # Kết nối GORM/SQLite chung
│       ├── docker/                 # Khởi tạo Docker Client chung
│       └── eventbus/               # (Option) Để các module giao tiếp qua Event
│
├── pkg/                            # 🛠 Shared Kernel (Các thứ dùng chung cấp thấp)
│   ├── logger/
│   └── apperrors/                  # Các lỗi chuẩn (ErrNotFound, ErrValidation)
│
├── go.mod
└── go.sum
```


## Công nghệ sử dụng

- **Ngôn ngữ:** Go (Golang)  
- **Container Engine:** Docker SDK (Moby)  
- **Build Engine:** Cloud Native Buildpacks  
- **Cơ sở dữ liệu:** SQLite (mặc định) hoặc PostgreSQL  
- **Web Framework:** Gin Gonic hoặc Echo  

## Hướng dẫn cài đặt nhanh

### Yêu cầu hệ thống

- Go 1.21 trở lên  
- Docker Engine đã được cài đặt và đang chạy  
- Git  

### Các bước cài đặt

1. Clone repository:

```
git clone https://github.com/huyvnnb/acendio
cd acendio
```

2. Cài đặt dependencies:

```
go mod tidy
```

3. Thiết lập môi trường:  
Tạo file `.env` (nếu có file mẫu) và cấu hình các biến môi trường cần thiết.

4. Chạy ứng dụng:

```
go run cmd/server/main.go
```

## Swagger API Docs

Sau khi chạy server, mở Swagger UI tại:

```
http://localhost:8080/swagger/index.html
```

Nếu thay đổi endpoint hoặc request/response model, regenerate docs bằng lệnh:

```
swag init --generalInfo cmd/server/main.go --output docs --parseDependency --parseInternal
```