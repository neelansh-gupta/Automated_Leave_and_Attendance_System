# 🚀 Leave & Attendance API (Postman Task 2)

A lightweight **role-based Leave & Attendance Management API** built with Go — easy to test using Postman or Docker.

---

## ⚙️ Setup Options

### 🧩 Local (Go)
**Requirements:** Go 1.21+

> ✅ **Local server runs on port 8081**

```bash
go run cmd/server/main.go
```

You should see startup messages including: `🚀 Server listening on :8081`

**Access the API:** http://localhost:8081

**Optional env vars:**
| Variable | Default | Description |
|-----------|----------|-------------|
| `SERVER_ADDR` | `:8081` | Server address (set to `:8080` to use port 8080) |
| `JWT_SECRET` | `dev-secret-change-me` | JWT signing secret |
| `DB_PATH` | `app.db` | SQLite database file |

---

### 🐳 Docker (recommended)
**Requirements:** Docker & Docker Compose

```bash
# build and start in background
docker-compose up --build -d
```

The API runs at 👉 **http://localhost:8080**

#### 🔧 Useful commands
| Action | Command |
|--------|----------|
| View logs | `docker-compose logs -f` |
| Restart API | `docker-compose restart api` |
| Stop all | `docker-compose down` |
| Stop + remove volumes (clean DB) | `docker-compose down -v` |

> ℹ️ Database data persists between runs unless you use `-v`.

---

### ▶️ Quick start (summary)
1. Start **Docker Desktop**
2. Open **PowerShell** in your project root (`task2`)
3. Run:
   ```bash
   docker-compose up -d
   ```
4. Access the API → [http://localhost:8080](http://localhost:8080)

---

## 📚 API Overview

| Method | Endpoint | Role | Description |
|--------|-----------|------|-------------|
| `GET` | `/health` | Any | Health check |
| `POST` | `/auth/register` | Public | Register new user |
| `POST` | `/auth/login` | Public | Login, get token |
| `GET` | `/api/users` | Admin | Manage users |
| `POST` | `/api/leaves` | Student | Apply for leave |
| `POST` | `/api/leaves/:id/approve` | Faculty/Warden | Approve leave |
| `POST` | `/api/leaves/:id/reject` | Faculty/Warden | Reject leave |
| `POST` | `/api/attendance` | Faculty | Record attendance |
| `GET` | `/api/attendance/summary` | Student | View attendance |
| `GET` | `/api/notifications` | Student | List notifications |
| `GET` | `/api/analytics/*` | Admin/Faculty/Warden | View analytics |

---

## 🧰 Postman Setup

1. Create an **environment** named `Local`
   - `base_url`: `http://localhost:8081` (for local server) or `http://localhost:8080` (for Docker)
   - `token`: *(leave empty initially)*

2. In collection → Auth → Type: **Bearer Token**, Value: `{{token}}`

3. In the **login request** Tests tab:
   ```javascript
   pm.environment.set("token", pm.response.json().token);
   ```
   This auto-sets the token for future requests.

---

## 🍱 Sample Workflow

1. **Register admin**
   ```json
   { "name": "Admin", "email": "admin@x.com", "password": "pass", "role": "ADMIN" }
   ```
2. **Login admin → get token**
3. **Create student/faculty**
4. **Student login → apply leave**
5. **Faculty login → approve leave**
6. **Student → view attendance summary & notifications**

---

## 🧼 Reset or Clean DB
```bash
docker-compose down -v
```
or manually delete `app.db` and restart.

---

## 🔧 Troubleshooting

### Port Conflict: Server Still Responds After Stopping

If the health endpoint still works after stopping your local server, Docker might be running:

**Check if Docker is running:**
```powershell
docker ps
```

**Stop Docker containers:**
```powershell
docker-compose down
```

**Check what's using port 8080:**
```powershell
netstat -ano | findstr :8080
```

**Kill a process on port 8080 (Windows):**
```powershell
# Find the PID from netstat, then:
taskkill /PID <PID> /F
```

### Running Local vs Docker

**Good news:** You can run both simultaneously!

- **Docker:** Runs on port **8080** → http://localhost:8080 (uses Postgres)
- **Local server:** Runs on port **8081** → http://localhost:8081 (uses SQLite)

Both can run at the same time without conflicts. To use port 8080 for local server, set `SERVER_ADDR=:8080`

### Server Not Showing Startup Messages

If you don't see startup messages when running locally:
1. Make sure you're running: `go run cmd/server/main.go`
2. Check that no other process is using port 8081 (default local port)
3. The server should show: `🚀 Server listening on :8081`

---

## ✅ Quick Checklist
- [ ] `curl http://localhost:8080/health` → `{"status":"ok"}` (Docker)
- [ ] `curl http://localhost:8081/health` → `{"status":"ok"}` (Local server)
- [ ] Postman environment selected with correct base_url
- [ ] Token auto-set after login
- [ ] Docker containers running (`docker ps`) or local server running (or both!)

---

### 🧠 Notes
- SQLite by default; Postgres used automatically in Docker mode.
- Role-based permissions:
  - **Student:** apply/view leaves
  - **Faculty/Warden:** approve/reject leaves
  - **Admin:** manage users, view analytics