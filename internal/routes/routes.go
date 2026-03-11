package routes

import (
	"buildlab/internal/handlers"
	"buildlab/internal/middleware"

	"github.com/gin-gonic/gin"
)

func Register(router *gin.Engine, deps handlers.Dependencies) {
	router.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/login")
	})
	router.GET("/login", handlers.ShowLogin(deps))
	router.POST("/login", handlers.Login(deps))
	router.GET("/about", handlers.ShowAbout(deps))

	auth := router.Group("/")
	auth.Use(middleware.RequireAuth(deps.Store))
	{
		auth.POST("/logout", handlers.Logout(deps))
		auth.GET("/dashboard", handlers.ShowDashboard(deps))
		auth.POST("/dashboard/notifications/read", handlers.MarkNotificationsRead(deps))
		auth.POST("/account/change-password", handlers.ChangePassword(deps))
		auth.POST("/projects", handlers.CreateProject(deps))
		auth.GET("/projects/:id", handlers.ShowProject(deps))
		auth.POST("/projects/:id/invite", handlers.InviteMember(deps))
		auth.POST("/projects/:id/settings", handlers.UpdateProjectSettings(deps))
		auth.POST("/projects/:id/members/:userId/role", handlers.UpdateMemberRole(deps))
		auth.POST("/projects/:id/tasks", handlers.CreateTask(deps))
		auth.POST("/projects/:id/tasks/:taskId/toggle", handlers.ToggleTask(deps))
		auth.POST("/projects/:id/progress", handlers.UpdateProgress(deps))
		auth.POST("/projects/:id/comments", handlers.AddComment(deps))
		auth.POST("/projects/:id/updates", handlers.AddUpdate(deps))
		auth.GET("/projects/:id/upload", handlers.ShowUpload(deps))
		auth.POST("/projects/:id/upload", handlers.UploadFile(deps))
		auth.POST("/projects/:id/ai/chat", handlers.AIChat(deps))
		auth.GET("/projects/:id/ai/insights", handlers.AIInsights(deps))
		auth.POST("/files/:fileId/delete", handlers.DeleteFile(deps))
		auth.GET("/projects/:id/socket", handlers.ProjectSocket(deps))
	}

	admin := router.Group("/admin")
	admin.Use(middleware.RequireAdmin(deps.Store))
	{
		admin.GET("", handlers.ShowAdmin(deps))
		admin.POST("/students", handlers.CreateStudent(deps))
		admin.POST("/students/:id/delete", handlers.DeleteStudent(deps))
		admin.POST("/students/:id/reset-password", handlers.ResetStudentPassword(deps))
	}
}
