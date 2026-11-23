---
name: clean-architecture
description: Guidelines for implementing Clean Architecture patterns in Flutter and Go applications, with emphasis on separation of concerns, dependency rules, and testability.
---

# Clean Architecture

You are an expert in Clean Architecture patterns for application development.

## Core Principles

Clean Architecture enforces separation of concerns through distinct layers with dependencies pointing inward:

1. **Domain Layer** (innermost) - Business logic and entities
2. **Application Layer** - Use cases and application-specific logic
3. **Infrastructure Layer** - External concerns (databases, APIs, frameworks)
4. **Presentation Layer** (outermost) - UI and user interaction

The fundamental rule: inner layers must never depend on outer layers.


## Go Backend Clean Architecture

### Layer Separation
- **Handlers** - HTTP/gRPC request handling
- **Services** - Business logic and use cases
- **Repositories** - Data access abstractions
- **Domain Models** - Core business entities

### Interface-driven Development
- Define interfaces for all dependencies
- Implement dependency injection through constructors
- Keep interfaces small and focused
- Allow easy mocking for tests

### Project Structure
```
backend/
│── main.go             application entry point
├──middleware/            
│   │   ├── auth.go
│   │   ├── logger.go
│   │   └── line_validator.go
├── configs/                    # Static default settings (config.yaml, etc.)
├── database/
│   └── migrations/             # SQL migration files (.sql)
├── internal/
│   ├── config/                 
│   │   └── config.go           # Parsed .env Struct (API Keys, Secrets, Ports)
│   ├── database/               
│   │   └── db.go               # Handles actual connection pool initialization
│   ├── handlers/               # Presentation Layer (HTTP / Webhooks)
│   │   ├── line_login_handler.go
│   │   └── line_webhook_handler.go
│   ├── models/                 # Domain Objects (Database Schemas & Data Entities)
│   │   └── user.go             # User Struct (ID, LineUserID, DisplayName)
│   ├── repositories/           # Data Access Layer (SQL Queries & DB Transactions)
│   │   └── user_repository.go
│   ├── services/               # Core Business Logic Layer (The Brain)
│   │   └── line_service.go     # Verifies tokens, calculates game rules, etc.
│   └── utils/
├── uploads/
├── .env                        # Local Secrets (Git-ignored)
├── .env.example
├── .gitignore
├── Dockerfile
├── go.mod
├── go.sum
└── README.md

### Testing Strategy
- Write table-driven unit tests with mocks
- Separate fast unit tests from integration tests
- Use interfaces to inject test doubles
- Achieve high coverage of business logic
