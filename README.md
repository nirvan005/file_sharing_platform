# Aurora Vault — Local Cloud File Sharing Platform

> **IT Lab Project — Semester 7**  
> A full-stack distributed file-sharing system demonstrating large-file transfer, chunked upload/resume, event-driven background processing, load balancing, and server-failure recovery.

---

## Table of Contents

1. [Project Overview](#1-project-overview)
2. [Key Features](#2-key-features)
3. [Technology Stack](#3-technology-stack)
4. [High-Level Architecture](#4-high-level-architecture)
5. [Folder Structure](#5-folder-structure)
6. [Authentication and Authorization](#6-authentication-and-authorization)
7. [Database Architecture](#7-database-architecture)
8. [File Storage Architecture](#8-file-storage-architecture)
9. [Large File Upload — Technical Deep Dive](#9-large-file-upload--technical-deep-dive)
10. [Resume and Failure Recovery](#10-resume-and-failure-recovery)
11. [Download Architecture](#11-download-architecture)
12. [Event-Driven Architecture](#12-event-driven-architecture)
13. [Concurrency and Multithreading](#13-concurrency-and-multithreading)
14. [Load Balancing](#14-load-balancing)
15. [Server Failure and Recovery](#15-server-failure-and-recovery)
16. [File Sharing and Permission Model](#16-file-sharing-and-permission-model)
17. [Performance Analysis](#17-performance-analysis)
18. [UI / UX](#18-ui--ux)
19. [Aurora Data Stream (Transfer Animation)](#19-aurora-data-stream-transfer-animation)
20. [API Documentation](#20-api-documentation)
21. [Docker and Infrastructure Setup](#21-docker-and-infrastructure-setup)
22. [Installation and Setup](#22-installation-and-setup)
23. [Running the Application](#23-running-the-application)
24. [Testing](#24-testing)
25. [Failure-Recovery Demo](#25-failure-recovery-demo)
26. [Performance Demonstration](#26-performance-demonstration)
27. [Security Considerations](#27-security-considerations)
28. [Known Limitations](#28-known-limitations)
29. [Future Improvements](#29-future-improvements)
30. [IT Lab / Viva Explanation](#30-it-lab--viva-explanation)
31. [Quick 5-Minute Demo](#31-quick-5-minute-demo)

---

## 1. Project Overview

**Aurora Vault** is a locally-deployed cloud-inspired file-sharing platform. It simulates a private cloud storage service — similar in concept to Google Drive or Dropbox — running entirely on a local infrastructure environment without dependency on external cloud vendors.

### What Problem It Solves

Conventional file transfer over local systems often lacks:
- Granular access control and permission models.
- Large-file transfer reliability without exhausting system memory.
- Network resilience (connection drops requiring full re-uploads).
- User isolation and transparent processing states.

Aurora Vault addresses these challenges with a stateless API architecture, chunked transfer protocol, and asynchronous event-driven worker processing.

### What "Local Cloud" Means

In this project, "local cloud" represents:
- Files stored on the **shared filesystem volume** accessible across compute nodes.
- **Replicated API tier** (two independent Go API servers load-balanced by Nginx).
- **PostgreSQL** serving as the centralized relational state and message queue.
- Containerized infrastructure running seamlessly via Docker Compose.

---

## 2. Key Features

- **Authentication & User Isolation**: JWT-based session handling stored in `HttpOnly` cookies, with password hashing via `bcrypt`.
- **Chunked File Upload**: Files split into 5 MB chunks to prevent loading gigabyte-sized files entirely into RAM.
- **Pause & Resume**: Client-side transfer controller using `AbortController` and tracking chunk state sets.
- **Automated Network Retry**: Automatic 3-stage chunk retries with backoff upon network interruption or node failover.
- **Asynchronous Assembly & Checksums**: Decoupled background workers processing file assembly and generating SHA-256 integrity digests.
- **Resumable Downloads**: Streamed download delivery using Go's `http.ServeContent` with native `HTTP Range` support.
- **Permission & Sharing Model**: Explicit `READ` and `WRITE` delegation enforced strictly on the backend.
- **File Management**: List, filter by category (documents, images, videos, audio, others), search, rename, and soft delete.
- **Load Balancing**: Nginx upstream proxying with `least_conn` distribution and active failover detection.
- **System Metrics & Observability**: Real-time server telemetry (`/api/system/status`) tracking active transfers, throughput, and serving node identity.
- **Aurora Data Stream Animation**: Reactive visual transfer cues with shimmer animations mapped to real transfer states.

---

## 3. Technology Stack

| Technology | Version | Purpose | Where Used |
|---|---|---|---|
| **Next.js** | 15.0.2 (Turbopack) | Frontend framework (SSR, Server Actions, API proxy rewrites) | `frontend/` |
| **React** | 19.0.0-rc | UI component library and client hooks | `frontend/components/` |
| **Tailwind CSS** | 3.4.1 | Utility styling and responsive design system | `frontend/app/globals.css` |
| **shadcn/ui & Radix UI** | Latest | Accessible UI component primitives (Dialogs, Dropdowns, Toasts) | `frontend/components/ui/` |
| **Recharts** | 2.13.3 | Radial storage space visualizer | `frontend/components/Chart.tsx` |
| **react-dropzone** | 14.3.5 | Drag-and-drop file upload interface | `frontend/components/FileUploader.tsx` |
| **Go** | 1.25.0 | High-concurrency backend API and background worker | `backend/` |
| **chi** | v5.3.2 | Lightweight, idiomatic HTTP router for Go | `backend/internal/router/` |
| **pgx** | v5.10.0 | High-performance PostgreSQL driver and connection pooling | `backend/internal/database/` |
| **golang-jwt/jwt** | v5.3.1 | HMAC-SHA256 JWT generation and validation | `backend/internal/service/`, `middleware/` |
| **bcrypt** | x/crypto v0.55.0 | Cryptographic password hashing | `backend/internal/service/auth_service.go` |
| **PostgreSQL** | 15-alpine | Relational metadata store and transactional job queue | `infra/docker-compose.yml` |
| **Nginx** | Alpine | Reverse proxy and load balancer (`least_conn`) | `infra/nginx.conf` |
| **Docker & Compose** | Latest | Container virtualization and orchestration | `infra/` |

---

## 4. High-Level Architecture

### High-Level Component Flow

```mermaid
graph TD
    Browser["🌐 Client Browser (Next.js App)"]
    Nginx["⚖️ Nginx Reverse Proxy (:80)"]
    API1["🟢 api-1 (Go Node 1 :8080)"]
    API2["🟢 api-2 (Go Node 2 :8080)"]
    Postgres["🐘 PostgreSQL (:5432)"]
    SharedFS["📁 Shared Storage Volume (/data)"]
    Worker1["⚙️ Background Worker (api-1)"]
    Worker2["⚙️ Background Worker (api-2)"]

    Browser -->|HTTP Traffic| Nginx
    Nginx -->|/api/* (least_conn)| API1
    Nginx -->|/api/* (least_conn)| API2
    Nginx -->|/* (Web UI)| Browser

    API1 -->|Queries / State| Postgres
    API2 -->|Queries / State| Postgres

    API1 -->|Write Chunks / Read Files| SharedFS
    API2 -->|Write Chunks / Read Files| SharedFS

    Worker1 -.->|Poll & Lock Jobs (SKIP LOCKED)| Postgres
    Worker2 -.->|Poll & Lock Jobs (SKIP LOCKED)| Postgres

    Worker1 -.->|Assemble & Checksum| SharedFS
    Worker2 -.->|Assemble & Checksum| SharedFS
```

---

## 5. Folder Structure

```
file_sharing_platform/
├── backend/
│   ├── cmd/server/main.go            # Application entrypoint & graceful shutdown
│   ├── internal/
│   │   ├── config/                   # Environment configuration loader
│   │   ├── database/                 # pgxpool database connection
│   │   ├── handler/                  # HTTP route handlers (auth, file, system)
│   │   ├── middleware/               # Auth (JWT) & Request Logger middlewares
│   │   ├── models/                   # Core domain data models and DTOs
│   │   ├── repository/               # SQL persistence layer (files, jobs, users)
│   │   ├── router/                   # chi router endpoint registration
│   │   ├── service/                  # Business logic (file transfers, permissions)
│   │   └── worker/                   # Asynchronous file assembly & SHA-256 worker
│   ├── Dockerfile                    # Multi-stage lightweight Alpine build
│   ├── go.mod / go.sum               # Go dependency manifests
│   └── run-dev.ps1                   # Local PowerShell launch script
├── frontend/
│   ├── app/
│   │   ├── (auth)/                   # Authentication pages (/sign-in, /sign-up)
│   │   ├── (root)/                   # Authenticated file view & categories
│   │   ├── globals.css               # Theme tokens & keyframe animations
│   │   └── layout.tsx                # App root layout with dynamic user context
│   ├── components/                   # UI components (Uploader, Cards, Modals, Navigation)
│   ├── lib/
│   │   ├── actions/                  # Server Actions for file/user operations
│   │   └── utils.ts                  # File type parsing & formatting utilities
│   ├── middleware.ts                 # Next.js route protection & redirect middleware
│   ├── next.config.ts                # Turbopack config & backend proxy rewrites
│   └── package.json                  # Dependencies & scripts
└── infra/
    ├── docker-compose.yml            # Multi-service cluster specification
    ├── init.sql                      # Database DDL schema & indexing
    ├── nginx.conf                    # Nginx load balancing configuration
    └── .env                          # Cluster environment variables
```

---

## 6. Authentication and Authorization

### Token Architecture
1. **Registration/Login**: Passwords hashed via `bcrypt` (cost 10). Upon successful authentication, a signed JWT (`HS256`) is generated containing `sub` (User UUID) and `email`.
2. **Cookie Management**: Dispatched as an `HttpOnly`, `SameSite=Strict` cookie (`auth_token`) valid for 24 hours.
3. **Route Protection**:
   - Next.js edge `middleware.ts` intercepts navigation, redirecting unauthenticated sessions to `/sign-in`.
   - Go backend `middleware.Auth` intercepts API calls, validates the JWT signature against `JWT_SECRET`, and injects `UserIDKey` and `EmailKey` into the Go `context.Context`.
4. **Backend Authorization**: Handlers verify file ownership (`owner_id == userID`) or active record in `shares` table with appropriate permission (`READ` vs `WRITE`).

---

## 7. Database Architecture

PostgreSQL serves as the transactional state engine. Schema initialized via `infra/init.sql`:

```mermaid
erDiagram
    users ||--o{ files : "owns"
    users ||--o{ shares : "granted"
    files ||--o{ shares : "shared"
    files ||--o{ jobs : "assembled by"

    users {
        UUID id PK
        VARCHAR email UK
        VARCHAR password_hash
        user_role role
        BIGINT quota_used
        TIMESTAMPTZ created_at
    }

    files {
        UUID id PK
        VARCHAR name
        BIGINT size
        VARCHAR mime_type
        file_status status
        VARCHAR checksum
        INT version
        UUID owner_id FK
        TIMESTAMPTZ created_at
        TIMESTAMPTZ updated_at
        TIMESTAMPTZ deleted_at
    }

    shares {
        UUID id PK
        UUID file_id FK
        UUID user_id FK
        share_permission permission
        TIMESTAMPTZ created_at
    }

    jobs {
        UUID id PK
        VARCHAR type
        JSONB payload
        job_status status
        TIMESTAMPTZ locked_until
        INT retry_count
        TIMESTAMPTZ created_at
    }
```

---

## 8. File Storage Architecture

- **Path Strategy**: Rooted at `DATA_DIR` (`/data` in Docker, `./data` in dev).
- **Chunk Isolation**: Unfinished uploads reside under `chunks/{file_id}/chunk_{chunk_index}`.
- **Assembled Files**: Assembled outputs reside under `{file_id}/file`.
- **Security**: Raw storage paths are never exposed; all access is mediated through authorized UUID endpoints.

---

## 9. Large File Upload — Technical Deep Dive

### Transfer Sequence

```mermaid
sequenceDiagram
    autonumber
    actor Client as Browser (FileUploader)
    participant Nginx as Nginx Proxy (:80)
    participant API as Go Backend Cluster
    participant DB as PostgreSQL
    participant Worker as Background Worker

    Client->>Nginx: POST /api/files/upload/init
    Nginx->>API: Route to active node
    API->>DB: INSERT INTO files (status = 'UPLOADING')
    DB-->>API: file_id (UUID)
    API-->>Client: { file_id }

    loop For Each 5MB Chunk
        Client->>Nginx: POST /api/files/upload/{id}/chunk (Multipart)
        Nginx->>API: Stream chunk
        API->>API: Write to disk /data/chunks/{id}/chunk_{i}
        API-->>Client: 200 OK
    end

    Client->>Nginx: POST /api/files/upload/{id}/complete
    Nginx->>API: Complete request
    API->>DB: UPDATE files status = 'PENDING'
    API->>DB: INSERT INTO jobs (type = 'FILE_ASSEMBLY')
    API-->>Client: { status: "processing" }

    Worker->>DB: Dequeue Job (FOR UPDATE SKIP LOCKED)
    Worker->>Worker: Concatenate Chunks & Compute SHA-256
    Worker->>DB: UPDATE files status = 'AVAILABLE', checksum = hash
    Worker->>DB: UPDATE jobs status = 'COMPLETED'
```

### Memory Footprint Guarantee
The server processes chunks via `r.ParseMultipartForm(10 << 20)` and streams them directly to disk. At no point is a gigabyte-scale file loaded entirely into RAM.

---

## 10. Resume and Failure Recovery

- **Client Tracking**: `FileUploader.tsx` maintains an in-memory `uploadedChunks: Set<number>`.
- **Pause Handling**: User trigger invokes `AbortController.abort()`, cleanly closing current network pipes without data corruption.
- **Resume Execution**: On resume, existing chunk indices are skipped, picking up directly from the next un-uploaded segment.
- **Network Resilience**: 3 automatic retry attempts with 2000ms delay per chunk before setting transfer state to error.

---

## 11. Download Architecture

- **Endpoint**: `GET /api/files/{id}/download`
- **Streaming Implementation**: Uses Go's standard `http.ServeContent`, natively resolving `HTTP Range` headers (e.g., `bytes=5242880-`) for resumable, chunked client downloads.

---

## 12. Event-Driven Architecture

File assembly runs asynchronously via an outbox transactional queue:
1. **Producer**: `CompleteUpload` writes a `FILE_ASSEMBLY` record to the `jobs` table.
2. **Consumer**: The Go worker polls every 2 seconds using `FOR UPDATE SKIP LOCKED`.
3. **Locking Mechanism**: Jobs are locked with a 5-minute timeout (`locked_until = NOW() + INTERVAL '5 minutes'`) to prevent split-brain processing.

---

## 13. Concurrency and Multithreading

- **Goroutine per Request**: The Go `net/http` server dispatches a dedicated lightweight goroutine per incoming HTTP connection.
- **Non-blocking I/O**: Asynchronous worker goroutines execute background tasks independent of API request paths.
- **Pool Management**: `pgxpool` dynamically manages database connection allocation across concurrent requests.

---

## 14. Load Balancing

Nginx balances traffic across nodes `api-1:8080` and `api-2:8080` using `least_conn`:
- **Failover Threshold**: `max_fails=3 fail_timeout=10s`.
- **Shared Context**: Nodes are completely stateless; all metadata and file chunks live on shared storage volumes and PostgreSQL.

---

## 15. Server Failure and Recovery

If `api-1` terminates during a large file transfer:
1. Active chunk request fails at the client level.
2. Client retry logic activates after 2 seconds.
3. Nginx marks `api-1` inactive and reroutes requests to `api-2`.
4. `api-2` continues writing to the shared `/data/chunks/{id}` volume without restarting the upload from scratch.

---

## 16. File Sharing and Permission Model

- **READ**: View metadata, list in `/shared`, and download file content.
- **WRITE**: Full read permissions plus authorization to rename and soft-delete files.
- **Enforcement**: Handlers query the `shares` table to confirm authorized access prior to execution.

---

## 17. Performance Analysis

The platform exposes live metrics via `GET /api/system/status`:
```json
{
  "server_id": "api-1",
  "active_transfers": 1,
  "completed_transfers": 12,
  "total_bytes_transferred": 2147483648
}
```
Client upload bandwidth is computed using 1-second rolling delta byte counts (`MB/s` / `KB/s`).

---

## 18. UI / UX

Built with a unified dark glassmorphic design language:
- **Visual Design**: Sleek dark background palettes with dynamic gradient accents.
- **Categorization**: Dedicated views for Documents, Images, Media, Others, and Shared files.
- **Responsive Layout**: Collapsible navigation with adaptive mobile drawer controls.

---

## 19. Aurora Data Stream (Transfer Animation)

Located in `frontend/components/FileUploader.tsx`:
- **Shimmer Progress Bar**: Reactive CSS gradient sweep indicating active byte streaming.
- **State Changes**: Automatically transitions between active streaming, frozen pause states, and red error alerts.

---

## 20. API Documentation

| Method | Route | Auth | Description |
|---|---|---|---|
| `POST` | `/api/auth/register` | No | Register new user account |
| `POST` | `/api/auth/login` | No | Authenticate user and issue JWT cookie |
| `POST` | `/api/auth/logout` | No | Invalidate auth cookie |
| `GET` | `/api/me` | Yes | Get authenticated user context |
| `GET` | `/api/files` | Yes | List user-owned files |
| `GET` | `/api/files/shared` | Yes | List files shared with current user |
| `DELETE` | `/api/files/{id}` | Yes | Soft-delete file (Owner or WRITE permission) |
| `PATCH` | `/api/files/{id}/rename` | Yes | Rename file title (Owner only) |
| `POST` | `/api/files/{id}/share` | Yes | Share file with email address |
| `POST` | `/api/files/upload/init` | Yes | Initialize chunked upload session |
| `POST` | `/api/files/upload/{id}/chunk` | Yes | Upload binary chunk multipart payload |
| `POST` | `/api/files/upload/{id}/complete` | Yes | Enqueue background file assembly |
| `GET` | `/api/files/{id}/download` | Yes | Stream file download (supports HTTP Range) |
| `GET` | `/api/system/status` | No | System telemetry & active node health |
| `GET` | `/api/health` | No | Basic health check endpoint |

---

## 21. Docker and Infrastructure Setup

Cluster orchestrated via `infra/docker-compose.yml`:
- **`nginx`** (:80)
- **`api-1`** & **`api-2`** (Internal :8080)
- **`frontend`** (:3000)
- **`postgres`** (:5432)

---

## 22. Installation and Setup

### Prerequisites
- Docker Desktop
- Node.js 18+
- Go 1.21+ (for local backend execution)

### Quickstart (Local Dev Mode)
1. **Start Database**:
   ```powershell
   cd infra
   docker compose up -d postgres
   ```
2. **Start Backend**:
   ```powershell
   cd ..\backend
   .\run-dev.ps1
   ```
3. **Start Frontend**:
   ```powershell
   cd ..\frontend
   npm install
   npm run dev
   ```
4. Access platform at `http://localhost:3001` (or `http://localhost:3000`).

---

## 23. Running the Application

### Full Docker Demonstration
```powershell
cd infra
docker compose up --build -d
```
Access the application at `http://localhost`.

---

## 24. Testing

### Verification Checklist
- [x] Register User A and User B.
- [x] Upload 50MB file; observe chunk progress and upload speed.
- [x] Pause and Resume upload mid-transfer.
- [x] Share file from User A to User B (`READ` permission).
- [x] Verify User B sees file under "Shared" tab and can download.
- [x] Verify User B cannot delete or rename User A's file.

---

## 25. Failure-Recovery Demo

1. Start full Docker Compose cluster.
2. Begin uploading a large test file at `http://localhost`.
3. In a terminal, terminate `api-1`:
   ```powershell
   docker compose stop api-1
   ```
4. Observe client retrying and seamlessly routing through `api-2`.
5. Verify successful assembly and file availability.

---

## 26. Performance Demonstration

1. Query system status telemetry:
   ```powershell
   curl http://localhost/api/system/status
   ```
2. Check metrics during multi-file concurrent transfers to observe throughput and node attribution.

---

## 27. Security Considerations

- **Secure Storage**: Passwords hashed with `bcrypt`.
- **JWT Protection**: Cookies marked `HttpOnly` and `SameSite=Strict`.
- **Backend Isolation**: File lookups use verified UUIDs and server-side path construction, preventing path traversal vulnerabilities.

---

## 28. Known Limitations

- Storage volume is local/shared on a single host machine (not geographically distributed).
- In-memory transfer resume states reset on hard page reload.
- Non-TLS (HTTP) setup for local development.

---

## 29. Future Improvements

- Implementation of the open TUS protocol standard for cross-session resume.
- S3/MinIO cloud object storage connector.
- End-to-end client-side encryption.

---

## 30. IT Lab / Viva Explanation

| Requirement | Implementation Summary |
|---|---|
| **Large File Transfer** | 5MB chunked protocol bypassing memory saturation; streaming uploads & downloads |
| **Multithreading** | Go goroutines handling concurrent I/O connections & background task workers |
| **Event-Driven Processing** | Transactional job queue with `SELECT FOR UPDATE SKIP LOCKED` |
| **Load Balancing & Failure** | Nginx `least_conn` routing across stateless Go nodes with automatic retry |
| **Permissions** | Role-based sharing table (`READ`/`WRITE`) with strict backend verification |

---

## 31. Quick 5-Minute Demo

1. **00:00 - 01:00**: Sign in and navigate the Dashboard.
2. **01:00 - 02:30**: Upload a large file, pause at 40%, resume, and verify completion.
3. **02:30 - 03:30**: Share file with second user and verify permission boundary.
4. **03:30 - 05:00**: Kill `api-1` container mid-upload to demonstrate automatic failover recovery.
