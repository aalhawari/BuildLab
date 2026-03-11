package handlers

import (
	"strconv"
	"time"

	"buildlab/internal/realtime"

	"github.com/gin-gonic/gin"
)

type incomingMessage struct {
	Body string `json:"body"`
}

func ProjectSocket(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		user := getSessionUser(c)
		projectID, _ := strconv.ParseInt(c.Param("id"), 10, 64)
		if _, err := deps.DB.GetProject(c.Request.Context(), projectID, user.ID, user.Role); err != nil {
			c.Status(403)
			return
		}

		client, err := deps.RealtimeHub.Serve(c, projectID)
		if err != nil {
			return
		}
		defer deps.RealtimeHub.Remove(client)

		for {
			var payload incomingMessage
			if err := client.Conn.ReadJSON(&payload); err != nil {
				return
			}

			body := sanitizeText(payload.Body, 500)
			if body == "" {
				continue
			}

			_ = deps.DB.AddActivity(c.Request.Context(), user.ID, "chat_message", "project", projectID, body)
			deps.RealtimeHub.Broadcast(projectID, realtime.Message{
				Type:      "chat",
				ProjectID: projectID,
				Author:    user.Email,
				Body:      body,
				Timestamp: time.Now().Format(time.RFC3339),
			})
		}
	}
}
