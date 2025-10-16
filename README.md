# Order Bill Management Backend API

A RESTful API built with Go and Gin framework for managing order billing operations. Features user authentication, JWT tokens, and MongoDB integration.

## 🚀 Features

- **User Authentication**: Register, login, logout with JWT tokens
- **Password Security**: Bcrypt password hashing
- **Database**: MongoDB integration with proper data models
- **API Documentation**: RESTful endpoints with proper HTTP status codes
- **CORS Support**: Cross-origin resource sharing enabled
- **Docker Support**: Containerized deployment ready
- **Environment Configuration**: Flexible configuration management

## 📋 API Endpoints

### Authentication
- `POST /api/v1/users/register` - Register a new user
- `POST /api/v1/users/login` - User login
- `POST /api/v1/users/logout` - User logout
- `POST /api/v1/users/test-hash` - Test password hash (debug)

## 🛠️ Tech Stack

- **Language**: Go 1.21+
- **Framework**: Gin Web Framework
- **Database**: MongoDB
- **Authentication**: JWT (JSON Web Tokens)
- **Password Hashing**: Bcrypt
- **Containerization**: Docker & Docker Compose

## 📦 Prerequisites

- Go 1.21 or higher
- MongoDB 4.4 or higher
- Docker (optional, for containerized deployment)

## 🚀 Quick Start

### Option 1: Local Development

1. **Clone the repository**
   ```bash
   git clone <your-repo-url>
   cd orderbill_backend
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Set up environment variables**
   ```bash
   cp env.example .env
   # Edit .env with your configuration
   ```

4. **Start MongoDB**
   ```bash
   # Using Docker
   docker run -d --name mongodb -p 27017:27017 mongo:7.0
   
   # Or install MongoDB locally
   ```

5. **Run the application**
   ```bash
   go run ./cmd/api
   ```

The API will be available at `http://localhost:8081`

### Option 2: Docker Deployment

1. **Clone and navigate to the project**
   ```bash
   git clone <your-repo-url>
   cd orderbill_backend
   ```

2. **Start with Docker Compose**
   ```bash
   docker-compose up -d
   ```

3. **Check logs**
   ```bash
   docker-compose logs -f api
   ```

## 🔧 Configuration

Create a `.env` file based on `env.example`:

```env
PORT=8081
GIN_MODE=debug
MONGO_URI=mongodb://localhost:27017
DB_NAME=billmanagementsystem
USER_COLLECTION=users
JWT_SECRET=your-super-secret-key-change-in-production
TOKEN_EXPIRY_HOURS=24
ENVIRONMENT=development
```

## 📝 API Usage Examples

### Register a User
```bash
curl -X POST http://localhost:8081/api/v1/users/register \
  -H "Content-Type: application/json" \
  -d '{
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "1234567890",
    "password": "password123",
    "confirm_password": "password123"
  }'
```

### Login
```bash
curl -X POST http://localhost:8081/api/v1/users/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john@example.com",
    "password": "password123"
  }'
```

### Response Format
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "user": {
    "id": "user_id",
    "name": "John Doe",
    "email": "john@example.com",
    "phone": "1234567890",
    "created_at": "2025-01-16T12:00:00Z",
    "updated_at": "2025-01-16T12:00:00Z"
  }
}
```

## 🏗️ Project Structure

```
orderbill_backend/
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go           # Configuration management
│   ├── database/
│   │   └── mongodb.go          # Database connection
│   ├── handlers/
│   │   └── user_handler.go     # HTTP handlers
│   ├── middleware/
│   │   └── cors.go             # CORS middleware
│   ├── models/
│   │   └── user.go             # Data models
│   ├── repository/
│   │   └── user_repository.go  # Data access layer
│   ├── routes/
│   │   └── routes.go           # Route definitions
│   └── service/
│       ├── user_service.go     # Business logic
│       └── user_service_test.go
├── docker-compose.yml          # Docker services
├── Dockerfile                  # Container definition
├── go.mod                      # Go module file
├── go.sum                      # Go dependencies checksum
├── env.example                 # Environment variables template
└── README.md                   # This file
```

## 🧪 Testing

Run tests:
```bash
go test ./...
```

Run tests with coverage:
```bash
go test -cover ./...
```

## 🚀 Deployment

### Railway
1. Connect your GitHub repository to Railway
2. Set environment variables in Railway dashboard
3. Deploy automatically on push

### Render
1. Connect your GitHub repository to Render
2. Configure build settings:
   - Build Command: `go build -o main ./cmd/api`
   - Start Command: `./main`
3. Set environment variables
4. Deploy

### Heroku
1. Create Heroku app
2. Set environment variables
3. Deploy using Heroku Git

### VPS/Cloud Server
1. Clone repository on server
2. Set up environment variables
3. Use systemd service or PM2 for process management
4. Use Nginx as reverse proxy (optional)

## 🔒 Security Considerations

- Change default JWT secret in production
- Use HTTPS in production
- Implement rate limiting
- Add input validation middleware
- Use environment variables for sensitive data
- Regularly update dependencies

## 🤝 Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 📞 Support

For support, email your-email@example.com or create an issue in the repository.

---

**Happy Coding! 🎉**