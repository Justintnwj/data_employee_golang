package main

import (
	employeehandlers "employee-ticket-api/internal/dataemployee/employee/handlers"
	employeeservices "employee-ticket-api/internal/dataemployee/employee/services"
	tickethandlers "employee-ticket-api/internal/dataemployee/ticket/handlers"
	ticketservices "employee-ticket-api/internal/dataemployee/ticket/services"
	"employee-ticket-api/storage"

	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize Storage
	employeeStore := storage.NewEmployeeStore()
	ticketStore := storage.NewTicketStore()
	// Initialize Service
	employeeService := employeeservices.NewEmployeeService(employeeStore, ticketStore)
	ticketService := ticketservices.NewTicketService(ticketStore, employeeService)
	// Initialize Handler
	employeeHandler := employeehandlers.NewEmployeeHandler(employeeService)
	ticketHandler := tickethandlers.NewTicketHandler(ticketService)

	// Initialize Gin
	r := gin.Default()

	// Register Routes
	employeehandlers.EmployeeRoutes(r, employeeHandler)
	tickethandlers.TicketRoutes(r, ticketHandler)
	// Run Server
	r.Run(":8080")
}
