package handlers

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"buildlab/internal/database"
	"buildlab/internal/models"
	"buildlab/internal/realtime"

	"github.com/gin-gonic/gin"
)

type aiRequest struct {
	Message string `json:"message"`
}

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

		memberRole := "admin"
		if user.Role != "admin" {
			member, err := deps.DB.GetProjectMember(c.Request.Context(), project.ID, user.ID)
			if err == nil {
				memberRole = member.MemberRole
			}
		}

		render(c, deps, "project", gin.H{
			"Title":             project.Name,
			"Project":           project,
			"Members":           members,
			"Tasks":             tasks,
			"TaskColumns":       taskColumns(tasks),
			"Files":             files,
			"Comments":          comments,
			"Updates":           updates,
			"Activity":          activity,
			"CurrentMemberRole": memberRole,
			"CanManageProject":  hasProjectPower(user.Role, memberRole),
			"IsProjectOwner":    isProjectOwner(user.Role, memberRole),
			"AIEnabled":         deps.AIClient != nil && deps.AIClient.Enabled(),
			"Message":           c.Query("message"),
			"Error":             c.Query("error"),
		})
	}
}

func InviteMember(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		member, err := deps.DB.GetProjectMember(c.Request.Context(), projectID, user.ID)
		if user.Role != "admin" && (err != nil || !hasProjectPower(user.Role, member.MemberRole)) {
			redirectWithError(c, "/projects/"+c.Param("id"), "Only project owners or managers can invite teammates.")
			return
		}

		email := sanitizeText(c.PostForm("email"), 255)
		inviteRole := sanitizeText(c.PostForm("member_role"), 20)
		if inviteRole == "" {
			inviteRole = "member"
		}
		if inviteRole != "member" && inviteRole != "manager" {
			inviteRole = "member"
		}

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

		if err := deps.DB.AddProjectMember(c.Request.Context(), projectID, student.ID, inviteRole); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to invite teammate.")
			return
		}

		_ = deps.DB.CreateNotification(c.Request.Context(), student.ID, "You were added to a project", "You were added to the project as a "+strings.ReplaceAll(inviteRole, "_", " ")+".", "/projects/"+c.Param("id"))
		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "invite_member", "project", projectID, "Invited "+email+" as "+inviteRole)
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{Type: "activity", ProjectID: projectID, Author: user.Email, Body: email + " joined as " + inviteRole, Timestamp: time.Now().Format(time.RFC3339)})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Teammate invited.")
	}
}

func UpdateMemberRole(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		targetID, _ := strconv.ParseInt(c.Param("userId"), 10, 64)
		member, err := deps.DB.GetProjectMember(c.Request.Context(), projectID, user.ID)
		if user.Role != "admin" && (err != nil || !isProjectOwner(user.Role, member.MemberRole)) {
			redirectWithError(c, "/projects/"+c.Param("id"), "Only project owners can change member roles.")
			return
		}

		newRole := sanitizeText(c.PostForm("member_role"), 20)
		if newRole != "manager" && newRole != "member" && newRole != "owner" {
			redirectWithError(c, "/projects/"+c.Param("id"), "Invalid project role.")
			return
		}

		if err := deps.DB.UpdateProjectMemberRole(c.Request.Context(), projectID, targetID, newRole); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to update member role.")
			return
		}

		_ = deps.DB.CreateNotification(c.Request.Context(), targetID, "Project role updated", "Your role in this project is now "+newRole+".", "/projects/"+c.Param("id"))
		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "update_member_role", "project", projectID, fmt.Sprintf("Updated member %d to %s", targetID, newRole))
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Member role updated.")
	}
}

func UpdateProjectSettings(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		member, err := deps.DB.GetProjectMember(c.Request.Context(), projectID, user.ID)
		if user.Role != "admin" && (err != nil || !hasProjectPower(user.Role, member.MemberRole)) {
			redirectWithError(c, "/projects/"+c.Param("id"), "Only project owners or managers can update project settings.")
			return
		}

		status := sanitizeText(c.PostForm("status"), 20)
		if status != "active" && status != "completed" && status != "archived" {
			status = "active"
		}

		dueDate := parseDateTime(c.PostForm("due_date"))
		if err := deps.DB.UpdateProjectMeta(c.Request.Context(), projectID, status, dueDate); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to update project settings.")
			return
		}

		_ = deps.DB.NotifyProjectMembers(c.Request.Context(), projectID, user.ID, "Project settings updated", "Project status or due date changed.", "/projects/"+c.Param("id"))
		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "update_project_settings", "project", projectID, "Updated project status or due date")
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Project settings updated.")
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

		_ = deps.DB.NotifyProjectMembers(c.Request.Context(), projectID, user.ID, "New task added", title, "/projects/"+c.Param("id"))
		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "create_task", "project", projectID, "Added task: "+title)
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{Type: "activity", ProjectID: projectID, Author: user.Email, Body: "added task: " + title, Timestamp: time.Now().Format(time.RFC3339)})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Task added.")
	}
}

func ToggleTask(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		taskID, _ := strconv.ParseInt(c.Param("taskId"), 10, 64)
		status := sanitizeText(c.PostForm("status"), 20)
		if status != "todo" && status != "in_progress" && status != "done" {
			status = "todo"
		}

		if err := deps.DB.UpdateTaskStatus(c.Request.Context(), taskID, status); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to update task.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "toggle_task", "project", projectID, "Updated task status to "+status)
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{Type: "activity", ProjectID: projectID, Author: user.Email, Body: "updated a task to " + status, Timestamp: time.Now().Format(time.RFC3339)})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Task updated.")
	}
}

