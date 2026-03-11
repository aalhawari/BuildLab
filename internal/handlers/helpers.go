package handlers

import (
	"net/url"
	"regexp"
	"strings"
	"time"

	"buildlab/internal/middleware"
	"buildlab/internal/models"

	"github.com/gin-gonic/gin"
)

var emailPattern = regexp.MustCompile(`^[^@\s]+@[^@\s]+\.[^@\s]+$`)

func getSessionUser(c *gin.Context) middleware.SessionUser {
	value, _ := c.Get("user")
	return value.(middleware.SessionUser)
}

func render(c *gin.Context, deps Dependencies, page string, data gin.H) {
	if data == nil {
		data = gin.H{}
	}
	if user, ok := middleware.CurrentUser(c, deps.Store); ok {
		data["CurrentUser"] = user
		if notifications, err := deps.DB.ListNotifications(c.Request.Context(), user.ID, 8); err == nil {
			data["Notifications"] = notifications
		}
	}
	data["Path"] = c.Request.URL.Path
	deps.Renderer.HTML(c, page, data)
}

func redirectWithError(c *gin.Context, location, message string) {
	c.Redirect(302, location+"?error="+url.QueryEscape(message))
}

func redirectWithMessage(c *gin.Context, location, message string) {
	c.Redirect(302, location+"?message="+url.QueryEscape(message))
}

func validEmail(email string) bool {
	return emailPattern.MatchString(strings.TrimSpace(email))
}

func sanitizeText(value string, max int) string {
	trimmed := strings.TrimSpace(value)
	if len(trimmed) > max {
		return trimmed[:max]
	}
	return trimmed
}

func parseDateTime(value string) *time.Time {
	trimmed := strings.TrimSpace(value)
	if trimmed == "" {
		return nil
	}

	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04", "2006-01-02"} {
		if parsed, err := time.Parse(layout, trimmed); err == nil {
			return &parsed
		}
	}

	return nil
}

func hasProjectPower(appRole, memberRole string) bool {
	return appRole == "admin" || memberRole == "owner" || memberRole == "manager"
}

func isProjectOwner(appRole, memberRole string) bool {
	return appRole == "admin" || memberRole == "owner"
}

func taskColumns(tasks []models.Task) map[string][]models.Task {
	columns := map[string][]models.Task{
		"todo":        {},
		"in_progress": {},
		"done":        {},
	}
	for _, task := range tasks {
		columns[task.Status] = append(columns[task.Status], task)
	}
	return columns
}
