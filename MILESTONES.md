# tickgo — Milestones

## M0 — Skeleton
**Goal:** Working dev environment. Health endpoint reachable from frontend.
**You'll learn:** Go modules, `net/http`, Vite proxy config, chi router basics.
**Acceptance criteria:**
- `GET /api/health` returns `200 OK` with `{"status":"ok"}`
- Vite app renders "Hello tickgo" fetched from the backend
- Both servers start with one command each (`go run .` / `npm run dev`)

**Done check:** Open browser, see "Hello tickgo" text sourced from `/api/health`.

---

## M1 — View Todos
**Goal:** Display a seeded list of todos from the database.
**You'll learn:** `database/sql`, SQLite driver, JSON encoding, `GET` handler.
**Acceptance criteria:**
- SQLite DB initialised on startup with a `todos` table
- `GET /api/todos` returns JSON array of seeded todos
- Frontend fetches and renders the list

**Done check:** Seed 2–3 rows, reload page, see them rendered.

---

## M2 — Add Todo
**Goal:** Submit a form and persist a new todo.
**You'll learn:** `POST` handler, request body decoding, `http.StatusCreated`.
**Acceptance criteria:**
- `POST /api/todos` accepts `{"title":"..."}` and returns the created todo
- Frontend form submits and list updates without page reload

**Done check:** Type a title, hit add, see it appear in list.

---

## M3 — Delete Todo
**Goal:** Remove a todo by ID.
**You'll learn:** `DELETE` handler, chi URL path params, `http.StatusNoContent`.
**Acceptance criteria:**
- `DELETE /api/todos/{id}` removes the row and returns `204`
- Frontend removes the item from the list

**Done check:** Click delete, item gone, row absent in DB.

---

## M4 — Mark Complete
**Goal:** Toggle a todo's completed state.
**You'll learn:** `PATCH` handler, partial updates, optimistic UI pattern.
**Acceptance criteria:**
- `PATCH /api/todos/{id}` accepts `{"completed":true}` and updates the row
- Checkbox reflects `completed` state; toggling calls the API

**Done check:** Check a todo, reload, still checked.

---

## M5 — Auth (Stretch)
**Goal:** Protect todos behind a logged-in user.
**You'll learn:** JWT, chi middleware, `context` values, per-user data isolation.
**Acceptance criteria:**
- `POST /api/register` and `POST /api/login` return a JWT
- All `/api/todos` routes require a valid `Authorization: Bearer <token>` header
- Each user only sees their own todos

**Done check:** Two users, each sees only their own list.
