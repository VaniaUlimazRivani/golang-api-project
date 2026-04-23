# 🧪 API Testing Examples

Complete examples for testing all API endpoints using curl or Postman.

---

## 📋 Prerequisites

- API running on `http://localhost:8080`
- Database initialized and populated
- Valid JWT token from login response

---

## 1️⃣ Health Check

### Health Check
```bash
curl -X GET http://localhost:8080/api/health
```

**Response (200 OK):**
```json
{
  "status": "healthy",
  "message": "API is running"
}
```

---

## 2️⃣ Authentication Endpoints

### Register New User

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

**Request Body:**
```json
{
  "name": "John Doe",
  "email": "john@example.com",
  "password": "password123",
  "phone": "08123456789"
}
```

**Response (201 Created):**
```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "id": 3,
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "08123456789",
    "address": "",
    "is_active": true,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**Error Response (409 Conflict):**
```json
{
  "success": false,
  "message": "Conflict",
  "error": "email already registered"
}
```

---

### Login User

```bash
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

**Request Body:**
```json
{
  "email": "john@example.com",
  "password": "password123"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJleHAiOjE3MDU0MzIwMDAsImlhdCI6MTcwNTM0NTYwMCwidXNlcl9pZCI6M30.fLh4KzFr4xkjKxL5yFZY7...",
    "user": {
      "id": 3,
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "08123456789",
      "address": "",
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  }
}
```

**Save the token for next requests!**

---

## 3️⃣ User Management Endpoints (Protected)

### Get All Users

```bash
curl -X GET http://localhost:8080/api/users \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Users retrieved successfully",
  "data": [
    {
      "id": 1,
      "name": "Admin User",
      "email": "admin@example.com",
      "phone": "08123456789",
      "address": "Jakarta",
      "is_active": true,
      "created_at": "2024-01-10T10:30:00Z",
      "updated_at": "2024-01-10T10:30:00Z"
    },
    {
      "id": 3,
      "name": "John Doe",
      "email": "john@example.com",
      "phone": "08123456789",
      "address": "",
      "is_active": true,
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ]
}
```

---

### Get User by ID

```bash
curl -X GET http://localhost:8080/api/users/3 \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "User retrieved successfully",
  "data": {
    "id": 3,
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "08123456789",
    "address": "",
    "is_active": true,
    "created_at": "2024-01-15T10:30:00Z",
    "updated_at": "2024-01-15T10:30:00Z"
  }
}
```

**Error Response (404 Not Found):**
```json
{
  "success": false,
  "message": "Not Found",
  "error": "user not found"
}
```

---

### Update User

```bash
curl -X PUT http://localhost:8080/api/users/3 \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Updated",
    "phone": "08987654321",
    "address": "Surabaya"
  }'
```

**Request Body:**
```json
{
  "name": "John Updated",
  "phone": "08987654321",
  "address": "Surabaya"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "User updated successfully",
  "data": {
    "id": 3,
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

---

### Change Password

```bash
curl -X POST http://localhost:8080/api/users/3/change-password \
  -H "Authorization: Bearer YOUR_TOKEN_HERE" \
  -H "Content-Type: application/json" \
  -d '{
    "old_password": "password123",
    "new_password": "newpassword456"
  }'
```

**Request Body:**
```json
{
  "old_password": "password123",
  "new_password": "newpassword456"
}
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "Password changed successfully"
}
```

**Error Response (401 Unauthorized):**
```json
{
  "success": false,
  "message": "Unauthorized",
  "error": "invalid old password"
}
```

---

### Delete User

```bash
curl -X DELETE http://localhost:8080/api/users/3 \
  -H "Authorization: Bearer YOUR_TOKEN_HERE"
```

**Response (200 OK):**
```json
{
  "success": true,
  "message": "User deleted successfully"
}
```

---

## 🔐 Authentication Errors

### Missing Token

```bash
curl -X GET http://localhost:8080/api/users
```

**Response (401 Unauthorized):**
```json
{
  "success": false,
  "message": "Unauthorized",
  "error": "Missing authorization header"
}
```

### Invalid Token Format

```bash
curl -X GET http://localhost:8080/api/users \
  -H "Authorization: InvalidToken123"
```

**Response (401 Unauthorized):**
```json
{
  "success": false,
  "message": "Unauthorized",
  "error": "Invalid token format"
}
```

### Expired Token

```bash
curl -X GET http://localhost:8080/api/users \
  -H "Authorization: Bearer expired_token_here"
```

**Response (401 Unauthorized):**
```json
{
  "success": false,
  "message": "Unauthorized",
  "error": "Invalid token"
}
```

---

## 📝 Testing Workflow

### Step 1: Register User
```bash
# Store user data
EMAIL="john@example.com"
PASSWORD="password123"
```

### Step 2: Login
```bash
# Get token
TOKEN=$(curl -s -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d "{\"email\":\"$EMAIL\",\"password\":\"$PASSWORD\"}" \
  | grep -o '"token":"[^"]*' | cut -d'"' -f4)

echo "Token: $TOKEN"
```

### Step 3: Use Token in Requests
```bash
# Use token in API calls
curl -X GET http://localhost:8080/api/users \
  -H "Authorization: Bearer $TOKEN"
```

---

## 🧪 Postman Collection

### Import into Postman

Create a new collection with these requests:

1. **Health Check** - GET /api/health
2. **Register** - POST /api/users/register
3. **Login** - POST /api/users/login
4. **Get All Users** - GET /api/users
5. **Get User by ID** - GET /api/users/{{userId}}
6. **Update User** - PUT /api/users/{{userId}}
7. **Change Password** - POST /api/users/{{userId}}/change-password
8. **Delete User** - DELETE /api/users/{{userId}}

### Postman Environment Variables

Set these variables for reuse:

```json
{
  "base_url": "http://localhost:8080",
  "token": "your_jwt_token_here",
  "userId": 3
}
```

---

## 🔄 Common Testing Scenarios

### Scenario 1: Complete User Workflow

```bash
# 1. Register
curl -X POST http://localhost:8080/api/users/register \
  -H "Content-Type: application/json" \
  -d '{"name":"Test","email":"test@example.com","password":"pass123"}'

# 2. Login and get token
curl -X POST http://localhost:8080/api/users/login \
  -H "Content-Type: application/json" \
  -d '{"email":"test@example.com","password":"pass123"}'

# 3. Use token to update profile
curl -X PUT http://localhost:8080/api/users/4 \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"name":"Test Updated","address":"Jakarta"}'

# 4. Change password
curl -X POST http://localhost:8080/api/users/4/change-password \
  -H "Authorization: Bearer TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"old_password":"pass123","new_password":"newpass456"}'

# 5. Delete user
curl -X DELETE http://localhost:8080/api/users/4 \
  -H "Authorization: Bearer TOKEN"
```

---

## ✅ Checklist untuk Testing

- [ ] Health check endpoint works
- [ ] Register new user successfully
- [ ] Login returns valid token
- [ ] Get all users works with token
- [ ] Get user by ID works
- [ ] Update user information
- [ ] Change password successfully
- [ ] Delete user
- [ ] Error handling for missing token
- [ ] Error handling for invalid token
- [ ] Error handling for not found user
- [ ] Error handling for duplicate email

---

## 💡 Tips

- **Save Token**: Always save the token from login response
- **Use Valid IDs**: Make sure user ID exists before accessing
- **Update Payload**: Only include fields you want to update
- **Check Headers**: Always include `Authorization: Bearer` prefix
- **Content-Type**: Always set `Content-Type: application/json` for POST/PUT

---

For more details, see the API documentation in [docs/api.md](docs/api.md)
