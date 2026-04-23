# 🎓 Golang API Project - Complete Setup Instructions

Selamat! Project Golang API Anda sudah siap. Berikut adalah panduan lengkap untuk menjalankan dan submit project ini.

---

## 📌 Ringkasan Project

**Nama Project**: Golang REST API - User Management System
**Bahasa**: Go 1.21+
**Framework**: Gin Web Framework
**Database**: MySQL / PostgreSQL
**Auth**: JWT Token

### Fitur Utama:
✅ User Registration & Login
✅ JWT Authentication
✅ User CRUD Operations
✅ Password Hashing
✅ Database Integration
✅ Error Handling
✅ CORS Support
✅ Docker Support

---

## 🚀 Quick Start (5 Menit)

### 1. Setup Database

**MySQL:**
```bash
mysql -u root -p < database\schema.sql
```

**PostgreSQL:**
```bash
psql -U postgres -f database\schema_postgres.sql
```

### 2. Setup Project

**Windows:**
```bash
setup.bat
```

**Linux/Mac:**
```bash
bash setup.sh
```

### 3. Jalankan Project

```bash
go run cmd/main.go
```

API akan berjalan di: `http://localhost:8080`

---

## 📂 File Structure Overview

```
golang-api-project/
├── cmd/main.go                 ← Entry point
├── config/database.go          ← Database setup
├── models/user.go              ← Data models
├── repositories/               ← Data access
├── services/                   ← Business logic
├── controllers/                ← HTTP handlers
├── routes/routes.go            ← Route definition
├── middleware/                 ← Authentication
├── utils/helper.go             ← Utilities
├── docs/api.md                 ← API documentation
├── docker-compose.yml          ← Docker setup
└── README.md                   ← Project info
```

Untuk detail lengkap, lihat: [STRUCTURE.md](STRUCTURE.md)

---

## 🧪 Testing API

### Method 1: cURL (Command Line)

```bash
# Health check
curl http://localhost:8080/api/health

# Register user
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -d '{"name":"John","email":"john@example.com","password":"pass123"}'

# Login
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"john@example.com","password":"pass123"}'
```

### Method 2: Postman

