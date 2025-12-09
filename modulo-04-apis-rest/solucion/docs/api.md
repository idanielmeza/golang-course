# Task Management API Documentation

## Base URL
```
http://localhost:8080/api/v1
```

## Authentication

The API uses JWT tokens for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <token>
```

## Common Response Format

### Success Response
```json
{
    "success": true,
    "data": {
        // Response data
    },
    "meta": {
        "page": 1,
        "per_page": 20,
        "total": 100,
        "total_pages": 5,
        "request_id": "req-123"
    }
}
```

### Error Response
```json
{
    "success": false,
    "error": {
        "code": "ERROR_CODE",
        "message": "Human readable error message",
        "details": {
            // Additional error details
        }
    },
    "meta": {
        "request_id": "req-123"
    }
}
```

## Endpoints

### Authentication

#### Register
```http
POST /auth/register
Content-Type: application/json

{
    "name": "John Doe",
    "email": "john@example.com",
    "password": "SecureP@ss123"
}
```

Response:
```json
{
    "success": true,
    "data": {
        "user": {
            "id": "user-123",
            "name": "John Doe",
            "email": "john@example.com",
            "role": "user",
            "active": true,
            "created_at": "2024-01-15T10:30:00Z"
        },
        "access_token": "eyJ...",
        "refresh_token": "eyJ...",
        "expires_in": 86400
    }
}
```

#### Login
```http
POST /auth/login
Content-Type: application/json

{
    "email": "john@example.com",
    "password": "SecureP@ss123"
}
```

#### Refresh Token
```http
POST /auth/refresh
Content-Type: application/json

{
    "refresh_token": "eyJ..."
}
```

### Users

#### Get Profile
```http
GET /users/me
Authorization: Bearer <token>
```

#### List Users (Admin)
```http
GET /users?page=1&per_page=20
Authorization: Bearer <token>
```

#### Get User
```http
GET /users/:id
Authorization: Bearer <token>
```

#### Update User
```http
PUT /users/:id
Authorization: Bearer <token>
Content-Type: application/json

{
    "name": "John Updated",
    "email": "john.updated@example.com",
    "active": true
}
```

#### Delete User (Admin)
```http
DELETE /users/:id
Authorization: Bearer <token>
```

### Tasks

#### Create Task
```http
POST /tasks
Authorization: Bearer <token>
Content-Type: application/json

{
    "title": "Implement new feature",
    "description": "Develop the reporting module",
    "priority": "high",
    "due_date": "2024-12-31T23:59:59Z",
    "tags": ["backend", "reports"],
    "assignee_id": "user-456"
}
```

#### List Tasks
```http
GET /tasks?status=pending&priority=high&page=1&per_page=20&sort=created_at&order=desc
Authorization: Bearer <token>
```

Query Parameters:
- `status`: Filter by status (pending, in_progress, completed, cancelled)
- `priority`: Filter by priority (low, medium, high, urgent)
- `assignee_id`: Filter by assignee
- `tags`: Filter by tags (comma-separated)
- `created_by`: Filter by creator
- `due_before`: Filter tasks due before date
- `due_after`: Filter tasks due after date
- `search`: Search in title and description
- `page`: Page number (default: 1)
- `per_page`: Items per page (default: 20, max: 100)
- `sort`: Sort field
- `order`: Sort order (asc, desc)

#### Get Task
```http
GET /tasks/:id
Authorization: Bearer <token>
```

#### Update Task
```http
PUT /tasks/:id
Authorization: Bearer <token>
Content-Type: application/json

{
    "title": "Updated title",
    "description": "Updated description",
    "status": "in_progress",
    "priority": "urgent",
    "due_date": "2024-12-25T23:59:59Z",
    "tags": ["backend", "urgent"],
    "assignee_id": "user-789"
}
```

#### Update Task Status
```http
PATCH /tasks/:id/status
Authorization: Bearer <token>
Content-Type: application/json

{
    "status": "completed"
}
```

Valid status transitions:
- `pending` → `in_progress`, `cancelled`
- `in_progress` → `completed`, `cancelled`, `pending`
- `completed` → `in_progress`
- `cancelled` → `pending`

#### Assign Task
```http
POST /tasks/:id/assign
Authorization: Bearer <token>
Content-Type: application/json

{
    "assignee_id": "user-123"
}
```

#### Delete Task
```http
DELETE /tasks/:id
Authorization: Bearer <token>
```

### Comments

#### Create Comment
```http
POST /tasks/:taskId/comments
Authorization: Bearer <token>
Content-Type: application/json

{
    "content": "This is a comment on the task"
}
```

#### List Task Comments
```http
GET /tasks/:taskId/comments?page=1&per_page=20
Authorization: Bearer <token>
```

#### Delete Comment
```http
DELETE /comments/:id
Authorization: Bearer <token>
```

### Statistics

#### Get Overview Stats
```http
GET /stats/overview
Authorization: Bearer <token>
```

Response:
```json
{
    "success": true,
    "data": {
        "total": 150,
        "by_status": {
            "pending": 45,
            "in_progress": 30,
            "completed": 70,
            "cancelled": 5
        },
        "by_priority": {
            "low": 20,
            "medium": 60,
            "high": 50,
            "urgent": 20
        },
        "overdue": 12,
        "due_today": 5,
        "due_this_week": 25
    }
}
```

#### Get User Stats
```http
GET /stats/user/:userId
Authorization: Bearer <token>
```

Response:
```json
{
    "success": true,
    "data": {
        "tasks_created": 45,
        "tasks_assigned": 38,
        "tasks_completed": 25,
        "by_status": {
            "pending": 5,
            "in_progress": 8,
            "completed": 25,
            "cancelled": 0
        },
        "by_priority": {
            "low": 10,
            "medium": 15,
            "high": 10,
            "urgent": 3
        },
        "average_completion_time_hours": 48.5
    }
}
```

## Error Codes

| Code | Description | HTTP Status |
|------|-------------|-------------|
| UNAUTHORIZED | Authentication required | 401 |
| INVALID_CREDENTIALS | Invalid email or password | 401 |
| INVALID_TOKEN | Invalid or expired token | 401 |
| FORBIDDEN | Access denied | 403 |
| INSUFFICIENT_PERMISSIONS | Insufficient permissions | 403 |
| NOT_FOUND | Resource not found | 404 |
| USER_NOT_FOUND | User not found | 404 |
| TASK_NOT_FOUND | Task not found | 404 |
| COMMENT_NOT_FOUND | Comment not found | 404 |
| VALIDATION_ERROR | Validation failed | 400 |
| INVALID_INPUT | Invalid input data | 400 |
| DUPLICATE_EMAIL | Email already exists | 409 |
| INVALID_STATE_TRANSITION | Invalid status transition | 400 |
| CANNOT_ASSIGN_TO_INACTIVE | Cannot assign to inactive user | 400 |
| CANNOT_DELETE_OWN_ACCOUNT | Cannot delete own account | 400 |
| RATE_LIMIT_EXCEEDED | Too many requests | 429 |
| INTERNAL_ERROR | Internal server error | 500 |

## Rate Limiting

The API implements rate limiting of 100 requests per minute per IP address. When the limit is exceeded, the API returns:

```json
{
    "success": false,
    "error": {
        "code": "RATE_LIMIT_EXCEEDED",
        "message": "Too many requests"
    }
}
```

Headers included:
- `X-RateLimit-Limit`: Request limit per window
- `X-RateLimit-Remaining`: Remaining requests in window
- `X-RateLimit-Reset`: Time when the window resets
- `Retry-After`: Seconds to wait before retrying