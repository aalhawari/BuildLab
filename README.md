# BuildLab

BuildLab is a full-stack student project collaboration platform built with Go, Gin, PostgreSQL, Tailwind CSS, WebSockets, and optional OpenAI-powered project assistance.

## Features

- Admin-controlled student accounts with bcrypt password hashing
- Session-cookie authentication
- Project workspaces with roles: owner, manager, and member
- Kanban-style task board with progress tracking, due dates, and project status
- Notifications for project activity
- File sharing with previews for images, PDFs, and video
- Live project chat and realtime progress updates via WebSockets
- BuildLab AI chat plus AI-generated project insights when `OPENAI_API_KEY` is configured
- Activity logs and moderation-oriented file deletion

## Local Setup

1. Create a PostgreSQL database named `buildlab`.
2. Copy `.env.example` values into your environment and set at least:
   - `DATABASE_URL`
   - `SESSION_SECRET`
   - `ADMIN_EMAIL`
   - `ADMIN_PASSWORD`
3. Optional AI env vars:
   - `OPENAI_API_KEY`
   - `OPENAI_MODEL`
4. Install dependencies:

```bash
go mod tidy
```

5. Run the server:

```bash
go run ./cmd/server
```

6. Open [http://localhost:8080/login](http://localhost:8080/login)

## Deploy on Render

1. Push this project to GitHub.
2. In Render, create a Blueprint from the repo.
3. Set `ADMIN_PASSWORD` in the Render web service.
4. If you want AI enabled, set `OPENAI_API_KEY` too.
5. Redeploy and log in.

Notes:
- The app automatically uses Render's `PORT` variable.
- Free-tier Render keeps uploads on ephemeral storage, so uploaded files may disappear after redeploys.
- If you pasted an OpenAI key into chat, rotate it and put the new key into Render instead of storing it in code.
