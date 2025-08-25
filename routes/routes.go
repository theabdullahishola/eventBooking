package routes

import (
	"event-booking/middlewares"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)

	authenticated := server.Group("/")
	authenticated.Use(middlewares.Authenticate)
	authenticated.POST("/events", createEvent)
	authenticated.PUT("/events:id", UpdateEvent)
	authenticated.DELETE("/events:id", DeleteEvent)
	authenticated.POST("/events/:id/register", RegForEvent)
	authenticated.DELETE("/events/:id/register", CancleReg)

	server.POST("/signup", signup)
	server.POST("/login", login)
}
