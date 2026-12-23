package handler

import "github.com/gin-gonic/gin"

type Ping struct{}

func (p *Ping) RegisterRoutes(group *gin.RouterGroup) {
	group.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})
}
