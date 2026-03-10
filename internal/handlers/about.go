package handlers

import "github.com/gin-gonic/gin"

func ShowAbout(deps Dependencies) gin.HandlerFunc {
	return func(c *gin.Context) {
		render(c, deps, "about", gin.H{
			"Title": "About BuildLab",
		})
	}
}
