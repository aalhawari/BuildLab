package models

import "time"

type User struct {
	ID                 int64
	Email              string
	PasswordHash       string
	Role               string
	MustChangePassword bool
	CreatedAt          time.Time
}
