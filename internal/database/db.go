package database

import (
	"context"
	"fmt"
	"time"

	"buildlab/internal/models"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

type DB struct {
	Pool *pgxpool.Pool
}

func Connect(ctx context.Context, databaseURL string) (*DB, error) {
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return nil, fmt.Errorf("connect database: %w", err)
	}

	if err := pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &DB{Pool: pool}, nil
}

func (db *DB) EnsureSchema(ctx context.Context) error {
	_, err := db.Pool.Exec(ctx, schemaSQL)
	return err
}

func (db *DB) EnsureAdmin(ctx context.Context, email, password string) error {
	var exists bool
	if err := db.Pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM users WHERE role = 'admin')`).Scan(&exists); err != nil {
		return err
	}

	if exists {
		return nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Pool.Exec(ctx, `
		INSERT INTO users (email, password_hash, role, must_change_password)
		VALUES ($1, $2, 'admin', false)
	`, email, string(hash))
	return err
}

func (db *DB) CreateStudent(ctx context.Context, email, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Pool.Exec(ctx, `
		INSERT INTO users (email, password_hash, role, must_change_password)
		VALUES ($1, $2, 'student', true)
	`, email, string(hash))
	return err
}

func (db *DB) ResetStudentPassword(ctx context.Context, userID int64, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Pool.Exec(ctx, `
		UPDATE users
		SET password_hash = $2, must_change_password = true
		WHERE id = $1 AND role = 'student'
	`, userID, string(hash))
	return err
}

func (db *DB) DeleteStudent(ctx context.Context, userID int64) error {
	_, err := db.Pool.Exec(ctx, `DELETE FROM users WHERE id = $1 AND role = 'student'`, userID)
	return err
}

func (db *DB) FindUserByEmail(ctx context.Context, email string) (models.User, error) {
	var user models.User
	err := db.Pool.QueryRow(ctx, `
		SELECT id, email, password_hash, role, must_change_password, created_at
		FROM users
		WHERE email = $1
	`, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.MustChangePassword, &user.CreatedAt)
	return user, err
}

func (db *DB) ChangePassword(ctx context.Context, userID int64, password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}

	_, err = db.Pool.Exec(ctx, `
		UPDATE users
		SET password_hash = $2, must_change_password = false
		WHERE id = $1
	`, userID, string(hash))
	return err
}

func (db *DB) ListStudents(ctx context.Context) ([]models.User, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, email, role, must_change_password, created_at
		FROM users
		WHERE role = 'student'
		ORDER BY created_at DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []models.User
	for rows.Next() {
		var student models.User
		if err := rows.Scan(&student.ID, &student.Email, &student.Role, &student.MustChangePassword, &student.CreatedAt); err != nil {
			return nil, err
		}
		students = append(students, student)
	}

	return students, rows.Err()
}

func (db *DB) CreateProject(ctx context.Context, ownerID int64, name, description string, dueDate *time.Time) (int64, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var projectID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO projects (name, description, owner_id, progress, status, due_date)
		VALUES ($1, $2, $3, 0, 'active', $4)
		RETURNING id
	`, name, description, ownerID, dueDate).Scan(&projectID); err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO project_members (project_id, user_id, member_role)
		VALUES ($1, $2, 'owner')
	`, projectID, ownerID); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return projectID, nil
}

func (db *DB) UpdateProjectMeta(ctx context.Context, projectID int64, status string, dueDate *time.Time) error {
	_, err := db.Pool.Exec(ctx, `
		UPDATE projects
		SET status = $2, due_date = $3
		WHERE id = $1
	`, projectID, status, dueDate)
	return err
}

func (db *DB) AddProjectMember(ctx context.Context, projectID, userID int64, memberRole string) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO project_members (project_id, user_id, member_role)
		VALUES ($1, $2, $3)
		ON CONFLICT (project_id, user_id)
		DO UPDATE SET member_role = EXCLUDED.member_role
	`, projectID, userID, memberRole)
	return err
}

