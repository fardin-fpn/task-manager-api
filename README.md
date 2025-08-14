# 🚀 Task Manager API

A **RESTful API** for managing tasks, built with **Go**, **Gin**, **PostgreSQL**, and **JWT authentication**.  

Perfect for learning **Go backend development**, or as a base for your personal projects.  

---

## 🌟 Features
- ✅ User registration & login  
- ✅ JWT authentication for protected routes  
- ✅ Full CRUD operations for tasks  
- ✅ Clean and modular folder structure  
- ✅ `.env` file for sensitive configuration (DB, JWT_SECRET, PORT)  

---

## 🛠 Prerequisites
- Go 1.20+  
- PostgreSQL  
- Postman (optional, for testing API)  

---

## ⚡ Installation & Setup

1. **Clone the repository:**
```bash
git clone https://github.com/fardin-fpn/task-manager-api.git
cd task-manager-api
```

2. **Install dependencies:**
```bash
go mod tidy
```

3. **Create a `.env` file** in the project root:
```
DB_HOST=localhost
DB_USER=postgres
DB_PASSWORD=yourpassword
DB_NAME=taskdb
DB_PORT=5432
JWT_SECRET=secret
PORT=8080
```

4. **Run the project:**
```bash
go run main.go
```

> The server will start on `http://localhost:8080`

---

## 🔗 API Endpoints

### **Auth**
| Method | Endpoint         | Description                   |
|--------|-----------------|-------------------------------|
| POST   | `/auth/register` | Register a new user           |
| POST   | `/auth/login`    | Login and get JWT token       |

### **User**
| Method | Endpoint   | Description                   |
|--------|-----------|-------------------------------|
| GET    | `/api/me` | Get current user info (JWT required) |

### **Tasks**
| Method | Endpoint           | Description                       |
|--------|------------------|-----------------------------------|
| POST   | `/tasks`          | Create a new task                 |
| GET    | `/tasks`          | Get all tasks for the user        |
| GET    | `/tasks/:id`      | Get a task by ID                  |
| PUT    | `/tasks/:id`      | Update a task                     |
| DELETE | `/tasks/:id`      | Delete a task                     |

> All task routes require **JWT** and are accessible only by the task owner.

---

## 📦 Example Requests (cURL)

### Register
```bash
curl -X POST http://localhost:8080/auth/register \
-H "Content-Type: application/json" \
-d '{"name":"Fardin","email":"fardin@example.com","password":"123456"}'
```

### Login
```bash
curl -X POST http://localhost:8080/auth/login \
-H "Content-Type: application/json" \
-d '{"email":"fardin@example.com","password":"123456"}'
```

### Get Current User
```bash
curl -H "Authorization: Bearer <JWT_TOKEN>" \
http://localhost:8080/api/me
```

### Create Task
```bash
curl -X POST http://localhost:8080/tasks \
-H "Authorization: Bearer <JWT_TOKEN>" \
-H "Content-Type: application/json" \
-d '{"title":"Learn Go","description":"Study Gin & JWT"}'
```

### List Tasks
```bash
curl -H "Authorization: Bearer <JWT_TOKEN>" \
http://localhost:8080/tasks
```

### Update Task
```bash
curl -X PUT http://localhost:8080/tasks/1 \
-H "Authorization: Bearer <JWT_TOKEN>" \
-H "Content-Type: application/json" \
-d '{"title":"Updated Task","description":"Updated description"}'
```

### Delete Task
```bash
curl -X DELETE http://localhost:8080/tasks/1 \
-H "Authorization: Bearer <JWT_TOKEN>"
```

---

## ⚠️ Notes
- **Never upload `.env` to GitHub**  
- Ignore `bin/`, `build/`, `.vscode/`, `.idea/` folders  
- JWT token is required for all task routes  

---

## 👤 Author
**Fardin**  
GitHub: [https://github.com/fardin-fpn](https://github.com/fardin-fpn)

---

