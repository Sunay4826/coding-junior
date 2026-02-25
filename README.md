# Todo Backend API (GoFiber)

This project is a backend-only Todo API built with GoFiber for the internship assignment.

## Tech Stack
- Go
- GoFiber (`github.com/gofiber/fiber/v2`)
- JSON file persistence (`todos.json`)

## Features
- Add todo
- Get all todos
- Delete todo
- Mark todo as completed
- Live counts endpoint (total, completed, pending)
- Data persistence across server restarts
- Constraint update: only **one** todo can be completed at a time

## Todo Model
Each todo has:
- `id` (unique UUID)
- `title` (string)
- `completed` (boolean)
- `created_at` (timestamp)

## Setup
```bash
go mod init todo-test
go get github.com/gofiber/fiber/v2
go run main.go
```

Server runs at: `http://localhost:3000`

## API Endpoints

### 1) Add Todo
- Method: `POST`
- URL: `/todo`
- Body:
```json
{
  "title": "Learn GoFiber"
}
```
- Response: `201 Created`

### 2) Get All Todos
- Method: `GET`
- URL: `/todo`
- Response: `200 OK`

### 3) Delete Todo
- Method: `DELETE`
- URL: `/todo/:id`
- Response: `204 No Content`

### 4) Mark Todo Completed
- Method: `PATCH`
- URL: `/todo/:id/complete`
- Response: `200 OK`

Note: When a todo is marked completed, all other todos automatically become pending.

### 5) Live Counts
- Method: `GET`
- URL: `/counts`
- Response example:
```json
{
  "total": 5,
  "completed": 1,
  "pending": 4
}
```

## Persistence
- Todos are stored in `todos.json`.
- Data survives server restarts.

## Postman Testing Order
1. `POST /todo` (create multiple todos)
2. `GET /todo`
3. `PATCH /todo/:id/complete`
4. `GET /counts`
5. `DELETE /todo/:id`
6. Restart server and call `GET /todo` to verify persistence

## Submission Details (to include in email)
- Full Name
- Phone Number
- GitHub ID
- Repository link

Submission email: `vikas@codingjr.online`
