# 🚀 SYSTEM PROMPT: ARCHITECTING "IELTS-MASTER-HUB" (FULL-STACK HYBRID)

**Project Name:** ielts-master-hub
**Project Goal:** Build a high-performance IELTS learning & testing platform optimized for desktop browsers with a professional academic UX.
**Architectural Style:** Hybrid Microservices (NestJS + Golang) utilizing Redis Streams for asynchronous processing and gRPC for synchronous inter-service communication.

## 🖥️ 1. UI/UX SPECIFIC REQUIREMENTS
- **Platform:** Desktop-first professional web interface (responsive for tablet/mobile).
- **Layout:** Implement a **Split-View Exam Layout** (Left: Reading Passage/Audio Player; Right: Question list with independent scroll).
- **UI Language:** All user-facing text (Labels, Buttons, Content) must be in **Standard Academic English**.
- **AI Response Language:** All explanations, instructions, and feedback from the AI assistant to the user must be in **Vietnamese**.
- **Aesthetic:** Academic Professional look. Tailwind CSS palette: Navy/Slate (#1e293b).

## 🛠️ 2. TECH STACK & INFRASTRUCTURE (NATIVE RUNTIME)
- **Frontend:** Nuxt 3 (Vue 3 Composition API, Vite, Tailwind CSS, Pinia).
- **Backend Main:** NestJS (API Gateway, Auth, Business Logic).
- **Backend Worker:** Golang (High-performance scoring engine & background tasks).
- **Database & Auth:** Supabase (PostgreSQL + Auth SDK).
- **Caching/Messaging:** Redis (Local standalone server).
- **Communication:** gRPC for internal service calls.

## 📐 3. ENGINEERING STANDARDS (SOLID, KISS, CLEAN CODE)
- **Principles:** Strict adherence to SOLID, KISS, DRY, and Clean Code.
- **Naming Conventions:** `camelCase` for variables/functions, `PascalCase` for components/classes, `UPPER_SNAKE_CASE` for environment variables.
- **Security:** Strict input validation via Zod (FE) and Class-validator (BE). Use Web Workers for Exam Timers to ensure clock precision.

## 🔐 4. ENVIRONMENT & GIT MANAGEMENT
- **Environment Secrets:** ALL API keys, Database URLs, and Ports MUST be loaded from `.env` files.
- **Templates:** Generate a `.env.example` for each directory (`/frontend`, `/backend-main`, `/backend-worker`) with detailed comments.
- **Git Safety:** Generate specific `.gitignore` for each service: block `.env`, `node_modules`, and Go binaries; allow `.env.example` using the negation pattern (`!.env.example`).

## 🧪 5. TESTING STRATEGY (MANDATORY)
- **Frontend:** Vitest for composables and stores.
- **Backend:** Jest for services (with Repository/Service mocking).
- **Worker:** Native Go `testing` package with `testify/mock`.

## 📁 6. PROJECT STRUCTURE
/ielts-master-hub
  ├── /frontend           # Nuxt 3 (Split-view UI)
  ├── /backend-main       # NestJS (Auth, Gateway)
  ├── /backend-worker     # Go (Scoring Engine)
  ├── /shared             # gRPC Proto files & Shared interfaces
  └── README.md           # Local setup instructions (Manual npm/go run)

## 🎯 7. INITIALIZATION TASK
"Initialize the boilerplate for 'ielts-master-hub'. Focus on the **IELTS Scoring Engine** module:
1. **Frontend:** Build a professional Split-view Reading Exam UI (English). Use Nuxt `runtimeConfig` to fetch API URLs from `.env`.
2. **NestJS:** Create an endpoint to receive answers, validate them, and push to Redis Stream (localhost:6379).
3. **Go Worker:** Implement a listener for Redis Stream, execute scoring logic (Mocked), and update results in Supabase via Service Role Key.
4. **Unit Tests:** Provide full test suites for scoring logic in Go and service logic in NestJS.
5. **Configuration:** Generate correct `.env.example` and `.gitignore` files for all three services."