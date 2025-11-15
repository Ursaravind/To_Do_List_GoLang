package routes

import (
	"todo/controllers"

	"github.com/gin-gonic/gin"
)

func RegisterRouter(r *gin.Engine) {
	v1 := r.Group("/api/v1")
	{
		v1.POST("/todos", controllers.CreateTodo)
		v1.GET("/todos", controllers.GetTodos)
		v1.GET("/todos/:id", controllers.GetTodo)
		v1.PUT("/todos/:id", controllers.UpdateTodo)
		v1.DELETE("/todos/:id", controllers.DeleteTodo)
	}
}
