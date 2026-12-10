package routes

import (
	"employee-ticket-api/handlers"

	"github.com/gin-gonic/gin"
)

func EmployeeRoutes(r *gin.Engine, handler *handlers.EmployeeHandler) {
	employees := r.Group("/employees")

	employees.POST("", handler.CreateEmployee)
	employees.GET("", handler.GetEmployees)
	employees.GET("/:id", handler.GetEmployeeByID)
	employees.PUT("/:id", handler.UpdateEmployee)
	employees.DELETE("/:id", handler.DeleteEmployee)
}
