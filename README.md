# 🎵 Spotify Clone - Authentication Service

A modern, scalable authentication microservice for a Spotify-like music streaming application built with Go, PostgreSQL, and designed for Qt Quick frontend integration.

## 🚀 Features

- **JWT Authentication**: Secure token-based authentication with access tokens
- **User Management**: Registration, login, profile management
- **Database Integration**: PostgreSQL with GORM for robust data persistence
- **RESTful API**: Clean REST endpoints with proper HTTP status codes
- **CORS Support**: Pre-configured for Qt Quick frontend integration
- **Auto Migration**: Database schema automatically managed
- **Health Checks**: Built-in health monitoring endpoints
- **Middleware Support**: Authentication, CORS, and logging middleware
- **Security**: Password hashing with bcrypt

## 🏗️ Architecture

This project follows a clean architecture pattern with clear separation of concerns:

```
spotify-clone/
├── cmd/
│   └── auth-service/           # Application entry point
│       └── main.go
├── internal/
│   ├── auth/                   # Authentication business logic
│   │   └── service.go
│   ├── database/               # Database configuration and migrations
│   │   ├── database.go
│   │   └── migrations.go
│   ├── handlers/               # HTTP request handlers
│   │   └── auth.go
│   ├── middleware/             # HTTP middleware
│   │   └── auth.go
│   └── models/                 # Data models
│       ├── user.go
│       ├── music.go
│       ├── playlist.go
│       ├── social.go
│       ├── chat.go
│       └── media.go
├── pkg/
│   └── config/                 # Configuration management
│       └── config.go
├── go.mod
├── go.sum
└── README.md
```

## 🛠️ Tech Stack

- **Language**: Go 1.23+
- **Framework**: Gorilla Mux for routing
- **Database**: PostgreSQL with GORM ORM
- **Authentication**: JWT tokens with golang-jwt/jwt/v5
- **Security**: bcrypt for password hashing
- **Configuration**: Environment variables

## 📋 Prerequisites

- Go 1.23 or higher
- PostgreSQL 12 or higher
- Git

## 🚀 Quick Start

### 1. Clone the Repository

```bash
git clone https://github.com/Easlkad/Spotify.git
cd spotify-clone
```

### 2. Install Dependencies

```bash
go mod tidy
```

### 3. Database Setup

Create a PostgreSQL database:

```sql
CREATE DATABASE Spotify;
CREATE USER postgres WITH ENCRYPTED PASSWORD 'admin';
GRANT ALL PRIVILEGES ON DATABASE Spotify TO postgres;
```

### 4. Environment Configuration

Create a `.env` file in the root directory:

```env
# Server Configuration
SERVER_HOST=localhost
SERVER_PORT=8080
SERVER_READ_TIMEOUT=10s
SERVER_WRITE_TIMEOUT=10s

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=postgres
DB_PASSWORD=admin
DB_NAME=Spotify
DB_SSLMODE=disable
DB_MAX_IDLE_CONNS=10
DB_MAX_OPEN_CONNS=100
DB_CONN_MAX_LIFETIME=1h

# JWT Configuration
JWT_SECRET=your-super-secret-jwt-key-change-in-production
JWT_ACCESS_DURATION=15m
JWT_REFRESH_DURATION=168h

# CORS Configuration (automatically configured for Qt Quick)
CORS_ALLOWED_ORIGINS=http://localhost:3000,http://localhost:8080

# Redis Configuration (for future caching)
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0

# AWS Configuration (for future media storage)
AWS_REGION=us-east-1
AWS_ACCESS_KEY_ID=
AWS_SECRET_ACCESS_KEY=
AWS_S3_BUCKET=spotify-clone-music
AWS_CLOUDFRONT_URL=
```

### 5. Run the Application

```bash
go run cmd/auth-service/main.go
```

The server will start on `http://localhost:8080`

## 📚 API Documentation

### Base URL
```
http://localhost:8080/api/v1/auth
```

