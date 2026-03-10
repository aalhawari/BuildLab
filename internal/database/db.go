package database

import (
	"context"
	"fmt"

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

func (db *DB) CreateProject(ctx context.Context, ownerID int64, name, description string) (int64, error) {
	tx, err := db.Pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	var projectID int64
	if err := tx.QueryRow(ctx, `
		INSERT INTO projects (name, description, owner_id, progress)
		VALUES ($1, $2, $3, 0)
		RETURNING id
	`, name, description, ownerID).Scan(&projectID); err != nil {
		return 0, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO project_members (project_id, user_id)
		VALUES ($1, $2)
	`, projectID, ownerID); err != nil {
		return 0, err
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}

	return projectID, nil
}

func (db *DB) AddProjectMember(ctx context.Context, projectID, userID int64) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO project_members (project_id, user_id)
		VALUES ($1, $2)
		ON CONFLICT DO NOTHING
	`, projectID, userID)
	return err
}

func (db *DB) ListProjectsForUser(ctx context.Context, userID int64, role string) ([]models.Project, error) {
	query := `
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.progress, p.created_at
		FROM projects p
		LEFT JOIN project_members pm ON pm.project_id = p.id
		WHERE pm.user_id = $1
		ORDER BY p.created_at DESC
	`
	args := []any{userID}

	if role == "admin" {
		query = `
			SELECT id, name, description, owner_id, progress, created_at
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
		if err := rows.Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.Progress, &project.CreatedAt); err != nil {
			return nil, err
		}
		projects = append(projects, project)
	}

	return projects, rows.Err()
}

func (db *DB) GetProject(ctx context.Context, projectID, userID int64, role string) (models.Project, error) {
	var project models.Project
	err := db.Pool.QueryRow(ctx, `
		SELECT DISTINCT p.id, p.name, p.description, p.owner_id, p.progress, p.created_at
		FROM projects p
		LEFT JOIN project_members pm ON pm.project_id = p.id
		WHERE p.id = $1 AND (pm.user_id = $2 OR $3 = 'admin')
	`, projectID, userID, role).Scan(&project.ID, &project.Name, &project.Description, &project.OwnerID, &project.Progress, &project.CreatedAt)
	return project, err
}

func (db *DB) ListProjectMembers(ctx context.Context, projectID int64) ([]models.ProjectMember, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT pm.project_id, pm.user_id, u.email
		FROM project_members pm
		JOIN users u ON u.id = pm.user_id
		WHERE pm.project_id = $1
		ORDER BY u.email
	`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var members []models.ProjectMember
	for rows.Next() {
		var member models.ProjectMember
		if err := rows.Scan(&member.ProjectID, &member.UserID, &member.Email); err != nil {
			return nil, err
		}
		members = append(members, member)
	}

	return members, rows.Err()
}

func (db *DB) CreateTask(ctx context.Context, projectID int64, title string) error {
	_, err := db.Pool.Exec(ctx, `
		INSERT INTO tasks (project_id, title, completed)
		VALUES ($1, $2, false)
	`, projectID, title)
	return err
}

func (db *DB) ToggleTask(ctx context.Context, taskID int64, completed bool) error {
	_, err := db.Pool.Exec(ctx, `UPDATE tasks SET completed = $2 WHERE id = $1`, taskID, completed)
	return err
}

func (db *DB) ListTasks(ctx context.Context, projectID int64) ([]models.Task, error) {
	rows, err := db.Pool.Query(ctx, `
		SELECT id, project_id, title, completed, created_at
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
		if err := rows.Scan(&task.ID, &task.ProjectID, &task.Title, &task.Completed, &task.CreatedAt); err != nil {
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
