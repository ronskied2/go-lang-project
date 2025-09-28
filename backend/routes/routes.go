package routes

import (
	"backend/controllers"

	"github.com/gin-gonic/gin"
)

func SetupRoutes() *gin.Engine {
	r := gin.Default()
	SetupBookRoutes(r)
	SetupUserRoutes(r)
	return r
}

// Router for Book
func SetupBookRoutes(r *gin.Engine) {
	r.GET("/books", controllers.GetBooks)
	r.POST("/books", controllers.CreateBook)
	r.DELETE("/books/:id", controllers.DeleteBook)
	r.PUT("/books/:id", controllers.UpdateBook)
	r.PATCH("/books/:id", controllers.PatchBook)
}

// Router for User
func SetupUserRoutes(r *gin.Engine) {
	r.GET("/users", controllers.GetUser)
	r.POST("/users", controllers.CreateUser)
	r.DELETE("/users/:id", controllers.DeleteUser)
}
