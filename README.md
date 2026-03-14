# 🎓 IELTS Master Hub

A high-performance IELTS learning & testing platform built with a hybrid microservices architecture.

## Architecture

```
┌─────────────┐     HTTP     ┌──────────────┐   Redis Stream   ┌────────────────┐
│   Frontend  │ ──────────►  │ Backend-Main │ ───────────────► │ Backend-Worker │
│   (Nuxt 3)  │              │  (NestJS)    │                  │   (Golang)     │
└─────────────┘              └──────────────┘                  └────────────────┘
                                    │                                  │
                                    └──────────┐  ┌────────────────────┘
                                               ▼  ▼
                                          ┌──────────┐
                                          │ Supabase │
                                          │(Postgres)│
                                          └──────────┘
```

## Tech Stack

| Layer         | Technology                         |
| ------------- | ---------------------------------- |
| Frontend      | Nuxt 3, Vue 3, Tailwind CSS, Pinia |
| Backend API   | NestJS, Class-validator, ioredis   |
| Worker        | Go, go-redis, supabase-go          |
| Database/Auth | Supabase (PostgreSQL + Auth)       |
| Messaging     | Redis Streams                      |
| IPC           | gRPC                               |

## Prerequisites

- **Node.js** >= 18.x
- **Go** >= 1.21
- **Redis** >= 7.x (running on `localhost:6379`)
- **Supabase** account with project configured

## Getting Started

### 1. Frontend

```bash
cd frontend
cp .env.example .env        # Configure API URLs
npm install
npm run dev                  # http://localhost:5173
```

### 2. Backend-Main (NestJS)

```bash
cd backend-main
cp .env.example .env         # Configure Redis, Supabase
npm install
npm run start:dev            # http://localhost:8443
```

### 3. Backend-Worker (Go)

```bash
cd backend-worker
cp .env.example .env         # Configure Redis, Supabase
go mod download
go run cmd/worker/main.go
```

## Testing

```bash
# NestJS
cd backend-main && npm test

# Go Worker
cd backend-worker && go test ./...

# Frontend
cd frontend && npm test
```

## Project Structure

```
/ielts-master-hub
├── /frontend           # Nuxt 3 (Split-view Exam UI)
├── /backend-main       # NestJS (API Gateway, Auth)
├── /backend-worker     # Go (Scoring Engine)
├── /shared             # gRPC Proto files & Shared interfaces
└── README.md
```
