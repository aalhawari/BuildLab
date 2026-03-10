package handlers

import (
	"net/url"
	"regexp"
	"strings"

	"buildlab/internal/middleware"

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