func (db *DB) GetProjectMember(ctx context.Context, projectID, userID int64) (models.ProjectMember, error) {
	var member models.ProjectMember
	err := db.Pool.QueryRow(ctx, `
		SELECT pm.project_id, pm.user_id, u.email, pm.member_role
		FROM project_members pm
		JOIN users u ON u.id = pm.user_id
		WHERE pm.project_id = $1 AND pm.user_id = $2
	`, projectID, userID).Scan(&member.ProjectID, &member.UserID, &member.Email, &member.MemberRole)
	return member, err
}

func (db *DB) UpdateProjectMemberRole(ctx context.Context, projectID, userID int64, memberRole string) error {
	_, err := db.Pool.Exec(ctx, `
		UPDATE project_members
		SET member_role = $3
		WHERE project_id = $1 AND user_id = $2
	`, projectID, userID, memberRole)
	return err
}

func (db *DB) ListProjectsForUser(ctx context.Context, userID int64, role string) ([]models.Project, error) {
	query := `
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.progress, p.status, p.due_date, p.created_at
		FROM projects p
		LEFT JOIN project_members pm ON pm.project_id = p.id
		WHERE pm.user_id = $1
		ORDER BY p.created_at DESC
	`
	args := []any{userID}

	if role == "admin" {
		query = `
			SELECT id, name, description, owner_id, progress, status, due_date, created_at
			FROM projects
			ORDER BY created_at DESC
		`
		args = nil
	}

	rows, err := db.Pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var projects []models.Project
	for rows.Next() {
		var project models.Project
		if err := rows.Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.Progress, &project.Status, &project.DueDate, &project.CreatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}

	return projects, rows.Err()
}

func (db *DB) GetProject(ctx context.Context, projectID, userID int64, role string) (models.Project, error) {
	var project models.Project
	err := db.Pool.QueryRow(ctx, `
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.progress, p.status, p.due_date, p.created_at
		FROM projects p
		LEFT JOIN project_members pm ON pm.project_id = p.id
		WHERE p.id = $1 AND (pm.user_id = $2 OR $3 = 'admin')
	`, projectID, userID, role).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.Progress, &project.Status, &project.DueDate, &project.CreatedAt)
	return project, err
}

func (db *DB) ListProjectMembers(ctx context.Context, projectID int64) ([]models.ProjectMember, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT pm.project_id, pm.user_id, u.email, pm.member_role
		FROM project_members pm
		JOIN users u ON u.id = pm.user_id
		WHERE pm.project_id = $1
		ORDER BY CASE pm.member_role
			WHEN 'owner' THEN 1
			WHEN 'manager' THEN 2
			ELSE 3
		END, u.email
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.ProjectMember
	for rows.Next() {
		var member models.ProjectMember
		if err := rows.Scan(&member.ProjectID, &member.UserID, &member.Email, &member.MemberRole); err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return members, rows.Err()
}

func (db *DB) CreateTask(ctx context.Context, projectID int64, title string) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO tasks (project_id, title, status, completed)
		VALUES ($1, $2, 'todo', false)
	`, projectID, title)
	return err
}

func (db *DB) UpdateTaskStatus(ctx context.Context, taskID int64, status string) error {
	completed := status == "done"
	_, err := db.Pool.Exec(ctx, `UPDATE tasks SET status = $2, completed = $3 WHERE id = $1`, taskID, status, completed)
	return err
}

func (db *DB) ListTasks(ctx context.Context, projectID int64) ([]models.Task, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, project_id, title, status, completed, created_at
		FROM tasks
		WHERE project_id = $1
		ORDER BY created_at DESC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []models.Task
	for rows.Next() {
		var task models.Task
		if err := rows.Scan(&task.ID, &task.ProjectID, &task.Title, &task.Status, &task.Completed, &task.CreatedAt); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}

	return tasks, rows.Err()
}

func (db *DB) UpdateProjectProgress(ctx context.Context, projectID int64, progress int) error {
	_, err := db.Pool.Exec(ctx, `UPDATE projects SET progress = $2 WHERE id = $1`, projectID, progress)
	return err
}

func (db *DB) AddComment(ctx context.Context, projectID, userID int64, body string) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO comments (project_id, user_id, body)
		VALUES ($1, $2, $3)
	`, projectID, userID, body)
	return err
}

