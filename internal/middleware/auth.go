package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/gorilla/sessions"
)

const SessionName = "buildlab_session"

type SessionUser struct {
	ID    int64
	Email string
	Role  string
}

func RequireAuth(store *sessions.CookieStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := CurrentUser(c, store)
		if !ok {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func RequireAdmin(store *sessions.CookieStore) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, ok := CurrentUser(c, store)
		if !ok || user.Role != "admin" {
			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		c.Set("user", user)
		c.Next()
	}
}

func CurrentUser(c *gin.Context, store *sessions.CookieStore) (SessionUser, bool) {
	session, err := store.Get(c.Request, SessionName)
	if err != nil {
		return SessionUser{}, false
	}

	id, idOK := session.Values["user_id"].(int64)
	email, emailOK := session.Values["email"].(string)
	role, roleOK := session.Values["role"].(string)
	if !idOK || !emailOK || !roleOK {
		return SessionUser{}, false
	}

	return SessionUser{ID: id, Email: email, Role: role}, true
}
