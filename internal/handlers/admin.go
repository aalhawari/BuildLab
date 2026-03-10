package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ShowAdmin(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		admin := getSessionUser(c)
		students, err := deps.DB.ListStudents(c.Request.Context())
		if err != nil {
			c.String(http.StatusInternalServerError, "unable to load students")
			return
		}

		projects, err := deps.DB.ListProjectsForUser(c.Request.Context(), admin.ID, admin.Role)
		if err != nil {
			c.String(http.StatusInternalServerError, "unable to load projects")
			return
		}

		logs, err := deps.DB.ListActivityLogs(c.Request.Context(), 25)
		if err != nil {
			c.String(http.StatusInternalServerError, "unable to load logs")
			return
		}

		render(c, deps, "admin", gin.H{
			"Title":    "Admin Panel",
			"Students": students,
			"Projects": projects,
			"Logs":     logs,
			"Message":  c.Query("message"),
			"Error":    c.Query("error"),
		})
	}
}

func CreateStudent(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		admin := getSessionUser(c)
		email := sanitizeText(c.PostForm("email"), 255)
		password := c.PostForm("password")

		if !validEmail(email) || len(password) < 8 {
			redirectWithError(c, "/admin", "Student email must be valid and password must be at least 8 characters.")
			return
		}

		if err := deps.DB.CreateStudent(c.Request.Context(), email, password); err != nil {
			redirectWithError(c, "/admin", "Unable to create student.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), admin.ID, "create_student", "user", 0, "Created student "+email)
		redirectWithMessage(c, "/admin", "Student created.")
	}
}

func DeleteStudent(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		admin := getSessionUser(c)
		userID, _ := strconv.ParseInt(c.Param("id"), 10, 64)

		if userID == 0 {
			redirectWithError(c, "/admin", "Invalid student id.")
			return
		}

		if err := deps.DB.DeleteStudent(c.Request.Context(), userID); err != nil {
			redirectWithError(c, "/admin", "Unable to delete student.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), admin.ID, "delete_student", "user", userID, "Deleted student account")
		redirectWithMessage(c, "/admin", "Student deleted.")
	}
}

func ResetStudentPassword(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		admin := getSessionUser(c)
		userID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		password := c.PostForm("password")

		if userID == 0 || len(password) < 8 {
			redirectWithError(c, "/admin", "Password reset requires a valid user and 8 character password.")
			return
		}

		if err := deps.DB.ResetStudentPassword(c.Request.Context(), userID, password); err != nil {
			redirectWithError(c, "/admin", "Unable to reset password.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), admin.ID, "reset_password", "user", userID, "Reset student password")
		redirectWithMessage(c, "/admin", "Password reset.")
	}
}
