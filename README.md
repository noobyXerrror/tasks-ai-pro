# AI-Powered Task Management API

This project is a production-grade AI-Powered Task Management API built in Golang. It leverages the Fiber framework for high performance, PostgreSQL for data storage, and the OpenAI GPT-4o-mini API for its intelligent features.

## Features

- **User Management**: Secure user registration and login with JWT-based authentication.
- **Task Management**: Full CRUD functionality for tasks, including pagination, filtering, and sorting.
- **Smart Task Creation**: Create tasks from natural language input (e.g., "Prepare quarterly report by Friday 5pm").
- **Priority Suggestions**: AI-powered priority recommendations based on task context and due dates.
- **Task Breakdown**: Automatically decompose complex tasks into actionable subtasks.
- **Smart Search**: Perform natural language queries to find tasks (e.g., "What do I need to finish this week?").

## Tech Stack

- **Language**: Golang 1.21+
- **Framework**: Fiber v2
- **Database**: PostgreSQL with GORM
- **AI Integration**: Google Gemini API
- **Authentication**: JWT
- **Containerization**: Docker

## Architecture

The application follows a clean architecture pattern, separating concerns into three main layers:

1.  **Handlers**: Responsible for handling HTTP requests and responses.
2.  **Services**: Contains the core business logic of the application.
3.  **Repositories**: Manages data access and interaction with the database.

## API Documentation & Examples

You can test the API endpoints using the `cURL` examples below or by importing the Postman collection.

### Postman Collection

A full Postman collection is available to easily test all endpoints.

[**-> Download Postman Collection Here <-**](postman_collection.json)
*(You will need to create this file by exporting your collection from Postman and adding it to the root of your repository.)*

### cURL Examples

**Note**: Replace `YOUR_JWT_TOKEN` with the token you receive from the login endpoint.

### Authentication

**Register a new user**
```bash
curl -X POST http://localhost:8080/api/auth/register \
-H "Content-Type: application/json" \
-d '{"email": "test@example.com", "password": "password123"}'
```

**Login**
```bash
curl -X POST http://localhost:8080/api/auth/login \
-H "Content-Type: application/json" \
-d '{"email": "test@example.com", "password": "password123"}'
```

### AI-Powered Features (Requires Auth)

**Smart Task Creation**
```bash
curl -X POST http://localhost:8080/api/ai/parse-task \
-H "Content-Type: application/json" \
-H "Authorization: Bearer YOUR_JWT_TOKEN" \
-d '{"natural_text": "Prepare quarterly report by Friday 5pm"}'
```

**Suggest Priority**
```bash
curl -X POST http://localhost:8080/api/ai/suggest-priority \
-H "Content-Type: application/json" \
-H "Authorization: Bearer YOUR_JWT_TOKEN" \
-d '{"title": "Deploy critical security patch", "description": "A major vulnerability was found and needs to be patched on all production servers immediately.", "due_date": "2025-10-16T00:00:00Z"}'
```

## Setup

### Local Development

1.  Clone the repository.
2.  Create a `.env` file from the `.env.example` and fill in the required environment variables.
3.  Run `go mod tidy` to install the dependencies.
4.  Run `go run cmd/api/main.go` to start the application.

### Docker

1.  Clone the repository.
2.  Create a `.env` file from the `.env.example` and fill in the required environment variables.
3.  Run `docker-compose up --build` to start the application and the database.

### Cloud Deployment (e.g., Render, Railway, Fly.io)

1.  **Push to GitHub**: Ensure your project is in a public GitHub repository.
2.  **Choose a Platform**: Select a cloud provider like Render, Railway, or Fly.io.
3.  **Connect Repository**: Create a new service on your chosen platform and connect it to your GitHub repository.
4.  **Configure Build & Start Commands**:
    *   Build Command: `go build -o main ./cmd/api`
    *   Start Command: `./main`
5.  **Set Environment Variables**: In the platform's dashboard, set the following environment variables:
    *   `DATABASE_URL`: The connection string provided by your cloud database (e.g., Render's internal Postgres or an external provider like Neon/Supabase).
    *   `JWT_SECRET`: A strong, random secret key.
    *   `GEMINI_API_KEY`: Your Google Gemini API key.
    *   `PORT`: `8080` (or the port your application listens on).
    *   `ENV`: `production`
6.  **Deploy**: The platform will build and deploy your application, providing a public URL.

## Environment Variables

-   `DATABASE_URL`: The connection string for the PostgreSQL database.
-   `JWT_SECRET`: A secret key for signing JWT tokens.
-   `OPENAI_API_KEY`: Your API key for the OpenAI API.
-   `PORT`: The port on which the application will run.
-   `ENV`: The environment in which the application is running (e.g., `development`, `production`).

## Future Improvements

-   Task reminders (email/webhook)
-   Recurring tasks support
-   Task templates
-   Collaboration (share tasks)
-   Analytics dashboard
-   Export tasks (CSV/JSON)