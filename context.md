# Objective
Develop a Rate Limiter in Go (1.26.1) that works as a middleware to control the flow of requests to a web service.
The system must be able to limit traffic based on the requester’s IP address or an access token, using Redis for persistence and orchestration.

# Business Rules (Limiting Criteria)
The Rate Limiter must operate based on two main strategies:
1. IP-Based Limiting: Restricts the maximum number of requests per second from a single IP address.
2. Token-Based Limiting: Restricts the maximum number of requests per second based on a unique access token.

**Header**: The token must be provided in the header:
API_KEY: <TOKEN>

# Precedence (Golden Rule)
Token settings must override IP settings.
**Example:**
If the global IP limit is 10 req/s, but a specific token allows 100 req/s, the system must enforce the token limit (100 req/s).

# Behavior When Limit Is Exceeded
When the request limit is exceeded (either by IP or Token):
- HTTP Response: The server must immediately return Status Code 429
- Response Body: Must return exactly:
```
"you have reached the maximum number of requests or actions allowed within a certain time frame"
```
**Block Duration:** The offending IP or Token must be blocked for a configurable period (e.g., 5 minutes). During this time, all new requests must be rejected.

# Technical Requirements and Architecture
- Middleware
The Rate Limiter logic must be implemented as a middleware wrapping the web server.
- Persistence (Redis)
Request counting and time control data must be stored in a Redis database (using a Docker image).

# Design Pattern (Strategy)
You must implement the Strategy pattern for persistence. Although Redis is mandatory for this challenge, the architecture must allow easy replacement with another persistence mechanism in the future by simply changing the strategy implementation.

# Decoupling
The limiter’s business logic must be separated from the middleware logic.

# Configuration
All settings must be defined via environment variables (or a .env file in the root), including:
- Maximum requests per second
- Block duration (when limits are exceeded)
- Redis connection settings

# Deliverables
- Dockerfile for the application
- docker-compose.yaml that runs:
    - The application (on port 8080)
    - The Redis database

# Documentation (README)
- Explain how to configure the limiter
- Explain how to change strategies
- Explain how to run the project

# Automated Tests
Tests that demonstrate:
- The limiter’s effectiveness
- The precedence logic (Token > IP)