func (db *DB) ListComments(ctx context.Context, projectID int64) ([]models.Comment, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT c.id, c.project_id, c.user_id, u.email, c.body, c.created_at
		FROM comments c
		JOIN users u ON u.id = c.user_id
		WHERE c.project_id = $1
		ORDER BY c.created_at DESC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []models.Comment
	for rows.Next() {
		var comment models.Comment
		if err := rows.Scan(&comment.ID, &comment.ProjectID, &comment.UserID, &comment.Email, &comment.Body, &comment.CreatedAt); err != nil {
			return nil, err
		}
		comments = append(comments, comment)
	}

	return comments, rows.Err()
}

func (db *DB) AddUpdate(ctx context.Context, projectID, userID int64, content string) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO project_updates (project_id, user_id, content)
		VALUES ($1, $2, $3)
	`, projectID, userID, content)
	return err
}

func (db *DB) ListUpdates(ctx context.Context, projectID int64) ([]models.ProjectUpdate, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT pu.id, pu.project_id, pu.user_id, u.email, pu.content, pu.created_at
		FROM project_updates pu
		JOIN users u ON u.id = pu.user_id
		WHERE pu.project_id = $1
		ORDER BY pu.created_at DESC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var updates []models.ProjectUpdate
	for rows.Next() {
		var update models.ProjectUpdate
		if err := rows.Scan(&update.ID, &update.ProjectID, &update.UserID, &update.Email, &update.Content, &update.CreatedAt); err != nil {
			return nil, err
		}
		updates = append(updates, update)
	}

	return updates, rows.Err()
}

func (db *DB) CreateFile(ctx context.Context, projectID, userID int64, name, stored, fileType string, size int64) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO files (project_id, uploader_id, file_name, stored_name, file_type, size_bytes)
		VALUES ($1, $2, $3, $4, $5, $6)
	`, projectID, userID, name, stored, fileType, size)
	return err
}

func (db *DB) ListFiles(ctx context.Context, projectID int64) ([]models.FileRecord, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, project_id, uploader_id, file_name, stored_name, file_type, size_bytes, created_at
		FROM files
		WHERE project_id = $1
		ORDER BY created_at DESC
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []models.FileRecord
	for rows.Next() {
		var file models.FileRecord
		if err := rows.Scan(&file.ID, &file.ProjectID, &file.UploaderID, &file.FileName, &file.StoredName, &file.FileType, &file.SizeBytes, &file.CreatedAt); err != nil {
			return nil, err
		}
		files = append(files, file)
	}

	return files, rows.Err()
}

func (db *DB) GetFile(ctx context.Context, fileID int64) (models.FileRecord, error) {
	var file models.FileRecord
	err := db.Pool.QueryRow(ctx, `
		SELECT id, project_id, uploader_id, file_name, stored_name, file_type, size_bytes, created_at
		FROM files
		WHERE id = $1
	`, fileID).Scan(&file.ID, &file.ProjectID, &file.UploaderID, &file.FileName, &file.StoredName, &file.FileType, &file.SizeBytes, &file.CreatedAt)
	return file, err
}

func (db *DB) DeleteFile(ctx context.Context, fileID int64) error {
	_, err := db.Pool.Exec(ctx, `DELETE FROM files WHERE id = $1`, fileID)
	return err
}

