# Todo Backend (Go + Gin + GORM)

A simple Todo List backend built using **Golang**, **Gin**, and **GORM** with **SQLite** as the default database.

## 🚀 Features
- Create, Read, Update, Delete (CRUD) Todos  
- REST API using Gin  
- Auto-migrations with GORM  
- SQLite database (easy local setup)

## 📦 Installation & Setup

```bash
# clone the repo
git clone https://github.com/ursaravind/todo-backend.git
cd todo-backend

# install dependencies
go mod tidy

# run the server
go run main.go
Server runs at:
http://localhost:8080
```
## 📡 API Endpoints
### Create Todo
```
POST /api/v1/todos
```
### Get All Todos
```
GET /api/v1/todos
```

### Get Todo by ID

```
GET /api/v1/todos/:id
```
### Update Todo
```
PUT /api/v1/todos/:id
```
### Delete Todo
```
DELETE /api/v1/todos/:id
```
## 🧪 Example Curl
Create:

```
curl -X POST http://localhost:8080/api/v1/todos \
 -H "Content-Type: application/json" \
 -d '{"title":"Learn Go","description":"Practice Gin"}'
 ```
## 📁 Project Structure
```
todo-backend/
├── main.go
├── go.mod
├── controllers/
├── models/
├── routes/
└── database/
```
## ⚙️ Tech Stack
- Go 1.21+
- Gin Web Framework
- GORM ORM
- Postgresql

