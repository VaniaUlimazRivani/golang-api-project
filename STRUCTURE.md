# 📁 Project Structure Explanation

## Directory Layout

```
golang-api-project/
│
├── cmd/
│   └── main.go                    # Application entry point
│
├── config/
│   └── database.go                # Database initialization and connection
│
├── controllers/
│   └── user_controller.go         # HTTP request/response handlers
│
├── models/
│   └── user.go                    # Data models and request/response structs
│
├── repositories/
│   └── user_repository.go         # Data access layer (interface & implementation)
│
├── services/
│   └── user_service.go            # Business logic layer
│
├── routes/
│   └── routes.go                  # API route definitions
│
├── middleware/
│   └── auth_middleware.go         # JWT authentication & CORS middleware
│
├── utils/
│   └── helper.go                  # Utility functions and response helpers
│
├── docs/
│   └── api.md                     # API documentation
│
├── database/
│   ├── schema.sql                 # MySQL database schema
│   └── schema_postgres.sql        # PostgreSQL database schema
│
├── .github/
│   └── workflows/
│       ├── test.yml               # GitHub Actions CI/CD for tests
│       └── docker.yml             # GitHub Actions for Docker builds
│
├── .env                           # Environment variables (local)
├── .env.example                   # Example environment variables
├── .gitignore                     # Git ignore rules
├── go.mod                         # Go module dependencies
├── go.sum                         # Dependency checksums
├── Dockerfile                     # Docker container definition
├── docker-compose.yml             # Multi-container Docker setup
├── Makefile                       # Build automation commands
├── LICENSE                        # MIT License
├── README.md                      # Project overview
├── QUICKSTART.md                  # Quick start guide
├── CONTRIBUTING.md                # Contribution guidelines
├── CHECKLIST.md                   # Project completion checklist
├── GITHUB_PUSH_GUIDE.md          # GitHub push instructions
├── STRUCTURE.md                   # This file
├── setup.sh                       # Linux/Mac setup script
├── setup.bat                      # Windows setup script
└── API_EXAMPLES.md               # API testing examples
```

---

## 📊 Architecture Overview

### Clean Architecture Layers

```
┌─────────────────────────────────────────────┐
│         HTTP Layer (Gin Framework)          │
│  ↓ Controllers (Handle HTTP requests)       │
├─────────────────────────────────────────────┤
│    Services (Business Logic)                │
│  ↓ (Process data, validate, orchestrate)    │
├─────────────────────────────────────────────┤
│    Repositories (Data Access)               │
│  ↓ (CRUD operations, database queries)      │
├─────────────────────────────────────────────┤
│     Models (Data Structures)                │
│  ↓ (Database schemas, request/response)     │
├─────────────────────────────────────────────┤
│    Config (Infrastructure)                  │
│  ↓ (Database connections, initialization)   │
├─────────────────────────────────────────────┤
│    Middleware (Cross-cutting concerns)      │
│  ↓ (Authentication, CORS, logging)          │
└─────────────────────────────────────────────┘
```

---

## 🔍 Key Components

### 1. **cmd/main.go** - Entry Point
- Initializes environment variables
- Connects to database
- Sets up Gin router
- Starts HTTP server on specified port

### 2. **config/database.go** - Database Configuration
- Establishes DB connection
- Supports MySQL and PostgreSQL
- Handles schema migration
- Provides DB instance

### 3. **models/user.go** - Data Models
Contains:
- `User` struct (database entity)
- `LoginRequest` (login request payload)
- `RegisterRequest` (registration payload)
- `UpdateUserRequest` (update payload)
- `ChangePasswordRequest` (password change payload)
- `LoginResponse` (login response with token)

### 4. **repositories/user_repository.go** - Data Access Layer
Defines interface with methods:
- `GetAll()` - Retrieve all users
- `GetByID(id)` - Get single user
- `GetByEmail(email)` - Find user by email
- `Create(user)` - Insert new user
- `Update(user)` - Update existing user
- `Delete(id)` - Remove user

### 5. **services/user_service.go** - Business Logic
Implements:
- User registration with password hashing
- Authentication with JWT generation
- User CRUD operations
- Password change validation
- Error handling and logging

### 6. **controllers/user_controller.go** - HTTP Handlers
HTTP endpoints:
- `Register()` - POST /api/users/register
- `Login()` - POST /api/users/login
- `GetAll()` - GET /api/users
- `GetByID()` - GET /api/users/:id
- `Update()` - PUT /api/users/:id
- `Delete()` - DELETE /api/users/:id
- `ChangePassword()` - POST /api/users/:id/change-password

### 7. **middleware/auth_middleware.go** - Middleware
- `AuthMiddleware()` - Validates JWT tokens
- `OptionalAuthMiddleware()` - Optional JWT validation
- `CORSMiddleware()` - CORS headers

