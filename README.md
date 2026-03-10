# BuildLab

BuildLab is a full-stack student project collaboration platform built with Go, Gin, PostgreSQL, Tailwind CSS, and WebSockets.

## Features

- Admin-controlled student accounts with bcrypt password hashing
- Session-cookie authentication
- Student dashboard and admin panel
- Project workspaces with tasks, updates, comments, progress tracking, files, and team invites
- Drag-and-drop uploads for documents, images, and video
- Live project chat and activity/progress updates via WebSockets
- Activity logs and moderation-oriented file deletion

## Project Structure

```text
cmd/server              Application entrypoint
internal/app            Server bootstrap
internal/config         Environment configuration
internal/database       PostgreSQL access layer and schema bootstrap
internal/handlers       Route handlers
internal/middleware     Session and role middleware
internal/models         Domain models
internal/realtime       WebSocket hub
internal/routes         Route registration
internal/templates      Template renderer
templates               Layouts, pages, and components
static                  CSS and JavaScript assets
uploads                 Uploaded files
```

## Local Setup

1. Create a PostgreSQL database named `buildlab`.
2. Set environment variables if you want to override defaults:
   - `DATABASE_URL`
   - `SESSION_SECRET`
   - `ADMIN_EMAIL`
   - `ADMIN_PASSWORD`
   - `MAX_UPLOAD_SIZE`
3. Install dependencies:

```bash
go mod tidy
```

4. Run the server:

```bash
go run ./cmd/server
```

5. Open [http://localhost:8080/login](http://localhost:8080/login)

The first admin account is seeded automatically if no admin exists.

## Deploy on Render

1. Push this project to GitHub.
2. In Render, click `New` then `Blueprint`.
3. Connect the GitHub repo that contains this project.
4. Keep the default blueprint file path `render.yaml`.
5. Render will create these resources from [render.yaml](./render.yaml):
   - a Go web service
   - a managed PostgreSQL database
   - a persistent disk mounted at `/var/data`
6. Before the first deploy finishes, open the new web service settings and set `ADMIN_PASSWORD` to a secure value.
7. Wait for the database and web service deploys to finish.
8. Open the service URL from Render.
9. Log in with `ADMIN_EMAIL` and the `ADMIN_PASSWORD` you set.

Notes:
- The app automatically uses Render's `PORT` variable.
- Uploads are stored in `/var/data/uploads`, which is preserved by the mounted disk.
- Render's filesystem is ephemeral by default, so the persistent disk is important if you want uploaded files to survive redeploys.
- WebSockets are supported, so live chat and realtime progress updates should work online.