1. Download [Postman](https://www.postman.com/downloads/)
2. Import collection dari [API_EXAMPLES.md](API_EXAMPLES.md)
3. Test endpoints

### Method 3: VSCode Extensions

Install extension:
- **Thunder Client** (RESTful API client)
- **REST Client** (REST client untuk VSCode)

Lihat [API_EXAMPLES.md](API_EXAMPLES.md) untuk contoh lengkap.

---

## 🐳 Docker Setup

### Option 1: Docker Compose (Recommended)

```bash
docker-compose up
```

Ini akan menjalankan:
- MySQL Database
- Golang API Server

### Option 2: Manual Docker

```bash
# Build image
docker build -t golang-api:latest .

# Run container
docker run -p 8080:8080 --env-file .env golang-api:latest
```

---

## 📦 Project Commands

### Using Makefile

```bash
make run              # Run application
make build            # Build binary
make clean            # Clean artifacts
make install-deps     # Install dependencies
make test             # Run tests
```

### Manual Commands

```bash
# Download dependencies
go mod download

# Install/update dependencies
go mod tidy

# Build binary
go build -o golang-api cmd/main.go

# Run tests
go test ./...

# Format code
go fmt ./...
```

---

## ✅ Checklist Pre-Submission

Sebelum submit, pastikan:

- [ ] Database sudah dibuat
- [ ] `.env` sudah dikonfigurasi dengan benar
- [ ] `go mod download` sudah dijalankan
- [ ] Project bisa dijalankan: `go run cmd/main.go`
- [ ] API health check berfungsi: `GET /api/health`
- [ ] Register endpoint berfungsi: `POST /api/users/register`
- [ ] Login endpoint berfungsi: `POST /api/users/login`
- [ ] Get all users berfungsi: `GET /api/users` (dengan token)
- [ ] Semua file sudah di-commit
- [ ] Repository sudah di-push ke GitHub

---

## 🔄 GitHub Submission

### Step 1: Initialize Git

```bash
git init
git add .
git commit -m "Initial commit: Golang REST API project"
```

### Step 2: Create GitHub Repo

1. Buka https://github.com/new
2. Buat repository baru: `golang-api-project`
3. Jangan initialize dengan file apapun

### Step 3: Push to GitHub

```bash
git branch -M main
git remote add origin https://github.com/YOUR_USERNAME/golang-api-project.git
git push -u origin main
```

Lihat [GITHUB_PUSH_GUIDE.md](GITHUB_PUSH_GUIDE.md) untuk detail lengkap.

---

## 📚 Documentation Files

| File | Deskripsi |
|------|-----------|
| [README.md](README.md) | Overview project |
| [QUICKSTART.md](QUICKSTART.md) | Quick setup guide |
| [STRUCTURE.md](STRUCTURE.md) | Penjelasan struktur project |
| [docs/api.md](docs/api.md) | API documentation lengkap |
| [API_EXAMPLES.md](API_EXAMPLES.md) | Contoh testing API |
| [CONTRIBUTING.md](CONTRIBUTING.md) | Panduan kontribusi |
| [GITHUB_PUSH_GUIDE.md](GITHUB_PUSH_GUIDE.md) | Panduan push ke GitHub |
| [CHECKLIST.md](CHECKLIST.md) | Completion checklist |

---

## 🔧 Troubleshooting

### Database Connection Error
```bash
# Check database is running
# Update .env dengan credentials yang benar
# Jalankan schema.sql terlebih dahulu
```

### Port 8080 Already in Use
```bash
# Option 1: Change port di .env
SERVER_PORT=8081

# Option 2: Kill process using port 8080
# Windows: netstat -ano | findstr :8080
# Linux: lsof -i :8080 | kill -9 <PID>
```

### Dependencies Error
```bash
go mod tidy
go mod download
```

### Build Error
```bash
# Clear cache
go clean -cache -modcache

# Download dependencies
go mod download

# Build again
go build -o golang-api cmd/main.go
```

---

## 💡 Tips & Tricks

### Development Workflow

```bash
# 1. Setup environment
source .env  # Linux/Mac
# Windows: set environment variables manually

# 2. Run with hot reload (install air)
go install github.com/cosmtrek/air@latest
air

# 3. Format code before commit
go fmt ./...

# 4. Check code quality
go vet ./...

# 5. Run tests
go test ./...
```

### Useful Commands

```bash
# See all Go environment
go env

# Check Go version
go version

# Find function/type definitions
grep -r "func NewUserService" .

# Count lines of code
find . -name "*.go" | xargs wc -l
```

---

## 🎯 Learning Objectives

Dengan project ini, Anda belajar:

✅ **Golang Fundamentals**
- Goroutines & concurrency basics
- Package structure
- Error handling
- Interfaces

✅ **Web Development**
- REST API design
- HTTP methods (GET, POST, PUT, DELETE)
- Request/response handling
- Status codes

✅ **Database**
- SQL basics
- GORM ORM
- Database connections
- Schema design

✅ **Security**
- Password hashing (bcrypt)
- JWT authentication
- Input validation
- CORS

✅ **Software Architecture**
- Clean architecture
- Design patterns
- Repository pattern
- Service layer pattern

✅ **DevOps**
- Docker containerization
- Environment configuration
- CI/CD basics
- Version control

---

## 📖 Next Steps untuk Pengembangan

Untuk membuat project lebih advanced:

1. **Add Unit Tests**
   ```bash
   go test -v -cover ./...
   ```

2. **Add API Documentation with Swagger**
   - Install: `go install github.com/swaggo/swag/cmd/swag@latest`
   - Generate: `swag init`

3. **Add API Rate Limiting**
   - Use middleware library like `github.com/didip/tollbooth`

4. **Add Logging**
   - Use `github.com/sirupsen/logrus`

5. **Add Caching**
   - Use Redis: `github.com/redis/go-redis/v9`

6. **Add File Upload**
   - Handle multipart/form-data

7. **Add Email Verification**
   - Send verification email on registration

8. **Add Admin Panel**
   - Create separate frontend with React/Vue

---

## 🎓 Submission Checklist

### Technical Requirements
- [ ] Project berfungsi dengan baik
- [ ] Database terintegrasi
- [ ] API endpoints berfungsi semua
- [ ] Error handling proper
- [ ] Documentation lengkap
- [ ] Code terstruktur dengan baik

### GitHub Requirements
- [ ] Repository public
- [ ] Semua file ter-commit
- [ ] README.md ada dan informatif
- [ ] Git history clean (meaningful commits)
- [ ] .gitignore working properly

### Documentation Requirements
- [ ] README.md lengkap
- [ ] API documentation ada
- [ ] Setup instructions jelas
- [ ] Code comments ada
- [ ] Troubleshooting guide ada

---

## 📞 Getting Help

### Resources
- [Go Official Documentation](https://golang.org/doc)
- [Gin Framework Docs](https://gin-gonic.com)
- [GORM Docs](https://gorm.io)
- [JWT Documentation](https://jwt.io)

### Debugging
1. Check logs di terminal
2. Use `go run` untuk melihat error detail
3. Use debugger: `delve` atau VSCode debugger
4. Check environment variables: `go env`

### Common Issues
Lihat [TROUBLESHOOTING.md](TROUBLESHOOTING.md) atau section Troubleshooting di atas.

---

## 🎉 Selamat!

Project Anda sudah **LENGKAP** dan siap untuk:
1. ✅ Dijalankan locally
2. ✅ Di-test dengan API client
3. ✅ Di-push ke GitHub
4. ✅ Di-submit ke dosen/platform pembelajaran

---

## 📝 Final Notes

1. **Jangan lupa update README** dengan informasi personal Anda
2. **Change JWT_SECRET** untuk production
3. **Use strong database passwords** untuk production
4. **Enable HTTPS** untuk production deployment
5. **Keep dependencies updated**: `go get -u ./...`

---

**Terima kasih telah menggunakan template project ini!**

Jika ada pertanyaan, silakan rujuk dokumentasi yang tersedia atau hubungi dosen Anda.

**Happy Coding! 🚀**

---

*Last Updated: 2024*
*Go Version: 1.21+*
*Status: Production Ready ✅*
