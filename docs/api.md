# Golang API Documentation

## Overview
This is a comprehensive REST API built with Golang for User Management system with JWT authentication.

## Technology Stack
- **Framework**: Gin Web Framework
- **Database**: MySQL / PostgreSQL (GORM)
- **Authentication**: JWT (JSON Web Token)
- **Hashing**: bcrypt

## API Endpoints

### 1. Authentication Endpoints

#### Register User
```
POST /api/users/register
Content-Type: application/json

{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123",
  "phone": "08123456789"
}

Response (201):
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "08123456789",
    "is_active": true,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

#### Login User
```
POST /api/users/login
Content-Type: application/json

{
  "email": "john@example.com",
  "password": "password123"
}

Response (200):
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "08123456789",
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  }
}
```

### 2. User Management Endpoints (Protected)

#### Get All Users
```
GET /api/users
Authorization: Bearer {token}

Response (200):
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": [
    {
      "id": 1,
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "08123456789",
      "address": "Jakarta",
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

#### Get User by ID
```
GET /api/users/:id
Authorization: Bearer {token}

Response (200):
{
  "success": true,
  "message": "User retrieved successfully",
  "data": {
    "id": 1,
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "08123456789",
    "address": "Jakarta",
    "is_active": true,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

#### Update User
```
PUT /api/users/:id
Content-Type: application/json
Authorization: Bearer {token}

{
  "name": "John Updated",
  "phone": "08987654321",
  "address": "Surabaya"
}

Response (200):
{
  "success": true,
  "message": "User updated successfully",
  "data": {
    "id": 1,
    "name": "John Updated",
    "email": "john@example.com",
    "phone": "08987654321",
    "address": "Surabaya",
    "is_active": true,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T11:45:00Z"
  }
}
```

#### Delete User
```
DELETE /api/users/:id
Authorization: Bearer {token}

Response (200):
{
  "success": true,
  "message": "User deleted successfully"
}
```

#### Change Password
```
POST /api/users/:id/change-password
Content-Type: application/json
Authorization: Bearer {token}

{
  "old_password": "password123",
  "new_password": "newpassword456"
}

Response (200):
{
  "success": true,
  "message": "Password changed successfully"
}
```

### 3. Health Check
```
GET /api/health

Response (200):
{
  "status": "healthy",
  "message": "API is running"
}
```

## Setup & Installation

### Prerequisites
- Go 1.21+
- MySQL 5.7+ / PostgreSQL 12+
- Git

### Installation Steps

1. **Clone the repository**
```bash
git clone https://github.com/yourusername/golang-api-project.git
cd golang-api-project
```

2. **Setup Environment Variables**
Create `.env` file in the root directory:
```
DB_DRIVER=mysql
DB_HOST=localhost
DB_PORT=3306
DB_USER=root
DB_PASSWORD=
DB_NAME=golang_api_db

SERVER_PORT=8080
SERVER_HOST=0.0.0.0

JWT_SECRET=your_secret_key_change_in_production
JWT_EXPIRATION=24h

ENVIRONMENT=development
```

3. **Install Dependencies**
```bash
go mod download
```

4. **Create Database**
```sql
CREATE DATABASE golang_api_db CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

5. **Run the Application**
```bash
go run cmd/main.go
```

The API will be running at `http://localhost:8080`

## Project Structure

```
golang-api-project/
├── cmd/
│   └── main.go                    # Entry point
├── config/
│   └── database.go                # Database connection
├── controllers/
│   └── user_controller.go         # HTTP handlers
├── models/
│   └── user.go                    # Data models
├── repositories/
│   └── user_repository.go         # Data access layer
├── services/
│   └── user_service.go            # Business logic
├── routes/
│   └── routes.go                  # Route definitions
├── middleware/
│   └── auth_middleware.go         # JWT authentication
├── utils/
│   └── helper.go                  # Helper functions
├── docs/
│   └── api.md                     # This file
├── .env                           # Environment variables
├── go.mod                         # Go module file
├── go.sum                         # Dependency checksums
└── README.md                      # Project readme
```

## Error Handling

All API responses follow a consistent error format:

```json
{
  "success": false,
  "message": "Error message",
  "error": "Detailed error description"
}
```

### HTTP Status Codes
- `200 OK` - Successful request
- `201 Created` - Resource created successfully
- `400 Bad Request` - Invalid request data
- `401 Unauthorized` - Missing or invalid authentication
- `404 Not Found` - Resource not found
- `409 Conflict` - Resource already exists (duplicate email)
- `500 Internal Server Error` - Server error

## Features

✅ User Registration with Email Validation
✅ User Login with JWT Token
✅ CRUD Operations for Users
✅ Password Hashing with bcrypt
✅ JWT Authentication
✅ CORS Support
✅ Error Handling
✅ Database Migration with GORM
✅ Support for MySQL and PostgreSQL
✅ Environment Configuration

## Security Features

- Passwords are hashed using bcrypt
- JWT tokens for secure API access
- CORS protection
- Input validation
- Error handling without exposing sensitive info

## Future Enhancements

- [ ] Email verification
- [ ] Password reset functionality
- [ ] User roles and permissions
- [ ] API rate limiting
- [ ] Logging and monitoring
- [ ] Unit tests
- [ ] Integration tests
- [ ] API documentation with Swagger

## License

This project is licensed under the MIT License.

## Author

Your Name - Semester 6 Assignment

## Contact

For questions or support, please contact your instructor.
