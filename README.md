# Golang REST API - User Management System

A comprehensive REST API built with Golang for managing users with JWT authentication, database integration, and clean architecture.

## 🚀 Features

- **User Management**: Complete CRUD operations
- **Authentication**: JWT token-based authentication
- **Security**: Password hashing with bcrypt
- **Database**: MySQL/PostgreSQL support with GORM
- **Error Handling**: Consistent error responses
- **CORS**: Cross-Origin Resource Sharing support
- **Clean Architecture**: Organized project structure with separation of concerns

## 🛠 Technology Stack

- **Language**: Go 1.21+
- **Framework**: Gin Web Framework
- **ORM**: GORM
- **Authentication**: JWT (golang-jwt)
- **Password Hashing**: bcrypt
- **Environment**: godotenv

## 📋 Prerequisites

- Go 1.21 or higher
- MySQL 5.7+ or PostgreSQL 12+
- Git

## 🎯 Quick Start

### 1. Clone the Repository

```bash
git clone https://github.com/yourusername/golang-api-project.git
cd golang-api-project
```

### 2. Setup Environment Variables

Create a `.env` file in the root directory:

```env
# Database Configuration
DB_DRIVER=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=golang_api_db

# Server Configuration
SERVER_PORT=8080
SERVER_HOST=0.0.0.0

# JWT Configuration
JWT_SECRET=your_secret_key_change_in_production
JWT_EXPIRATION=24h

# Environment
ENVIRONMENT=development
```

### 3. Create Database

For MySQL:
```sql
CREATE DATABASE golang_api_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

For PostgreSQL:
```sql
CREATE DATABASE golang_api_db;
```

### 4. Install Dependencies

```bash
go mod download
```

### 5. Run the Application

```bash
go run cmd/main.go
```

The API will be available at `http://localhost:8080`

## 📚 API Endpoints

### Authentication

- `POST /api/users/register` - Register a new user
- `POST /api/users/login` - Login user and get JWT token

### User Management (Protected Routes - Require JWT)

- `GET /api/users` - Get all users
- `GET /api/users/:id` - Get user by ID
- `PUT /api/users/:id` - Update user
- `DELETE /api/users/:id` - Delete user
- `POST /api/users/:id/change-password` - Change password

### Health Check

- `GET /api/health` - Check API health status

## 🔐 Authentication

All protected endpoints require a JWT token in the Authorization header:

```
Authorization: Bearer <your_jwt_token>
```

## 📁 Project Structure

```
golang-api-project/
│
├── cmd/
│   └── main.go                    # Application entry point
│
├── config/
│   └── database.go                # Database configuration & connection
│
├── controllers/
│   └── user_controller.go         # HTTP request handlers
│
├── models/
│   └── user.go                    # Data models & structures
│
├── repositories/
│   └── user_repository.go         # Data access layer
│
├── services/
│   └── user_service.go            # Business logic layer
│
├── routes/
│   └── routes.go                  # Route definitions
│
├── middleware/
│   └── auth_middleware.go         # JWT authentication middleware
│
├── utils/
│   └── helper.go                  # Utility functions & response helpers
│
├── docs/
│   └── api.md                     # API documentation
│
├── .env                           # Environment variables
├── .gitignore                     # Git ignore file
├── go.mod                         # Go module dependencies
├── go.sum                         # Dependency checksums
└── README.md                      # This file
```

## 📝 Example API Usage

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

### Get All Users
```bash
curl -X GET http://localhost:8080/api/users \
  -H "Authorization: Bearer <your_jwt_token>"
```

## 🔑 Key Features Explained

### 1. Clean Architecture
The project follows clean architecture principles with clear separation of concerns:
- **Controllers**: Handle HTTP requests/responses
- **Services**: Contain business logic
- **Repositories**: Handle database operations
- **Models**: Define data structures

### 2. JWT Authentication
- Secure token-based authentication
- Configurable token expiration
- Middleware-based route protection

### 3. Error Handling
Consistent error responses across the API with appropriate HTTP status codes.

### 4. Database Support
Support for both MySQL and PostgreSQL with automatic schema migration.

### 5. Input Validation
Request validation using Gin binding tags.

## 🛡 Security Features

- ✅ Password hashing with bcrypt
- ✅ JWT token authentication
- ✅ CORS protection
- ✅ Input validation
- ✅ Secure error responses

## 📊 Response Format

### Success Response
```json
{
  "success": true,
  "message": "Operation successful",
  "data": {}
}
```

### Error Response
```json
{
  "success": false,
  "message": "Error message",
  "error": "Detailed error description"
}
```

## 🚀 Building & Deployment

### Build Binary
```bash
go build -o golang-api cmd/main.go
```

### Cross-Platform Build

For Windows:
```bash
GOOS=windows GOARCH=amd64 go build -o golang-api.exe cmd/main.go
```

For Linux:
```bash
GOOS=linux GOARCH=amd64 go build -o golang-api cmd/main.go
```

For macOS:
```bash
GOOS=darwin GOARCH=amd64 go build -o golang-api cmd/main.go
```

## 📝 Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| DB_DRIVER | mysql | Database driver (mysql/postgres) |
| DB_HOST | localhost | Database host |
| DB_PORT | 3306 | Database port |
| DB_USER | root | Database user |
| DB_PASSWORD | - | Database password |
| DB_NAME | golang_api_db | Database name |
| SERVER_PORT | 8080 | Server port |
| JWT_SECRET | - | JWT signing secret |
| ENVIRONMENT | development | Environment type |

## 🐛 Troubleshooting

### Database Connection Error
- Check if MySQL/PostgreSQL is running
- Verify database credentials in `.env`
- Ensure database exists

### JWT Token Errors
- Verify token format: `Bearer <token>`
- Check token expiration
- Ensure JWT_SECRET is set correctly

### Port Already in Use
Change `SERVER_PORT` in `.env` file

## 📚 Further Reading

- [Go Documentation](https://golang.org/doc)
- [Gin Framework](https://gin-gonic.com)
- [GORM Documentation](https://gorm.io)
- [JWT Introduction](https://jwt.io)

## 🤝 Contributing

Contributions are welcome! Please feel free to submit pull requests.

## 📄 License

This project is licensed under the MIT License - see the LICENSE file for details.

## 👨‍💼 Author

**Your Name**
- Semester 6 - Special Topic Course
- University/Institution Name

## 🎓 Learning Objectives

By studying this project, you will learn:
- ✅ Golang basics and advanced concepts
- ✅ RESTful API design principles
- ✅ Clean architecture patterns
- ✅ Database integration with GORM
- ✅ JWT authentication implementation
- ✅ Error handling and validation
- ✅ Middleware pattern usage

## 📞 Support

For support or questions:
1. Check the [API Documentation](docs/api.md)
2. Review the code comments
3. Contact your instructor
4. Create an issue in the repository

---

**Happy Coding! 🚀**
