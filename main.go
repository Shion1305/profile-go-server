package main

import (
	"github.com/Shion1305/profile-go-server/api"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()
	r.Use(
		func(c *gin.Context) {
			c.Header("Access-Control-Allow-Origin", "*")
			c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
			c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		},
	)
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	server := ServerImpl{}
	api.RegisterHandlers(r, &server)
	r.OPTIONS("/*any", func(c *gin.Context) {
		c.Status(204) // No Content
	})

	r.Run(":8080")
}

type ServerImpl struct{}

func (s *ServerImpl) PutApiProfileBasicInfo(c *gin.Context) {
	// parse the request body
	var body api.PutApiProfileBasicInfoJSONBody
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(400, gin.H{"error": "Invalid request body"})
		return
	}
	c.JSON(200, gin.H{"message": "Profile updated successfully"})
}
