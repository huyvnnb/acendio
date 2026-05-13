# Acendio Backend API Guide

## Muc tieu
- Mo ta nghiep vu backend (manual-first) de frontend giao tiep dung luong.
- Huong dan thiet ke UI theo phong cach GitHub (sach, toi gian, khong mau me).
- De xuat cong nghe frontend phu hop, tuong thich backend.

## Tong quan nghiep vu (manual-first)
Flow chuan:
1) Tao project
2) Tao app (set repo + env)
3) Tao database (managed hoac external)
4) Trigger build
5) Apply deployment (tao workload)
6) Reconcile deployment (tao containers)
7) Apply ingress
8) Sync ingress (cap nhat route)
9) Truy cap app qua nip.io

Luu y:
- Neu `ACENDIO_AUTO_TRIGGER=false` (mac dinh), cac buoc Reconcile/Sync phai goi tay.
- DB injection tu dong neu app co env `ACENDIO_DB_ID` hoac `ACENDIO_DB_NAME`.

## Base URL
- API: `/api/v1`
- Health: `/health`, `/ready`
- Swagger: `/swagger/index.html`

## Project
### Tao project
- `POST /api/v1/projects`
- Body:
```json
{
  "name": "my-project",
  "description": "demo"
}
```

### Lay danh sach project
- `GET /api/v1/projects?page=1&page_size=10`

### Lay project theo ID
- `GET /api/v1/projects/{projectID}`

### Cap nhat project
- `PUT /api/v1/projects/{projectID}`
- Body:
```json
{
  "name": "new-name",
  "description": "updated"
}
```

### Xoa project
- `DELETE /api/v1/projects/{projectID}`

## App
### Tao app
- `POST /api/v1/apps`
- Body:
```json
{
  "project_id": "proj-1",
  "name": "my-app",
  "repo_url": "https://github.com/user/repo.git",
  "branch": "main",
  "build_method": "cnb",
  "replicas": 1,
  "port": 8080,
  "env_vars": {
    "ACENDIO_DB_NAME": "mydb"
  }
}
```

### Lay app theo ID
- `GET /api/v1/apps/{id}?project_id=proj-1`

### Danh sach app theo project
- `GET /api/v1/apps?project_id=proj-1&page=1&page_size=10`

### Cap nhat spec app
- `PATCH /api/v1/apps/{id}/spec?project_id=proj-1`
- Body:
```json
{
  "repo_url": "https://github.com/user/repo.git",
  "branch": "main",
  "build_method": "cnb",
  "replicas": 2,
  "port": 8080,
  "env_vars": {
    "ACENDIO_DB_ID": "db-uuid"
  }
}
```

### Xoa app
- `DELETE /api/v1/apps/{id}?project_id=proj-1`

## Database
### Tao database
- `POST /api/v1/databases`
- Body (managed):
```json
{
  "project_id": "proj-1",
  "name": "mydb",
  "engine": "postgres",
  "version": "16",
  "managed": {
    "database_name": "appdb",
    "username": "app",
    "password": "secret",
    "cpu": 1,
    "memory": 512,
    "storage_size": 1024
  }
}
```
- Body (external):
```json
{
  "project_id": "proj-1",
  "name": "external-db",
  "engine": "postgres",
  "version": "16",
  "external": {
    "host": "10.0.0.10",
    "port": 5432,
    "username": "app",
    "password": "secret"
  }
}
```

### List database theo project
- `GET /api/v1/databases?project_id=proj-1`

### Lay database theo ID
- `GET /api/v1/databases/{id}?project_id=proj-1`

### Cap nhat database
- `PATCH /api/v1/databases/{id}?project_id=proj-1`

### Xoa database
- `DELETE /api/v1/databases/{id}?project_id=proj-1`

### Reconcile database (manual)
- `POST /api/v1/databases/reconcile`

## Build
### Trigger build
- `POST /api/v1/release/{appID}`
- Body:
```json
{
  "git_commit": "latest",
  "git_branch": "main",
  "builder": "gcr.io/buildpacks/builder:latest"
}
```

### Lay release theo ID
- `GET /api/v1/release/{releaseID}`

### Lay release moi nhat theo app
- `GET /api/v1/release/latest/{appID}`

## Deployment
### Apply deployment
- `POST /api/v1/deploy/apply`
- Body:
```json
{
  "app_id": "app-1",
  "release_id": "rel-1"
}
```

### Scale
- `POST /api/v1/deploy/scale`
- Body:
```json
{
  "app_id": "app-1",
  "replicas": 2
}
```

### Reconcile (manual)
- `POST /api/v1/deploy/{appID}/reconcile`

### Status
- `GET /api/v1/deploy/{appID}/status`

## Routing (Ingress)
### Apply ingress
- `POST /api/v1/ingress/{appID}`
- Body:
```json
{
  "domains": ["myapp"],
  "target_port": 8080
}
```

### Sync ingress (manual)
- `POST /api/v1/ingress/{appID}/sync`

### Lay ingress
- `GET /api/v1/ingress/{appID}`

### Xoa ingress
- `DELETE /api/v1/ingress/{appID}`

## DB Injection vao container app
Backend se inject cac env sau vao container app khi deploy (neu tim thay DB lien quan):
- `DB_ENGINE`
- `DB_ID`
- `DB_HOST`
- `DB_PORT`
- `DB_USER`
- `DB_PASSWORD`
- `DB_NAME`

Xac dinh DB:
- Uu tien `ACENDIO_DB_ID` hoac `ACENDIO_DB_NAME` trong `env_vars` cua app.
- Neu khong co, va project chi co 1 DB, se dung DB do.

## Huong dan frontend tuong thich backend
### Cong nghe de xuat
- Framework: React + Vite (TypeScript)
- HTTP client: fetch (native) hoac axios
- State/data: TanStack Query (react-query)
- UI: Tailwind CSS + Headless UI (neu can) hoac CSS module + design tokens
- Icons: Heroicons (toan bo icon 1 tone)

### Thiet ke giao dien (phong cach GitHub)
- Nen trang: trang/ghi nhe (#f6f8fa)
- Mau chu: den nhat, dam net (#24292f)
- Mau nhan: xanh nhat (#0969da) va xam (#6e7781)
- Border nhe, goc 6-8px, shadow rat nhe
- Tranh gradient, tranh mau neon
- Typo goi nho: font system ("-apple-system", "Segoe UI", "Roboto", "Helvetica", "Arial")

### Cau truc man hinh
1) Projects
- List project + create project

2) Project Detail
- Tabs: Apps / Databases / Deployments / Routing

3) Apps
- Form tao app, chon repo, branch, build method
- Section env vars (co input `ACENDIO_DB_ID`/`ACENDIO_DB_NAME`)
- Actions: Build, Deploy Apply, Reconcile

4) Databases
- Tao DB (managed/external)
- Button Reconcile DB

5) Deployments
- Show status, replicas, release
- Button Scale, Reconcile

6) Routing
- Apply ingress, Sync ingress
- Hien domain dau ra (nip.io)

### Luu y UI voi manual-first
- Nut "Reconcile" va "Sync" bat buoc hien ro neu auto trigger OFF.
- Hien trang thai Build/Release/Deploy neu co.

## Mo rong (sau MVP)
- Auth + role
- Auto trigger pipeline
- Logs UI
- Metrics, health checks