func UpdateProgress(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		member, err := deps.DB.GetProjectMember(c.Request.Context(), projectID, user.ID)
		if user.Role != "admin" && (err != nil || !hasProjectPower(user.Role, member.MemberRole)) {
			redirectWithError(c, "/projects/"+c.Param("id"), "Only project owners or managers can update progress.")
			return
		}

		progress, _ := strconv.Atoi(c.PostForm("progress"))
		if progress < 0 || progress > 100 {
			redirectWithError(c, "/projects/"+c.Param("id"), "Progress must be between 0 and 100.")
			return
		}

		if err := deps.DB.UpdateProjectProgress(c.Request.Context(), projectID, progress); err != nil {
			redirectWithError(c, "/projects/"+c.Param("id"), "Unable to update progress.")
			return
		}

		_ = deps.DB.NotifyProjectMembers(c.Request.Context(), projectID, user.ID, "Progress updated", fmt.Sprintf("Project progress is now %d%%.", progress), "/projects/"+c.Param("id"))
		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "update_progress", "project", projectID, "Updated project progress")
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{Type: "progress", ProjectID: projectID, Author: user.Email, Body: strconv.Itoa(progress), Timestamp: time.Now().Format(time.RFC3339)})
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

		_ = deps.DB.NotifyProjectMembers(c.Request.Context(), projectID, user.ID, "New comment", body, "/projects/"+c.Param("id"))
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

		_ = deps.DB.NotifyProjectMembers(c.Request.Context(), projectID, user.ID, "New project update", content, "/projects/"+c.Param("id"))
		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "project_update", "project", projectID, "Added project update")
		deps.RealtimeHub.Broadcast(projectID, realtime.Message{Type: "activity", ProjectID: projectID, Author: user.Email, Body: content, Timestamp: time.Now().Format(time.RFC3339)})
		redirectWithMessage(c, "/projects/"+c.Param("id"), "Update shared.")
	}
}

func AIChat(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		if deps.AIClient == nil || !deps.AIClient.Enabled() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI assistant is not configured."})
			return
		}

		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		project, err := deps.DB.GetProject(c.Request.Context(), projectID, user.ID, user.Role)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
			return
		}

		var input aiRequest
		if err := c.ShouldBindJSON(&input); err != nil || strings.TrimSpace(input.Message) == "" {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Message is required."})
			return
		}

		updates, _ := deps.DB.ListUpdates(c.Request.Context(), project.ID)
		tasks, _ := deps.DB.ListTasks(c.Request.Context(), project.ID)
		response, err := deps.AIClient.Generate(c.Request.Context(), "You are BuildLab AI, a concise student collaboration coach. Give practical next steps, identify blockers, and answer questions using the provided project context. Keep responses under 180 words unless asked for more.", buildProjectContext(project, tasks, updates, nil)+"\n\nStudent question: "+input.Message)
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"reply": response})
	}
}

func AIInsights(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		if deps.AIClient == nil || !deps.AIClient.Enabled() {
			c.JSON(http.StatusServiceUnavailable, gin.H{"error": "AI assistant is not configured."})
			return
		}

		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		project, err := deps.DB.GetProject(c.Request.Context(), projectID, user.ID, user.Role)
		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{"error": "project not found"})
			return
		}

		tasks, _ := deps.DB.ListTasks(c.Request.Context(), project.ID)
		updates, _ := deps.DB.ListUpdates(c.Request.Context(), project.ID)
		comments, _ := deps.DB.ListComments(c.Request.Context(), project.ID)
		response, err := deps.AIClient.Generate(c.Request.Context(), "You are BuildLab AI Insights. Return a compact project health summary with exactly three bullets: Summary, Risk, Next action.", buildProjectContext(project, tasks, updates, comments))
		if err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		c.JSON(http.StatusOK, gin.H{"insight": response})
	}
}

func buildProjectContext(project models.Project, tasks []models.Task, updates []models.ProjectUpdate, comments []models.Comment) string {
	var builder strings.Builder
	builder.WriteString("Project name: " + project.Name + "\n")
	builder.WriteString("Description: " + project.Description + "\n")
	builder.WriteString("Status: " + project.Status + "\n")
	builder.WriteString(fmt.Sprintf("Progress: %d%%\n", project.Progress))
	if project.DueDate != nil {
		builder.WriteString("Due date: " + project.DueDate.Format(time.RFC3339) + "\n")
	}
	builder.WriteString("Tasks:\n")
	for i, task := range tasks {
		if i >= 8 {
			break
		}
		builder.WriteString("- [" + task.Status + "] " + task.Title + "\n")
	}
	builder.WriteString("Updates:\n")
	for i, update := range updates {
		if i >= 5 {
			break
		}
		builder.WriteString("- " + update.Email + ": " + update.Content + "\n")
	}
	if len(comments) > 0 {
		builder.WriteString("Comments:\n")
		for i, comment := range comments {
			if i >= 4 {
				break
			}
			builder.WriteString("- " + comment.Email + ": " + comment.Body + "\n")
		}
	}
	return builder.String()
}