### Public Endpoints

#### Health Check
```http
GET /health
```

**Response:**
```json
{
  "success": true,
  "message": "Auth service is healthy",
  "service": "spotify-clone-auth"
}
```

#### User Registration
```http
POST /register
Content-Type: application/json

{
  "username": "johndoe",
  "email": "john@example.com",
  "password": "securepassword123"
}
```

**Response:**
```json
{
  "success": true,
  "message": "User registered successfully",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "johndoe",
    "email": "john@example.com",
    "premium": false
  }
}
```

#### User Login
```http
POST /login
Content-Type: application/json

{
  "username": "johndoe",
  "password": "securepassword123"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Login successful",
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": 1,
    "username": "johndoe",
    "email": "john@example.com",
    "premium": false
  }
}
```

### Protected Endpoints

All protected endpoints require the `Authorization` header:
```
Authorization: Bearer YOUR_JWT_TOKEN
```

#### Get User Profile
```http
GET /profile
Authorization: Bearer YOUR_JWT_TOKEN
```

#### Validate Token
```http
GET /validate
Authorization: Bearer YOUR_JWT_TOKEN
```

#### Logout
```http
POST /logout
Authorization: Bearer YOUR_JWT_TOKEN
```

#### Get User by ID
```http
GET /user/{id}
Authorization: Bearer YOUR_JWT_TOKEN
```

## 🎯 Qt Quick Integration

This API is specifically designed for Qt Quick/QML frontend integration. Here's a simple example:

### C++ HTTP Service (Recommended)

```cpp
// httpservice.h
#include <QNetworkAccessManager>
#include <QJsonObject>

class HttpService : public QObject {
    Q_OBJECT
public:
    Q_INVOKABLE void login(const QString &username, const QString &password);
    Q_INVOKABLE void registerUser(const QString &username, const QString &email, const QString &password);
    
signals:
    void loginSuccess(const QString &token, const QJsonObject &user);
    void loginFailed(const QString &error);
};
```

### QML Usage

```qml
// LoginPage.qml
import QtQuick 2.15
import QtQuick.Controls 2.15

Page {
    Connections {
        target: httpService
        onLoginSuccess: function(token, user) {
            console.log("Login successful!")
            // Store token and navigate to main page
        }
    }
    
    Button {
        text: "Login"
        onClicked: httpService.login(usernameField.text, passwordField.text)
    }
}
```

## 🧪 Testing

### Test Health Endpoint
```bash
curl http://localhost:8080/api/v1/auth/health
```

### Test Registration
```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","email":"test@example.com","password":"password123"}'
```

### Test Login
```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"testuser","password":"password123"}'
```

## 🔧 Configuration

The application uses environment variables for configuration. Key configurations include:

- **Server**: Host, port, timeouts
- **Database**: Connection details, pool settings
- **JWT**: Secret key, token durations
- **CORS**: Allowed origins for frontend integration
- **Services**: URLs for future microservices

## 🚧 Roadmap

Future planned features:

- [ ] Music streaming service
- [ ] Playlist management service  
- [ ] Social features service
- [ ] Chat/messaging service
- [ ] Recommendation engine
- [ ] Media storage with AWS S3
- [ ] Redis caching layer
- [ ] Real-time notifications
- [ ] Analytics service
- [ ] Search functionality

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📝 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🆘 Support

If you encounter any issues or have questions:

1. Check the [Issues](https://github.com/yourusername/spotify-clone/issues) page
2. Create a new issue with detailed information
3. Join our community discussions

## 🏆 Acknowledgments

- Built with [Go](https://golang.org/)
- Database management with [GORM](https://gorm.io/)
- HTTP routing with [Gorilla Mux](https://github.com/gorilla/mux)
- JWT implementation with [golang-jwt](https://github.com/golang-jwt/jwt)
- Designed for [Qt Quick](https://doc.qt.io/qt-6/qtquick-index.html) integration

---

⭐ **Star this repo if you find it helpful!**
