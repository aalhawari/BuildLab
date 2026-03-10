package handlers

import (
	"net/http"
	"strconv"
	"time"

	"buildlab/internal/database"
	"buildlab/internal/realtime"

	"github.com/gin-gonic/gin"
)

func ShowProject(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		project, err := deps.DB.GetProject(c.Request.Context(), projectID, user.ID, user.Role)
		if err != nil {
			c.String(http.StatusNotFound, "project not found")
			return
		}

		members, _ := deps.DB.ListProjectMembers(c.Request.Context(), project.ID)
		tasks, _ := deps.DB.ListTasks(c.Request.Context(), project.ID)
		files, _ := deps.DB.ListFiles(c.Request.Context(), project.ID)
		comments, _ := deps.DB.ListComments(c.Request.Context(), project.ID)
		updates, _ := deps.DB.ListUpdates(c.Request.Context(), project.ID)
		activity, _ := deps.DB.ListProjectActivity(c.Request.Context(), project.ID, 20)

		render(c, deps, "project", gin.H{
			"Title":    project.Name,
			"Project":  project,
			"Members":  members,
			"Tasks":    tasks,
			"Files":    files,
			"Comments": comments,
			"Updates":  updates,
			"Activity": activity,
			"Message":  c.Query("message"),
			"Error":    c.Query("error"),
		})
	}
}

func InviteMember(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		email := sanitizeText(c.PostForm("email"), 255)

		if !validEmail(email) {
			redirectWithError(c, "/projects/"+c.Param("id"), "Please enter a valid student email.")
			return
		}

		student, err := deps.DB.FindStudentByEmail(c.Request.Context(), email)
		if err != nil {
			if database.IsNotFound(err) {
				redirectWithError(c, "/projects/"+c.Param("id"), "Student account not found.")
				return
			}
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to invite teammate.")
			return
		}

		if err := deps.DB.AddProjectMember(c.Request.Context(), projectID, student.ID); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to invite teammate.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "invite_member", "project", projectID, "Invited "+email+" to project")
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{
			Type:      "activity",
			ProjectID: projectID,
			Author:    user.Email,
			Body:      email + " joined the project",
			Timestamp: time.Now().Format(time.RFC3339),
		})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Teammate invited.")
	}
}

func CreateTask(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		title := sanitizeText(c.PostForm("title"), 160)

		if len(title) < 3 {
			redirectWithError(c, "/projects/"+c.Param("id"), "Task title must be at least 3 characters.")
			return
		}

		if err := deps.DB.CreateTask(c.Request.Context(), projectID, title); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to create task.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "create_task", "project", projectID, "Added task: "+title)
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{
			Type:      "activity",
			ProjectID: projectID,
			Author:    user.Email,
			Body:      "added task: " + title,
			Timestamp: time.Now().Format(time.RFC3339),
		})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Task added.")
	}
}

func ToggleTask(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		taskID, _ := strconv.ParseInt(c.Param("taskId"), 10, 64)
		completed := c.PostForm("completed") == "true"

		if err := deps.DB.ToggleTask(c.Request.Context(), taskID, completed); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to update task.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "toggle_task", "project", projectID, "Updated task completion")
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{
			Type:      "activity",
			ProjectID: projectID,
			Author:    user.Email,
			Body:      "updated a task",
			Timestamp: time.Now().Format(time.RFC3339),
		})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Task updated.")
	}
}

func UpdateProgress(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		progress, _ := strconv.Atoi(c.PostForm("progress"))

		if progress < 0 || progress > 100 {
			redirectWithError(c, "/projects/"+c.Param("id"), "Progress must be between 0 and 100.")
			return
		}

		if err := deps.DB.UpdateProjectProgress(c.Request.Context(), projectID, progress); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to update progress.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "update_progress", "project", projectID, "Updated project progress")
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{
			Type:      "progress",
			ProjectID: projectID,
			Author:    user.Email,
			Body:      strconv.Itoa(progress),
			Timestamp: time.Now().Format(time.RFC3339),
		})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Progress updated.")
	}
}

func AddComment(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		body := sanitizeText(c.PostForm("body"), 1000)

		if len(body) < 2 {
			redirectWithError(c, "/projects/"+c.Param("id"), "Comment cannot be empty.")
			return
		}

		if err := deps.DB.AddComment(c.Request.Context(), projectID, user.ID, body); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to add comment.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "comment", "project", projectID, "Added comment")
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Comment added.")
	}
}

func AddUpdate(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		content := sanitizeText(c.PostForm("content"), 1000)

		if len(content) < 2 {
			redirectWithError(c, "/projects/"+c.Param("id"), "Update cannot be empty.")
			return
		}

		if err := deps.DB.AddUpdate(c.Request.Context(), projectID, user.ID, content); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to post update.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "project_update", "project", projectID, "Added project update")
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{
			Type:      "activity",
			ProjectID: projectID,
			Author:    user.Email,
			Body:      content,
			Timestamp: time.Now().Format(time.RFC3339),
		})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Update shared.")
	}
}
