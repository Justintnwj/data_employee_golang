package main

import (
	"employee-ticket-api/handlers"
	"employee-ticket-api/routes"
	"employee-ticket-api/services"
	"employee-ticket-api/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Storage
	employeeStore := storage.NewEmployeeStore()
	ticketStore := storage.NewTicketStore()
	// Initialize Service
	employeeService := services.NewEmployeeService(employeeStore, ticketStore)
	ticketService := services.NewTicketService(ticketStore, employeeService)
	// Initialize Handler
	employeeHandler := handlers.NewEmployeeHandler(employeeService)
	ticketHandler := handlers.NewTicketHandler(ticketService)

	// Initialize Gin
	r := gin.Default()

	// Register Routes
	routes.EmployeeRoutes(r, employeeHandler)
	routes.TicketRoutes(r, ticketHandler)
	// Run Server
	r.Run(":8080")
}
