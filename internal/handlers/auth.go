package handlers

import (
	"net/http"

	"buildlab/internal/middleware"

	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

func ShowLogin(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		render(c, deps, "login", gin.H{
			"Title":   "Login",
			"Error":   c.Query("error"),
			"Message": c.Query("message"),
		})
	}
}

func Login(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		email := sanitizeText(c.PostForm("email"), 255)
		password := c.PostForm("password")

		if !validEmail(email) || len(password) < 8 {
			redirectWithError(c, "/login", "Invalid email or password.")
			return
		}

		user, err := deps.DB.FindUserByEmail(c.Request.Context(), email)
		if err != nil {
			redirectWithError(c, "/login", "Invalid email or password.")
			return
		}

		if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
			redirectWithError(c, "/login", "Invalid email or password.")
			return
		}

		session, err := deps.Store.Get(c.Request, middleware.SessionName)
		if err != nil {
			c.String(http.StatusInternalServerError, "session error")
			return
		}

		session.Values["user_id"] = user.ID
		session.Values["email"] = user.Email
		session.Values["role"] = user.Role
		if err := session.Save(c.Request, c.Writer); err != nil {
			c.String(http.StatusInternalServerError, "session save error")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "login", "user", user.ID, "User logged in")

		if user.Role == "admin" {
			c.Redirect(http.StatusFound, "/admin")
			return
		}

		c.Redirect(http.StatusFound, "/dashboard")
	}
}

func Logout(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		session, _ := deps.Store.Get(c.Request, middleware.SessionName)
		session.Options.MaxAge = -1
		_ = session.Save(c.Request, c.Writer)
		c.Redirect(http.StatusFound, "/login")
	}
}

func ChangePassword(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		password := c.PostForm("password")
		confirm := c.PostForm("confirm_password")

		if len(password) < 8 || password != confirm {
			redirectWithError(c, "/dashboard", "Passwords must match and be at least 8 characters.")
			return
		}

		if err := deps.DB.ChangePassword(c.Request.Context(), user.ID, password); err != nil {
			redirectWithError(c, "/dashboard", "Unable to update password.")
			return
		}

		_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "change_password", "user", user.ID, "User changed password")
		redirectWithMessage(c, "/dashboard", "Password updated.")
	}
}
