package main

import (
	"student-management/database"
	"student-management/routes"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	database.ConnectDB()

	r := gin.Default() //gin = the Gin framework package. Default() creates a new web server/router.           (router decides which code should run for a given URL and HTTP method.)

	// enable CORS so the Vite dev server (http://localhost:5173) can call the API
	r.Use(cors.Default())

	routes.RegisterRoutes(r)

	r.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "Server Running",
		})
	})

	r.Run(":8080")
}