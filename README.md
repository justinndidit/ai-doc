# AI Document Analysis Service

A production-ready document analysis service built with Go that leverages AI (Google Gemini) to automatically analyze, categorize, and extract information from uploaded documents. The service uses PostgreSQL for data persistence and MinIO for object storage, all orchestrated through Docker Compose.

## 📋 Table of Contents

- [Overview](#overview)
- [Features](#features)
- [Architecture](#architecture)
- [Technology Stack](#technology-stack)
- [Prerequisites](#prerequisites)
- [Installation](#installation)
- [Configuration](#configuration)
- [Running the Application](#running-the-application)
- [API Documentation](#api-documentation)
- [Docker Services](#docker-services)
- [Development](#development)
- [Troubleshooting](#troubleshooting)
- [Project Structure](#project-structure)
- [Contributing](#contributing)

---

## 🎯 Overview

The AI Document Analysis Service is a RESTful API that automatically processes documents using advanced AI capabilities. Upload any document (PDF, DOCX, TXT, etc.), and the service will:

- **Classify** the document type (invoice, contract, report, letter, resume, or other)
- **Summarize** the content into concise, readable summaries
- **Extract** key entities, names, and important information
- **Generate** structured metadata for easy searching and filtering

This service is ideal for:
- Document management systems
- Legal tech applications
- HR systems processing resumes
- Financial systems handling invoices and contracts
- Content management platforms
- Knowledge base systems

---

## ✨ Features

### Core Features
- **🤖 AI-Powered Analysis**: Uses Google Gemini AI for intelligent document understanding
- **📄 Multi-Format Support**: Handles PDF, DOCX, TXT, and other common document formats
- **🏷️ Automatic Classification**: Categorizes documents into predefined types
- **📊 Entity Extraction**: Identifies key entities, names, dates, and important concepts
- **💾 Scalable Storage**: MinIO object storage for handling documents of any size
- **🔍 Structured Metadata**: Generates searchable metadata for each document
- **📝 Summary Generation**: Creates concise summaries for quick document review

### Technical Features
- **🐳 Containerized Deployment**: Fully Dockerized with Docker Compose orchestration
- **🔄 Hot Reload**: Air for automatic server restart during development
- **📊 PostgreSQL Database**: Robust relational database for document metadata
- **🗄️ MinIO Object Storage**: S3-compatible storage for document files
- **🚀 High Performance**: Built with Go for excellent performance and concurrency
- **📡 RESTful API**: Clean, well-documented API endpoints
- **🔒 Health Checks**: Built-in health monitoring for all services
- **🔄 Retry Logic**: Automatic retry mechanism for LLM API calls
- **📋 Structured Logging**: Comprehensive logging with zerolog

---

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────────┐
│                         Client                               │
│                    (HTTP Requests)                           │
└────────────────────────┬────────────────────────────────────┘
                         │
                         │ HTTP/REST API
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                   Go Backend Service                         │
│  ┌─────────────┐  ┌──────────────┐  ┌─────────────────┐   │
│  │   API       │  │  Repository  │  │   LLM Service   │   │
│  │  Handler    │─▶│   Layer      │  │  (Gemini AI)    │   │
│  └─────────────┘  └──────┬───────┘  └────────┬────────┘   │
│                           │                    │             │
└───────────────────────────┼────────────────────┼─────────────┘
                            │                    │
            ┌───────────────┴────────┐          │
            │                        │          │
            ▼                        ▼          ▼
    ┌──────────────┐        ┌──────────────┐  ┌──────────────┐
    │  PostgreSQL  │        │    MinIO     │  │Google Gemini │
    │   Database   │        │Object Storage│  │     API      │
    │              │        │              │  │ (External)   │
    └──────────────┘        └──────────────┘  └──────────────┘
```

### Data Flow

1. **Document Upload**
   - Client uploads document via HTTP POST
   - File is validated and stored in MinIO
   - Document metadata is created in PostgreSQL

2. **AI Analysis**
   - Document content is extracted
   - Content is sent to Google Gemini API
   - AI analyzes and returns structured data

3. **Result Storage**
   - Analysis results are parsed and validated
   - Document metadata is updated in database
   - Client receives immediate response

4. **Retrieval**
   - Clients can query documents by ID, type, or metadata
   - Fast lookups using PostgreSQL indexing
   - Direct file access through MinIO

---

## 🛠️ Technology Stack

### Backend
- **Go 1.25**: Modern, performant backend language
- **Chi Router**: Lightweight HTTP router
- **pgx/v5**: PostgreSQL driver for Go
- **OpenAI Go SDK**: For Gemini API integration
- **Zerolog**: High-performance structured logging

### Storage & Database
- **PostgreSQL 16**: Relational database for metadata
- **MinIO**: S3-compatible object storage for files

### Infrastructure
- **Docker**: Container runtime
- **Docker Compose**: Multi-container orchestration
- **Air**: Live reload for Go applications

### AI/ML
- **Google Gemini API**: Advanced language model for document analysis
- **OpenAI-Compatible API**: Standard interface for AI services

---

## 📦 Prerequisites

Before you begin, ensure you have the following installed:

- **Docker** (v20.10 or higher)
  ```bash
  docker --version
  ```

- **Docker Compose** (v2.0 or higher)
  ```bash
  docker-compose --version
  ```

- **Git** (for cloning the repository)
  ```bash
  git --version
  ```

- **Google Gemini API Key** (Get one from [Google AI Studio](https://aistudio.google.com/apikey))

### System Requirements

- **CPU**: 2+ cores recommended
- **RAM**: 4GB minimum, 8GB recommended
- **Disk**: 10GB free space minimum
- **OS**: Linux, macOS, or Windows with WSL2

---

## 🚀 Installation

### 1. Clone the Repository

```bash
git clone https://github.com/yourusername/ai-doc-service.git
cd ai-doc-service
```

### 2. Set Up Environment Variables

Create a `.env` file in the project root (optional, or use docker-compose defaults):

```bash
# Server Configuration
SERVER_PORT=8080

# Database Configuration
DATABASE_HOST=postgres
DATABASE_PORT=5432
DATABASE_USER=postgres
DATABASE_PASSWORD=password
DATABASE_NAME=ai-doc

# MinIO Configuration
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS_KEY=minio_access_key
MINIO_SECRET_KEY=minio_secret_key
MINIO_BUCKET_NAME=dev-bucket

# AI/LLM Configuration
OPENAI_API_KEY=your_gemini_api_key_here
OPENAI_MODEL=gemini-1.5-flash
OPENAI_BASE_URL=https://generativelanguage.googleapis.com/v1beta/
```

### 3. Get Your Gemini API Key

1. Visit [Google AI Studio](https://aistudio.google.com/apikey)
2. Sign in with your Google account
3. Click "Create API Key"
4. Copy the key (starts with `AIza...`)
5. Update the `OPENAI_API_KEY` in your `docker-compose.yml` or `.env` file

### 4. Initialize the Database Schema

The database migrations run automatically on first startup, but you can review the schema:

```bash
cat scripts/init-databases.sql
```

---

## ⚙️ Configuration

### Docker Compose Configuration

The `docker-compose.yml` file defines three services:

#### 1. PostgreSQL Database
```yaml
postgres:
  image: postgres:16
  ports: ["5432:5432"]
  environment:
    POSTGRES_USER: postgres
    POSTGRES_PASSWORD: password
    POSTGRES_DB: ai-doc
  volumes:
    - postgres_data:/var/lib/postgresql/data
```

#### 2. MinIO Object Storage
```yaml
minio:
  image: minio/minio:latest
  ports:
    - "9000:9000"  # API
    - "9001:9001"  # Web Console
  environment:
    MINIO_ROOT_USER: minio_access_key
    MINIO_ROOT_PASSWORD: minio_secret_key
```

#### 3. Go Backend Service
```yaml
backend:
  build: .
  ports: ["8080:8080"]
  depends_on:
    - postgres
    - minio
  environment:
    # All configuration variables
```

### Service-Specific Configuration

#### Backend Service Options

| Variable | Default | Description |
|----------|---------|-------------|
| `SERVER_PORT` | `8080` | HTTP server port |
| `SERVER_READ_TIMEOUT` | `30` | Read timeout in seconds |
| `SERVER_WRITE_TIMEOUT` | `30` | Write timeout in seconds |
| `SERVER_IDLE_TIMEOUT` | `60` | Idle connection timeout |
| `SERVER_CORS_ALLOWED_ORIGINS` | `http://localhost:3000` | CORS allowed origins |

#### Database Connection Options

| Variable | Default | Description |
|----------|---------|-------------|
| `DATABASE_HOST` | `postgres` | PostgreSQL host |
| `DATABASE_PORT` | `5432` | PostgreSQL port |
| `DATABASE_MAX_OPEN_CONNS` | `25` | Maximum open connections |
| `DATABASE_MAX_IDLE_CONNS` | `5` | Maximum idle connections |
| `DATABASE_CONN_MAX_LIFETIME` | `3600` | Connection lifetime (seconds) |

#### LLM Configuration Options

| Variable | Default | Description |
|----------|---------|-------------|
| `OPENAI_API_KEY` | *required* | Your Gemini API key |
| `OPENAI_MODEL` | `gemini-1.5-flash` | Model to use |
| `OPENAI_BASE_URL` | `https://...` | Gemini API endpoint |

**Available Models:**
- `gemini-1.5-flash` - Fast and cost-effective
- `gemini-1.5-pro` - More capable, slower
- `gemini-2.0-flash` - Latest fast model
- `gemini-2.5-pro` - Latest pro model

---

## 🏃 Running the Application

### Development Mode (with Hot Reload)

Start all services:

```bash
docker-compose up
```

Or run in detached mode:

```bash
docker-compose up -d
```

The backend will automatically reload when you modify Go files thanks to Air.

### View Logs

```bash
# All services
docker-compose logs -f

# Specific service
docker-compose logs -f backend
docker-compose logs -f postgres
docker-compose logs -f minio
```

### Stop Services

```bash
# Stop without removing containers
docker-compose stop

# Stop and remove containers
docker-compose down

# Stop and remove everything including volumes
docker-compose down -v
```

### Rebuild After Code Changes

```bash
docker-compose up --build
```

### Production Mode

For production, create a separate `docker-compose.prod.yml`:

```yaml
version: '3.8'

services:
  backend:
    build:
      context: .
      dockerfile: Dockerfile.prod
    restart: always
    environment:
      # Production environment variables
```

Then run:

```bash
docker-compose -f docker-compose.prod.yml up -d
```

---

## 📡 API Documentation

### Base URL

```
http://localhost:8080
```

### Endpoints

#### 1. Health Check

Check if the service is running.

**Request:**
```http
GET /health
```

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2025-12-06T13:30:00Z"
}
```

#### 2. Upload Document

Upload a document for analysis.

**Request:**
```http
POST /api/documents
Content-Type: multipart/form-data

file: [binary file data]
title: "Q3 Financial Report" (optional)
```

**Example with cURL:**
```bash
curl -X POST http://localhost:8080/api/documents \
  -F "file=@/path/to/document.pdf" \
  -F "title=Q3 Financial Report"
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Q3 Financial Report",
  "file_path": "documents/550e8400-e29b-41d4-a716-446655440000.pdf",
  "content_type": "application/pdf",
  "size": 245760,
  "document_type": "report",
  "summary": "This Q3 financial report shows strong revenue growth of 23% year-over-year, with net income increasing to $5.2M. Key highlights include expansion into new markets and improved operational efficiency.",
  "key_entities": [
    "Q3 2024",
    "Revenue Growth",
    "Net Income",
    "Market Expansion",
    "Operational Efficiency"
  ],
  "metadata": {
    "quarter": "Q3",
    "year": "2024",
    "total_pages": 15,
    "financial_period": "quarterly"
  },
  "created_at": "2025-12-06T13:30:00Z",
  "updated_at": "2025-12-06T13:30:00Z"
}
```

#### 3. Get Document by ID

Retrieve a specific document's metadata.

**Request:**
```http
GET /api/documents/{id}
```

**Example:**
```bash
curl http://localhost:8080/api/documents/550e8400-e29b-41d4-a716-446655440000
```

**Response:**
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "title": "Q3 Financial Report",
  "document_type": "report",
  "summary": "...",
  "key_entities": [...],
  "metadata": {...},
  "created_at": "2025-12-06T13:30:00Z",
  "updated_at": "2025-12-06T13:30:00Z"
}
```

#### 4. List Documents

Get a list of all documents with optional filtering.

**Request:**
```http
GET /api/documents?type={document_type}&limit={limit}&offset={offset}
```

**Query Parameters:**
- `type` (optional): Filter by document type (invoice, contract, report, letter, resume, other)
- `limit` (optional): Number of results to return (default: 20, max: 100)
- `offset` (optional): Number of results to skip (default: 0)

**Example:**
```bash
# Get all documents
curl http://localhost:8080/api/documents

# Get only invoices
curl http://localhost:8080/api/documents?type=invoice

# Pagination
curl http://localhost:8080/api/documents?limit=10&offset=20
```

**Response:**
```json
{
  "documents": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "title": "Q3 Financial Report",
      "document_type": "report",
      "summary": "...",
      "created_at": "2025-12-06T13:30:00Z"
    },
    ...
  ],
  "total": 45,
  "limit": 20,
  "offset": 0
}
```

#### 5. Download Document File

Download the original document file.

**Request:**
```http
GET /api/documents/{id}/download
```

**Example:**
```bash
curl -O -J http://localhost:8080/api/documents/550e8400-e29b-41d4-a716-446655440000/download
```

**Response:**
- Binary file data with appropriate `Content-Type` and `Content-Disposition` headers

#### 6. Delete Document

Delete a document and its file.

**Request:**
```http
DELETE /api/documents/{id}
```

**Example:**
```bash
curl -X DELETE http://localhost:8080/api/documents/550e8400-e29b-41d4-a716-446655440000
```

**Response:**
```json
{
  "message": "Document deleted successfully",
  "id": "550e8400-e29b-41d4-a716-446655440000"
}
```

### Error Responses

All error responses follow this format:

```json
{
  "error": "Error message description",
  "code": "ERROR_CODE",
  "details": {
    "additional": "context"
  }
}
```

**Common HTTP Status Codes:**
- `200 OK` - Successful request
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request parameters
- `404 Not Found` - Resource not found
- `500 Internal Server Error` - Server error
- `503 Service Unavailable` - Service temporarily unavailable

---

## 🐳 Docker Services

### PostgreSQL Service

**Container Name:** `postgres_ai-doc`

**Ports:**
- `5432:5432` - PostgreSQL connection

**Volumes:**
- `postgres_data` - Persistent database storage
- `./scripts/init-databases.sql` - Initial schema

**Health Check:**
```bash
pg_isready -U postgres -d ai-doc
```

**Access the Database:**
```bash
# Connect via Docker
docker exec -it postgres_ai-doc psql -U postgres -d ai-doc

# Connect from host
psql -h localhost -U postgres -d ai-doc

# View tables
\dt

# Query documents
SELECT id, title, document_type FROM documents;
```

### MinIO Service

**Container Name:** `minio_ai-doc`

**Ports:**
- `9000:9000` - S3-compatible API
- `9001:9001` - Web Console

**Web Console Access:**
```
URL: http://localhost:9001
Username: minio_access_key
Password: minio_secret_key
```

**Using MinIO Console:**
1. Open http://localhost:9001 in your browser
2. Login with credentials above
3. Browse buckets and objects
4. Download/upload files manually
5. View bucket statistics

**MinIO CLI (mc):**
```bash
# Install mc
brew install minio/stable/mc  # macOS
# or download from https://min.io/docs/minio/linux/reference/minio-mc.html

# Configure
mc alias set local http://localhost:9000 minio_access_key minio_secret_key

# List buckets
mc ls local

# List files
mc ls local/dev-bucket

# Download file
mc cp local/dev-bucket/documents/file.pdf ./
```

### Backend Service

**Container Name:** `ai-doc`

**Ports:**
- `8080:8080` - HTTP API

**Features:**
- **Hot Reload**: Automatic restart on code changes via Air
- **Health Monitoring**: Built-in health check endpoint
- **Logging**: Structured JSON logs via zerolog

**View Real-time Logs:**
```bash
docker logs -f ai-doc
```

**Execute Commands Inside Container:**
```bash
# Open shell
docker exec -it ai-doc sh

# Test API from inside
curl http://localhost:8080/health
```

**Restart Service:**
```bash
docker-compose restart backend
```

---

## 🔧 Development

### Local Development Setup

#### 1. Without Docker (Native Go)

Install dependencies:
```bash
# Install Go 1.25+
brew install go  # macOS
# or download from https://golang.org/dl/

# Install Air for hot reload
go install github.com/air-verse/air@latest

# Install dependencies
go mod download
```

Start PostgreSQL and MinIO:
```bash
docker-compose up postgres minio -d
```

Run the application:
```bash
# With hot reload
air

# Or directly
go run main.go
```

#### 2. With Docker (Recommended)

Simply use Docker Compose:
```bash
docker-compose up
```

### Project Structure

```
ai-doc-service/
├── cmd/
│   └── server/
│       └── main.go              # Application entry point
├── internal/
│   ├── api/
│   │   ├── handler.go           # HTTP handlers
│   │   ├── routes.go            # Route definitions
│   │   └── middleware.go        # Middleware functions
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── database/
│   │   ├── database.go          # Database connection
│   │   └── migrations/          # SQL migration files
│   ├── models/
│   │   └── document.go          # Data models
│   ├── repository/
│   │   └── document_repo.go     # Database queries
│   ├── services/
│   │   ├── llm/
│   │   │   ├── service.go       # LLM service
│   │   │   └── models.go        # LLM models
│   │   └── minio/
│   │       └── client.go        # MinIO client
│   └── util/
│       └── logger.go            # Logging utilities
├── scripts/
│   └── init-databases.sql       # Database initialization
├── .air.toml                    # Air configuration
├── docker-compose.yml           # Docker Compose configuration
├── Dockerfile                   # Docker build instructions
├── go.mod                       # Go module definition
├── go.sum                       # Go module checksums
└── README.md                    # This file
```

### Code Organization

#### Layered Architecture

1. **API Layer** (`internal/api/`)
   - HTTP request handling
   - Input validation
   - Response formatting
   - Middleware (CORS, logging, etc.)

2. **Service Layer** (`internal/services/`)
   - Business logic
   - LLM integration
   - File storage operations
   - External API calls

3. **Repository Layer** (`internal/repository/`)
   - Database operations
   - Query building
   - Transaction management

4. **Model Layer** (`internal/models/`)
   - Data structures
   - Database schemas
   - JSON serialization

### Adding New Features

#### 1. Add a New Endpoint

**Step 1:** Define the handler in `internal/api/handler.go`
```go
func (h *Handler) HandleNewFeature(w http.ResponseWriter, r *http.Request) {
    // Implementation
}
```

**Step 2:** Register the route in `internal/api/routes.go`
```go
router.Post("/api/new-feature", handler.HandleNewFeature)
```

**Step 3:** Test the endpoint
```bash
curl -X POST http://localhost:8080/api/new-feature
```

#### 2. Add a Database Migration

**Step 1:** Create migration file in `internal/database/migrations/`
```sql
-- 003_add_new_feature.up.sql
CREATE TABLE new_table (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at TIMESTAMP DEFAULT NOW()
);
```

**Step 2:** Restart services to apply migration
```bash
docker-compose restart backend
```

#### 3. Modify LLM Prompt

Edit `internal/services/llm/service.go`:
```go
func (s *LLMService) getSystemPrompt() string {
    return `Your new system prompt here...`
}
```

### Running Tests

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./internal/services/llm

# Run with verbose output
go test -v ./...

# Run benchmarks
go test -bench=. ./...
```

### Code Quality

```bash
# Format code
go fmt ./...

# Lint code (install golangci-lint first)
golangci-lint run

# Vet code
go vet ./...

# Check for security issues (install gosec)
gosec ./...
```

---

## 🐛 Troubleshooting

### Common Issues and Solutions

#### 1. Container Won't Start

**Symptom:** `docker-compose up` fails or containers exit immediately

**Solutions:**
```bash
# Check logs
docker-compose logs backend

# Rebuild without cache
docker-compose build --no-cache

# Remove old containers and volumes
docker-compose down -v
docker-compose up --build
```

#### 2. Database Connection Failed

**Symptom:** `failed to connect to database` error

**Solutions:**
```bash
# Check if PostgreSQL is running
docker ps | grep postgres

# Check PostgreSQL logs
docker-compose logs postgres

# Verify connection inside container
docker exec -it postgres_ai-doc psql -U postgres -d ai-doc

# Reset database
docker-compose down -v
docker-compose up postgres -d
```

#### 3. MinIO Connection Error

**Symptom:** `failed to connect to MinIO` or `bucket not found`

**Solutions:**
```bash
# Check MinIO status
docker-compose logs minio

# Access MinIO console
open http://localhost:9001

# Manually create bucket via console or CLI
mc mb local/dev-bucket
```

#### 4. LLM API Errors

**Symptom:** `failed to call LLM API` or `response truncated`

**Solutions:**

**Invalid API Key:**
```bash
# Verify your API key in docker-compose.yml
# Get new key: https://aistudio.google.com/apikey
```

**Rate Limiting:**
```yaml
# Reduce concurrent requests or upgrade API tier
# Add retry logic with exponential backoff
```

**Response Truncation:**
```go
// Increase MaxTokens in internal/services/llm/service.go
MaxTokens: openai.Int(2000),  // Increase this value
```

#### 5. Port Already in Use

**Symptom:** `bind: address already in use`

**Solutions:**
```bash
# Find process using port 8080
lsof -i :8080  # macOS/Linux
netstat -ano | findstr :8080  # Windows

# Kill the process
kill -9 <PID>

# Or change port in docker-compose.yml
ports:
  - "8081:8080"  # Use different port
```

#### 6. Out of Memory

**Symptom:** Container crashes or becomes unresponsive

**Solutions:**
```bash
# Increase Docker memory limit (Docker Desktop)
# Settings > Resources > Memory > 8GB

# Or limit container memory in docker-compose.yml
deploy:
  resources:
    limits:
      memory: 2G
```

#### 7. SSL/TLS Errors

**Symptom:** `EPROTO error` or `WRONG_VERSION_NUMBER`

**Solutions:**
```bash
# Ensure you're using HTTP for localhost
# Frontend should use: http://localhost:8080
# NOT: https://localhost:8080

# Check OPENAI_BASE_URL has https://
OPENAI_BASE_URL=https://generativelanguage.googleapis.com/v1beta/
```

#### 8. Hot Reload Not Working

**Symptom:** Code changes don't trigger restart

**Solutions:**
```bash
# Check Air is running
docker-compose logs backend | grep "air"

# Verify .air.toml configuration
# Restart services
docker-compose restart backend

# Or rebuild
docker-compose up --build
```

### Debug Mode

Enable detailed logging:

```yaml
# In docker-compose.yml
environment:
  LOG_LEVEL: "debug"  # Options: debug, info, warn, error
```

### Health Check Commands

```bash
# Check all services
docker-compose ps

# Test backend health
curl http://localhost:8080/health

# Test PostgreSQL
docker exec postgres_ai-doc pg_isready -U postgres

# Test MinIO
curl http://localhost:9000/minio/health/live
```

### Performance Monitoring

```bash
# View resource usage
docker stats

# Monitor specific container
docker stats ai-doc

# Check logs for performance issues
docker-compose logs backend | grep "slow"
```

---

## 📁 Project Structure Details

### Configuration Files

#### `.air.toml`
Air configuration for hot reload:
- Watches Go files for changes
- Automatically rebuilds on save
- Restarts the server
- Excludes test files and tmp directory

#### `docker-compose.yml`
Defines the multi-container application:
- Service definitions
- Network configuration
- Volume mounts
- Environment variables
- Health checks
- Dependencies

#### `Dockerfile`
Multi-stage build for the Go application:
- Base: Go 1.25 Alpine
- Installs Air for development
- Copies dependencies
- Builds the application

#### `go.mod` & `go.sum`
Go module files:
- Project dependencies
- Version constraints
- Checksums for verification

### Database Schema

#### Documents Table
```sql
CREATE TABLE documents (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    title VARCHAR(255) NOT NULL,
    file_path TEXT NOT NULL,
    content_type VARCHAR(100),
    size BIGINT,
    document_type VARCHAR(50),
    summary TEXT,
    key_entities JSONB,
    metadata JSONB,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_documents_type ON documents(document_type);
CREATE INDEX idx_documents_created_at ON documents(created_at DESC);
```

### Environment Variables Reference

| Category | Variable | Required | Default | Description |
|----------|----------|----------|---------|-------------|
| **Server** | `SERVER_PORT` | No | `8080` | HTTP server port |
| | `SERVER_READ_TIMEOUT` | No | `30` | Read timeout (seconds) |
| | `SERVER_WRITE_TIMEOUT` | No | `30` | Write timeout (seconds) |
| | `SERVER_IDLE_TIMEOUT` | No | `60` | Idle timeout (seconds) |
| | `SERVER_CORS_ALLOWED_ORIGINS` | No | `*` | CORS allowed origins |
| **Database** | `DATABASE_HOST` | Yes | `postgres` | PostgreSQL host |
| | `DATABASE_PORT` | No | `5432` | PostgreSQL port |
| | `DATABASE_USER` | Yes | `postgres` | Database user |
| | `DATABASE_PASSWORD` | Yes | `password` | Database password |
| | `DATABASE_NAME` | Yes | `ai-doc` | Database name |
| | `DATABASE_SSL_MODE` | No | `disable` | SSL mode |
| | `DATABASE_MAX_OPEN_CONNS` | No | `25` | Max open connections |
| | `DATABASE_MAX_IDLE_CONNS` | No | `5` | Max idle connections |
| **MinIO** | `MINIO_ENDPOINT` | Yes | `minio:9000` | MinIO endpoint |
| | `MINIO_ACCESS_KEY` | Yes | - | Access key ID |
| | `MINIO_SECRET_KEY` | Yes | - | Secret access key |
| | `MINIO_BUCKET_NAME` | Yes | `dev-bucket` | Bucket name |
| **LLM** | `OPENAI_API_KEY` | Yes | - | Gemini API key |
| | `OPENAI_MODEL` | No | `gemini-1.5-flash` | Model name |
| | `OPENAI_BASE_URL` | No | Gemini URL | API base URL |

---

## 🤝 Contributing

We welcome contributions! Here's how you can help:

### Reporting Issues

1. Check
