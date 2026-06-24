package routes

import (
	"student-management/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine) {
	r.POST("/students", controllers.CreateStudent)
	r.GET("/students", controllers.GetAllStudents)
	r.GET("/students/:roll", controllers.GetStudentByRoll)
	r.DELETE("/students/:roll", controllers.DeleteStudent)
	r.PUT("/students/:roll/marks", controllers.UpdateMarks)
}