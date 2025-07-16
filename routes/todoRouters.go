package routes

import (
	"todolist/controllers"
	"todolist/middleware"

	"github.com/gin-gonic/gin"
)

func TodoRoutes(r *gin.RouterGroup) {
	todoTypeController := controllers.TodoTypeController{}
	todoListController := controllers.TodoListController{}
	todoListDetailsController := controllers.TodoListDetailsController{}

	todo := r.Group("/todo", middleware.JwtAuthMiddleware())
	{
		todo.POST("/type", middleware.RequireRoles("Admin", "Member"), todoTypeController.Create)
		todo.GET("/type", todoTypeController.Index)
		todo.GET("/type/:id", todoTypeController.Show)
		todo.PUT("/type/:id", middleware.RequireRoles("Admin", "Member"), todoTypeController.Edit)
		todo.DELETE("/type/:id", middleware.RequireRoles("Admin", "Member"), todoTypeController.Delete)

		todo.POST("/list", middleware.RequireRoles("Admin", "Member"), todoListController.Create)
		todo.GET("/list", todoListController.Index)
		todo.GET("/list/:id", todoListController.Show)
		todo.PUT("/list/:id", middleware.RequireRoles("Admin", "Member"), todoListController.Edit)
		todo.DELETE("/list/:id", middleware.RequireRoles("Admin", "Member"), todoListController.Delete)

		todo.POST("/list/details", middleware.RequireRoles("Admin", "Member"), todoListDetailsController.Create)
		todo.PUT("/list/details/:id", middleware.RequireRoles("Admin", "Member"), todoListDetailsController.Edit)
		todo.DELETE("list/details/:id", middleware.RequireRoles("Admin", "Member"), todoListDetailsController.Delete)
	}
}