### 8. **routes/routes.go** - Route Configuration
- Sets up route groups (public/protected)
- Registers middleware
- Maps endpoints to controllers

### 9. **utils/helper.go** - Utilities
Helper functions:
- `HashPassword()` - bcrypt hashing
- `ComparePassword()` - Password verification
- Response helpers (`SuccessResponse`, `ErrorResponse`)
- Status-specific responses

---

## 🔄 Request Flow

```
HTTP Request
    ↓
Middleware (CORS, Auth)
    ↓
Routes (Route matching)
    ↓
Controller (Parse & validate request)
    ↓
Service (Business logic)
    ↓
Repository (Database operation)
    ↓
Database (MySQL/PostgreSQL)
    ↓
Repository (Return data)
    ↓
Service (Process result)
    ↓
Controller (Format response)
    ↓
Middleware (Response transformation)
    ↓
HTTP Response
```

---

## 💾 Database Schema

### Users Table
```sql
CREATE TABLE users (
  id          INT PRIMARY KEY AUTO_INCREMENT
  name        VARCHAR(255)
  email       VARCHAR(255) UNIQUE
  password    VARCHAR(255)
  phone       VARCHAR(20)
  address     TEXT
  is_active   BOOLEAN DEFAULT true
  created_at  TIMESTAMP
  updated_at  TIMESTAMP
)
```

---

## 🔐 Security Layers

1. **Input Validation** - Binding tags in models
2. **Password Security** - bcrypt hashing
3. **JWT Authentication** - Token-based auth
4. **CORS Protection** - Middleware
5. **Environment Secrets** - .env configuration
6. **Error Handling** - No sensitive info in responses

---

## 📦 Dependencies

### Core
- `github.com/gin-gonic/gin` - Web framework
- `gorm.io/gorm` - ORM
- `gorm.io/driver/mysql` - MySQL driver
- `gorm.io/driver/postgres` - PostgreSQL driver

### Security
- `github.com/golang-jwt/jwt/v5` - JWT handling
- `golang.org/x/crypto` - Password hashing

### Configuration
- `github.com/joho/godotenv` - Environment variables

---

## 🚀 Deployment

### Docker
- `Dockerfile` - Single container definition
- `docker-compose.yml` - Multi-container setup with database

### Local Development
- `setup.sh` - Linux/Mac setup
- `setup.bat` - Windows setup
- `Makefile` - Development commands

---

## 📝 Documentation Files

| File | Purpose |
|------|---------|
| README.md | Project overview and getting started |
| QUICKSTART.md | Quick setup and testing guide |
| docs/api.md | Detailed API documentation |
| CONTRIBUTING.md | Contribution guidelines |
| GITHUB_PUSH_GUIDE.md | How to push to GitHub |
| CHECKLIST.md | Implementation checklist |
| STRUCTURE.md | This file |

---

## 🧪 Testing

### Run Tests
```bash
go test ./...
```

### Run with Coverage
```bash
go test -cover ./...
```

### Run Specific Package
```bash
go test ./repositories -v
```

---

## 📊 Code Organization Principles

1. **Separation of Concerns** - Each layer has single responsibility
2. **Interface-based Design** - Repositories use interfaces
3. **Dependency Injection** - Services receive dependencies
4. **Error Handling** - Explicit error returns
5. **Logging** - Structured logging for debugging
6. **Reusability** - Helper functions in utils

---

## 🔗 File Dependencies

```
main.go
  ↓
config → database (gorm)
  ↓
models
  ↓
repositories (interfaces)
  ↓
services (business logic)
  ↓
controllers (HTTP handlers)
  ↓
routes (setup endpoints)
  ↓
middleware (auth, CORS)
  ↓
utils (helpers)
```

---

## 💡 Best Practices Implemented

✅ Clean architecture
✅ Repository pattern
✅ Interface-based design
✅ Error handling
✅ Input validation
✅ Password security
✅ JWT authentication
✅ CORS support
✅ Environment configuration
✅ Database abstraction
✅ Logging
✅ Docker support
✅ Documentation
✅ GitHub Actions CI/CD

---

## 🔄 Development Workflow

1. **Create Branch** - `git checkout -b feature/name`
2. **Make Changes** - Edit code files
3. **Test** - `go test ./...`
4. **Commit** - `git commit -m "message"`
5. **Push** - `git push origin feature/name`
6. **PR** - Create Pull Request on GitHub

---

## ❓ FAQ

**Q: Where should I add new endpoints?**
A: Add controller method → Add service logic → Add route in routes.go

**Q: How to add database fields?**
A: Update User struct in models → Create migration → Update repository

**Q: How to add new middleware?**
A: Create in middleware/ → Apply in routes.go setup

---

For more details, see individual file comments and documentation files.
