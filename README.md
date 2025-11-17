# Category REST API

A comprehensive RESTful API for managing categories built with Go, using clean architecture principles with layered design (Controller → Service → Repository).

## Features

- ✅ Full CRUD operations (Create, Read, Update, Delete)
- ✅ Clean Architecture with layered design
- ✅ PostgreSQL database integration with transactions
- ✅ Input validation using go-playground/validator
- ✅ Proper error handling and HTTP status codes
- ✅ JSON API responses
- ✅ Panic recovery middleware
- ✅ OpenAPI 3.0 specification included

## Tech Stack

- **Language**: Go 1.25.2
- **Framework**: HttpRouter
- **Database**: PostgreSQL
- **Validation**: go-playground/validator
- **Architecture**: Clean Architecture (Controller → Service → Repository)

## Project Structure

```
gorestapi-2/
├── main.go                 # Application entry point
├── database.sql            # Database schema
├── apispec.json           # OpenAPI 3.0 specification
├── go.mod                 # Go modules
├── go.sum                 # Go modules checksum
├── app/
│   ├── database.go        # Database connection setup
│   └── router.go          # HTTP router configuration
├── controller/
│   ├── category_controller.go      # Controller interface
│   └── category_controller_impl.go # Controller implementation
├── service/
│   ├── category_service.go      # Service interface
│   └── category_service_impl.go # Service implementation
├── repository/
│   ├── category_repository.go      # Repository interface
│   └── category_repository_impl.go # Repository implementation
├── model/
│   ├── domain/
│   │   └── category.go             # Domain model
│   └── web/
│       ├── category_create_request.go
│       ├── category_update_request.go
│       ├── category_response.go
│       └── web_response.go
├── helper/
│   ├── error.go           # Error handling utilities
│   ├── json.go            # JSON utilities
│   ├── model.go           # Model conversion utilities
│   └── tx.go              # Transaction utilities
└── exception/
    ├── error_handler.go   # Global error handler
    └── not_found_error.go # Custom not found error
```

## Prerequisites

- Go 1.25.2 or higher
- PostgreSQL 12 or higher
- Git

## Installation & Setup

### 1. Clone the repository
```bash
git clone <repository-url>
cd gorestapi-2
```

### 2. Install dependencies
```bash
go mod download
```

### 3. Set up PostgreSQL database

Use the provided setup script to create the database and user:

```bash
# Make the script executable and run it
chmod +x setup_postgres.sh
./setup_postgres.sh
```

Or manually set up PostgreSQL:

```bash
# Connect as postgres superuser
psql -U postgres

# Create user and database
CREATE USER admin WITH PASSWORD 'password123';
ALTER USER admin CREATEDB;
CREATE DATABASE gorestfull OWNER admin;

# Run the schema
psql -U admin -d gorestfull -f database.sql
```

### 4. Configure environment variables

The application uses environment variables for configuration. Copy the example environment file and customize it:

```bash
cp .env.example .env
```

Edit the `.env` file with your database and server configuration:

```bash
# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=admin
DB_PASSWORD=your_password
DB_NAME=gorestfull
DB_SSLMODE=disable

# Server Configuration
SERVER_HOST=localhost
SERVER_PORT=3001
```

### 5. Run the application
```bash
go run main.go
```

The server will start on `http://localhost:3001` (or whatever port you configured in `.env`)

## API Endpoints

### Base URL
```
http://localhost:3000/api
```

### Categories

#### 1. Get All Categories
- **Method**: `GET`
- **Endpoint**: `/api/categories`
- **Description**: Retrieve all categories
- **Response**: 200 OK

**Example Request:**
```bash
curl -X GET http://localhost:3000/api/categories
```

**Example Response:**
```json
{
  "code": 200,
  "status": "success",
  "data": [
    {
      "id": 1,
      "name": "Electronics"
    },
    {
      "id": 2,
      "name": "Books"
    }
  ]
}
```

#### 2. Get Category by ID
- **Method**: `GET`
- **Endpoint**: `/api/categories/{id}`
- **Description**: Retrieve a specific category by ID
- **Parameters**:
  - `id` (path): Category ID (integer)
- **Response**: 200 OK / 404 Not Found

**Example Request:**
```bash
curl -X GET http://localhost:3000/api/categories/1
```

**Example Response (Success):**
```json
{
  "code": 200,
  "status": "success",
  "data": {
    "id": 1,
    "name": "Electronics"
  }
}
```

**Example Response (Not Found):**
```json
{
  "code": 404,
  "status": "NOT FOUND",
  "data": "Category not found"
}
```

#### 3. Create Category
- **Method**: `POST`
- **Endpoint**: `/api/categories`
- **Description**: Create a new category
- **Request Body**:
  ```json
  {
    "name": "New Category"
  }
  ```
- **Validation**:
  - `name`: Required, string, max 100 characters
- **Response**: 201 Created / 400 Bad Request

**Example Request:**
```bash
curl -X POST http://localhost:3000/api/categories \
  -H "Content-Type: application/json" \
  -d '{"name": "New Category"}'
```