func (db *DB) CreateNotification(ctx context.Context, userID int64, title, body, link string) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO notifications (user_id, title, body, link)
		VALUES ($1, $2, $3, $4)
	`, userID, title, body, link)
	return err
}

func (db *DB) NotifyProjectMembers(ctx context.Context, projectID, actorID int64, title, body, link string) error {
	rows, err := db.Pool.Query(ctx, `SELECT user_id FROM project_members WHERE project_id = $1 AND user_id <> $2`, projectID, actorID)
	if err != nil {
		return err
	}
	defer rows.Close()

	for rows.Next() {
		var userID int64
		if err := rows.Scan(&userID); err != nil {
			return err
		}
		if err := db.CreateNotification(ctx, userID, title, body, link); err != nil {
			return err
		}
	}

	return rows.Err()
}

func (db *DB) ListNotifications(ctx context.Context, userID int64, limit int) ([]models.Notification, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, user_id, title, body, link, read, created_at
		FROM notifications
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2
	`, userID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var notifications []models.Notification
	for rows.Next() {
		var notification models.Notification
		if err := rows.Scan(&notification.ID, &notification.UserID, &notification.Title, &notification.Body, &notification.Link, &notification.Read, &notification.CreatedAt); err != nil {
			return nil, err
		}
		notifications = append(notifications, notification)
	}

	return notifications, rows.Err()
}

func (db *DB) MarkNotificationsRead(ctx context.Context, userID int64) error {
	_, err := db.Pool.Exec(ctx, `UPDATE notifications SET read = true WHERE user_id = $1`, userID)
	return err
}

func (db *DB) AddActivity(ctx context.Context, actorID int64, action, targetType string, targetID int64, details string) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO activity_logs (actor_id, action, target_type, target_id, details)
		VALUES ($1, $2, $3, $4, $5)
	`, actorID, action, targetType, targetID, details)
	return err
}

func (db *DB) ListActivityLogs(ctx context.Context, limit int) ([]models.ActivityLog, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT al.id, COALESCE(al.actor_id, 0), COALESCE(u.email, 'system') AS actor_email, al.action, al.target_type, al.target_id, al.details, al.created_at
		FROM activity_logs al
		LEFT JOIN users u ON u.id = al.actor_id
		ORDER BY al.created_at DESC
		LIMIT $1
	`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ActivityLog
	for rows.Next() {
		var log models.ActivityLog
		if err := rows.Scan(&log.ID, &log.ActorID, &log.ActorEmail, &log.Action, &log.TargetType, &log.TargetID, &log.Details, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	return logs, rows.Err()
}

func (db *DB) ListProjectActivity(ctx context.Context, projectID int64, limit int) ([]models.ActivityLog, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT al.id, COALESCE(al.actor_id, 0), COALESCE(u.email, 'system') AS actor_email, al.action, al.target_type, al.target_id, al.details, al.created_at
		FROM activity_logs al
		LEFT JOIN users u ON u.id = al.actor_id
		WHERE al.target_type = 'project' AND al.target_id = $1
		ORDER BY al.created_at DESC
		LIMIT $2
	`, projectID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var logs []models.ActivityLog
	for rows.Next() {
		var log models.ActivityLog
		if err := rows.Scan(&log.ID, &log.ActorID, &log.ActorEmail, &log.Action, &log.TargetType, &log.TargetID, &log.Details, &log.CreatedAt); err != nil {
			return nil, err
		}
		logs = append(logs, log)
	}

	return logs, rows.Err()
}

func (db *DB) FindStudentByEmail(ctx context.Context, email string) (models.User, error) {
	var user models.User
	err := db.Pool.QueryRow(ctx, `
		SELECT id, email, password_hash, role, must_change_password, created_at
		FROM users
		WHERE email = $1 AND role = 'student'
	`, email).Scan(&user.ID, &user.Email, &user.PasswordHash, &user.Role, &user.MustChangePassword, &user.CreatedAt)
	return user, err
}

func IsNotFound(err error) bool {
	return err == pgx.ErrNoRows
}
