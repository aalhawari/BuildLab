package models

import "time"

type Project struct {
	ID          int64
	Name        string
	Description string
	OwnerID     int64
	Progress    int
	Status      string
	DueDate     *time.Time
	CreatedAt   time.Time
}

type ProjectMember struct {
	ProjectID  int64
	UserID     int64
	Email      string
	MemberRole string
}

type Task struct {
	ID        int64
	ProjectID int64
	Title     string
	Status    string
	Completed bool
	CreatedAt time.Time
}

type Comment struct {
	ID        int64
	ProjectID int64
	UserID    int64
	Email     string
	Body      string
	CreatedAt time.Time
}

type FileRecord struct {
	ID         int64
	ProjectID  int64
	UploaderID int64
	FileName   string
	StoredName string
	FileType   string
	SizeBytes  int64
	CreatedAt  time.Time
}

type ActivityLog struct {
	ID         int64
	ActorID    int64
	ActorEmail string
	Action     string
	TargetType string
	TargetID   int64
	Details    string
	CreatedAt  time.Time
}

type ProjectUpdate struct {
	ID        int64
	ProjectID int64
	UserID    int64
	Email     string
	Content   string
	CreatedAt time.Time
}

type Notification struct {
	ID        int64
	UserID    int64
	Title     string
	Body      string
	Link      string
	Read      bool
	CreatedAt time.Time
}