**Example Response:**
```json
{
  "code": 201,
  "status": "success",
  "data": {
    "id": 3,
    "name": "New Category"
  }
}
```

#### 4. Update Category
- **Method**: `PUT`
- **Endpoint**: `/api/categories/{id}`
- **Description**: Update an existing category
- **Parameters**:
  - `id` (path): Category ID (integer)
- **Request Body**:
  ```json
  {
    "name": "Updated Category Name"
  }
  ```
- **Validation**:
  - `name`: Required, string, max 100 characters, min 3 characters
- **Response**: 200 OK / 400 Bad Request / 404 Not Found

**Example Request:**
```bash
curl -X PUT http://localhost:3000/api/categories/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Updated Electronics"}'
```

**Example Response:**
```json
{
  "code": 200,
  "status": "success",
  "data": {
    "id": 1,
    "name": "Updated Electronics"
  }
}
```

#### 5. Delete Category
- **Method**: `DELETE`
- **Endpoint**: `/api/categories/{id}`
- **Description**: Delete a category by ID
- **Parameters**:
  - `id` (path): Category ID (integer)
- **Response**: 200 OK / 404 Not Found

**Example Request:**
```bash
curl -X DELETE http://localhost:3000/api/categories/1
```

**Example Response:**
```json
{
  "code": 200,
  "status": "success"
}
```

## Error Handling

The API uses consistent error response format:

### Validation Error (400 Bad Request)
```json
{
  "code": 400,
  "status": "BAD REQUEST",
  "data": "validation error message"
}
```

### Not Found Error (404 Not Found)
```json
{
  "code": 404,
  "status": "NOT FOUND",
  "data": "Category not found"
}
```

### Internal Server Error (500 Internal Server Error)
```json
{
  "code": 500,
  "status": "INTERNAL SERVER ERROR",
  "data": "error details"
}
```

## Testing the API

### Using cURL

1. **Get all categories:**
```bash
curl http://localhost:3000/api/categories
```

2. **Create a category:**
```bash
curl -X POST http://localhost:3000/api/categories \
  -H "Content-Type: application/json" \
  -d '{"name": "Test Category"}'
```

3. **Get category by ID:**
```bash
curl http://localhost:3000/api/categories/1
```

4. **Update a category:**
```bash
curl -X PUT http://localhost:3000/api/categories/1 \
  -H "Content-Type: application/json" \
  -d '{"name": "Updated Test Category"}'
```

5. **Delete a category:**
```bash
curl -X DELETE http://localhost:3000/api/categories/1
```

### Using Postman

Import the `apispec.json` file into Postman to automatically create a collection with all endpoints and example requests.

## Architecture Overview

### Clean Architecture Layers

1. **Controller Layer** (`controller/`)
   - Handles HTTP requests/responses
   - Input validation and serialization
   - Routes requests to appropriate services

2. **Service Layer** (`service/`)
   - Business logic implementation
   - Transaction management
   - Data validation
   - Error handling

3. **Repository Layer** (`repository/`)
   - Data access layer
   - Database operations
   - SQL queries

4. **Model Layer** (`model/`)
   - Domain models (`domain/`)
   - Web request/response models (`web/`)

5. **Helper Layer** (`helper/`)
   - Utility functions
   - JSON serialization
   - Error handling
   - Transaction management

6. **Exception Layer** (`exception/`)
   - Custom error types
   - Global error handling

### Dependency Injection

The application uses dependency injection to wire components together:

```
Controller → Service → Repository → Database
```

This allows for:
- Easy testing with mocks
- Loose coupling between layers
- Flexible component replacement

## Database Schema

```sql
-- PostgreSQL schema
CREATE TABLE category (
    id SERIAL PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_name ON category (name);
```

## Configuration

The application uses environment variables for configuration. Create a `.env` file based on `.env.example`:

### Environment Variables

```bash
# Database Configuration
DB_HOST=localhost          # Database host
DB_PORT=5432              # Database port
DB_USER=admin             # Database username
DB_PASSWORD=your_password # Database password
DB_NAME=gorestfull        # Database name
DB_SSLMODE=disable        # SSL mode for PostgreSQL

# Server Configuration
SERVER_HOST=localhost     # Server host
SERVER_PORT=3001         # Server port
```

### Database Configuration

The database connection is automatically configured using the environment variables above. The connection string is built dynamically in `app/database.go`.

### Server Configuration

The server automatically uses the `SERVER_HOST` and `SERVER_PORT` environment variables. Default values are provided if not specified.

## Development

### Running Tests
```bash
go test ./...
```

### Building for Production
```bash
go build -o category-api main.go
```

### Code Formatting
```bash
go fmt ./...
```

### Dependency Management
```bash
go mod tidy
go mod verify
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make your changes
4. Add tests if applicable
5. Submit a pull request

## License

This project is licensed under the MIT License - see the LICENSE file for details.

## API Specification

For detailed API documentation, see `apispec.json` (OpenAPI 3.0 format) or import it into tools like Swagger UI or Postman.

## Support

For questions or issues, please create an issue in the repository or contact the development team.
