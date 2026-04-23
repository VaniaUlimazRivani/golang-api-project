# Golang API - Quick Start Guide

## 📦 Installation

### 1. Prerequisites
- Go 1.21+
- MySQL 5.7+ atau PostgreSQL 12+
- Git

### 2. Setup Database

#### MySQL
```bash
mysql -u root -p < database/schema.sql
```

#### PostgreSQL
```bash
psql -U postgres -f database/schema_postgres.sql
```

### 3. Install Dependencies
```bash
go mod download
```

### 4. Configure Environment
```bash
cp .env.example .env
# Edit .env dengan database credentials Anda
```

### 5. Run Application
```bash
go run cmd/main.go
```

Server akan berjalan di `http://localhost:8080`

---

## 🧪 Testing API Endpoints

### Health Check
```bash
curl http://localhost:8080/api/health
```

### Register User
```bash
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "password123",
    "phone": "08123456789"
  }'
```

### Login
```bash
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Get All Users (Gunakan token dari login response)
```bash
curl http://localhost:8080/api/users \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

---

## 🐳 Docker

### Build Image
```bash
docker build -t golang-api:latest .
```

### Run with Docker Compose
```bash
docker-compose up
```

---

## 📝 Makefile Commands

```bash
make run              # Run application
make build            # Build binary
make clean            # Clean artifacts
make install-deps     # Install dependencies
make test             # Run tests
make fmt              # Format code
```

---

## 🔒 Security Tips

1. **Change JWT_SECRET** in production
2. **Use strong database passwords**
3. **Enable HTTPS** in production
4. **Use environment variables** for secrets
5. **Keep dependencies updated**

---

## 📚 Project Structure

```
├── cmd/              # Application entry point
├── config/           # Database configuration
├── controllers/      # HTTP handlers
├── models/           # Data models
├── repositories/     # Data access
├── services/         # Business logic
├── routes/           # Route definitions
├── middleware/       # Authentication
├── utils/            # Helper functions
└── docs/             # Documentation
```

---

## ❓ Troubleshooting

### Database Connection Error
```
Check credentials in .env file
Ensure database is running
Create database first
```

### Port Already in Use
```
Change SERVER_PORT in .env
Or kill process using port 8080
```

### Dependencies Error
```bash
go mod tidy
go mod download
```

---

## 📖 For More Information

- See [README.md](README.md) for full documentation
- See [docs/api.md](docs/api.md) for API documentation
- See [CONTRIBUTING.md](CONTRIBUTING.md) for contribution guidelines

---

**Happy Coding!** 🚀
