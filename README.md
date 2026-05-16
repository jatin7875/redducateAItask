# Golang Backend Authentication System

A complete backend authentication system built using Golang, Gin framework, and SQLite database. This project demonstrates clean architecture, JWT-based authentication, and role-based access control (RBAC), making it ideal for learning or as an internship assignment base.

## Features
- **Golang & Gin Framework:** Fast and lightweight HTTP web framework.
- **SQLite & GORM:** Easy-to-use ORM with auto-migration for SQLite database.
- **JWT Authentication:** Secure user sessions using JSON Web Tokens.
- **Password Hashing:** Passwords are encrypted using `bcrypt`.
- **Role-Based Access Control (RBAC):** API route protection based on user roles (`admin` vs `user`).
- **Environment Variables:** Configuration management using `.env` files.
- **Default Admin User:** Automatically provisions a default admin user on startup.

---

## Technical Flow Explanations

### 1. Authentication Flow
When a user signs up, their password is computationally hashed using `bcrypt` before being stored in the database. During login, the server compares the submitted plaintext password against the stored bcrypt hash. If they match, the server generates a JSON Web Token (JWT) containing the user's ID and role, signs it with a secret key, and sends it back to the client.

### 2. JWT Flow & Route Protection
A JWT token is a string consisting of three parts: Header, Payload, and Signature. 
When accessing a protected route (like `/profile`), the client must send this token in the `Authorization` header (`Bearer <token>`). The server uses the `AuthMiddleware` to parse and validate the signature of the token using the secret key. If valid, it extracts the user's ID and role and attaches it to the request context. 

If the route is restricted to admins (like `/users`), a second middleware `RoleMiddleware` checks if the role attached to the request context is exactly `admin`.

---

## Folder Structure
```text
project/
 ├── main.go             # Entry point of the application
 ├── config/             # Configuration and environment variable loader
 ├── database/           # SQLite database connection and auto-migration
 ├── models/             # Database schema representations (User struct)
 ├── controllers/        # API route handlers (logic for Auth and User)
 ├── middleware/         # JWT and Role validation middlewares
 ├── routes/             # Gin router setup and endpoint grouping
 ├── utils/              # Helper functions (JWT, bcrypt, JSON responses)
 ├── .env                # Environment variables configuration
 ├── go.mod              # Go module dependencies
 └── README.md           # Project documentation
```

---

## Setup & Running the Project

### Prerequisites
- Install [Go (Golang)](https://golang.org/dl/)
- Git

### 1. Install Dependencies
Open a terminal in the project directory and run the following command to download all required packages:
```bash
go mod tidy
```
*(Or manually install them if `go.mod` is not fully populated:)*
```bash
go get github.com/gin-gonic/gin gorm.io/gorm gorm.io/driver/sqlite golang.org/x/crypto/bcrypt github.com/golang-jwt/jwt/v5 github.com/joho/godotenv
```

### 2. Environment Configuration
The `.env` file is already created with default values:
```env
PORT=8080
DB_NAME=auth.db
JWT_SECRET=my_super_secret_jwt_key_for_internship_assignment
```

### 3. Run the Server
```bash
go run main.go
```
The server will start on `http://localhost:8080`.
The database `auth.db` will be auto-created.
A default admin user is automatically inserted:
- **Email:** `admin@example.com`
- **Password:** `admin123`

---

## API Endpoints & Sample Requests

### 1. Signup (POST `/signup`)
Registers a new user.
```bash
curl -X POST http://localhost:8080/signup \
-H "Content-Type: application/json" \
-d '{"name": "John Doe", "email": "john@example.com", "password": "password123"}'
```

### 2. Login (POST `/login`)
Authenticates a user and returns a JWT token.
```bash
curl -X POST http://localhost:8080/login \
-H "Content-Type: application/json" \
-d '{"email": "john@example.com", "password": "password123"}'
```
*(Save the `token` from the response for the next requests)*

### 3. Get Profile (GET `/profile`)
**Protected:** Requires valid JWT. Returns the logged-in user's details.
```bash
curl -X GET http://localhost:8080/profile \
-H "Authorization: Bearer YOUR_JWT_TOKEN_HERE"
```

### 4. Get All Users (GET `/users`)
**Protected & Restricted:** Requires valid JWT AND `admin` role. Returns all users.
```bash
curl -X GET http://localhost:8080/users \
-H "Authorization: Bearer ADMIN_JWT_TOKEN_HERE"
```
*(You can get an admin token by logging in with `admin@example.com` / `admin123`)*

---

## Postman Collection
A `postman_collection.json` file is included in the project directory. You can import this directly into Postman to test all the API endpoints easily.
