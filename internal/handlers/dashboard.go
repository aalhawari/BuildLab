package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

func ShowDashboard(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projects, err := deps.DB.ListProjectsForUser(c.Request.Context(), user.ID, user.Role)
		if err != nil {
			c.String(http.StatusInternalServerError, "unable to load dashboard")
			return
		}

		dbUser, err := deps.DB.FindUserByEmail(c.Request.Context(), user.Email)
		if err != nil {
			c.String(http.StatusInternalServerError, "unable to load account")
			return
		}

		render(c, deps, "dashboard", gin.H{
			"Title":              "Dashboard",
			"Projects":           projects,
			"MustChangePassword": dbUser.MustChangePassword,
			"Message":            c.Query("message"),
			"Error":              c.Query("error"),
		})
	}
}

func CreateProject(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		name := sanitizeText(c.PostForm("name"), 120)
		description := sanitizeText(c.PostForm("description"), 500)

		if len(name) < 3 {
			redirectWithError(c, "/dashboard", "Project name must be at least 3 characters.")
			return
		}

		projectID, err := deps.DB.CreateProject(c.Request.Context(), user.ID, name, description)
		if err != nil {
			redirectWithError(c, "/dashboard", "Unable to create project.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "create_project", "project", projectID, "Created project "+name)
		redirectWithMessage(c, "/projects/"+strconv.FormatInt(projectID, 10), "Project created.")
	}
}
